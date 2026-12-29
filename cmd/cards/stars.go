package main

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// A card can say what changes with its second star, and then its third. Its file only has the
// differences, but the page gets the whole of what it does at each one, and so do you.

// details is what can be different with each star.
type details struct {
	Role        string        `json:"role"`
	Cost        int           `json:"cost"`
	Description string        `json:"description"`
	Critical    string        `json:"critical"`
	Keywords    []sim.Keyword `json:"keywords"` // nil if the page didn't say, so they stay as they are
	Range       []int         `json:"range"`    // the first and last rank of its bonus, or nothing
	Does        []deed        `json:"does"`     // nothing if the form can't change it
	InRange     []deed        `json:"in_range"` // the bonus
}

// star is everything a card does once it has 2 stars, or 3.
type star struct {
	details
	Others []string `json:"others"` // what else changes, which the form leaves alone
}

// written is some details as Lua. A part that isn't there is nothing.
type written struct{ cost, role, keywords, description, critical, does, ranks, inRange string }

func (d details) lua() (written, error) {
	d = d.withTargets("selected")
	does, wrong := listOf(d.Does)
	inRange, worse := listOf(d.InRange)
	return written{strconv.Itoa(d.Cost), quote(d.Role), keywordList(d.Keywords), quote(d.Description), quote(d.Critical), does, ranks(d.Range), inRange}, errors.Join(wrong, worse, known(d.Keywords))
}

// read changes whatever's written in a card, or in one of its stars. A part that's false is gone.
func (d details) read(b block, main string) (details, error) {
	if !b.plainKeys() || !literalFields(b, "description", "critical") {
		return d, errCode
	}
	var wrong [6]error
	value := func(key string, set func(string) error) error {
		text := b.value(key)
		if text == "" {
			return nil
		}
		if text == "false" {
			text = ""
		}
		return set(text)
	}
	wrong[0] = value("cost", func(s string) (err error) { d.Cost, err = strconv.Atoi(s); return err })
	wrong[1] = value("keywords", func(s string) (err error) { d.Keywords, err = keywordsIn(s); return err })
	wrong[2] = value("range", func(s string) (err error) { d.Range, err = numbersIn(s); return err })
	wrong[3] = value("in_range", func(s string) (err error) { d.InRange, err = deedsIn(s); return err })
	wrong[4] = value(main, func(s string) (err error) { d.Does, err = deedsIn(s); return err })
	wrong[5] = value("role", func(s string) (err error) { d.Role, err = roleIn(s); return err })
	_ = value("description", func(s string) error { d.Description = unquoted(s); return nil })
	_ = value("critical", func(s string) error { d.Critical = unquoted(s); return nil })
	return d.withTargets("aimed"), errors.Join(wrong[:]...)
}

const starKind = "star "

// starBlocks is what each star changes, as it's written.
func (b block) starBlocks() []block {
	var all []block
	for _, text := range tablesIn(b.value("stars")) {
		all = append(all, again(starKind+text))
	}
	return all
}

// tablesIn is each table in a list of them.
func tablesIn(list string) []string {
	words := tokens(list)
	if len(words) < 2 {
		return nil
	}
	var all []string
	for inside := words[1 : len(words)-1]; len(inside) > 0; {
		size := fieldSize(list, inside)
		last := inside[size-1]
		if list[last.from:last.to] == "," {
			last.to = last.from
		}
		if text := strings.TrimSpace(list[inside[0].from:last.to]); text != "" {
			all = append(all, text)
		}
		inside = inside[size:]
	}
	return all
}

var errStars = errors.New("what one of its stars does is written as code, so you can only change it in its file")

func (b block) stars(first details) ([]star, error) {
	// Splitting the source at table boundaries is only safe for a
	// literal list of records. A factory call may supply several stars.
	items, err := itemsIn(b.value("stars"))
	if err != nil || slices.ContainsFunc(items, func(e ast.Expr) bool { _, ok := e.(*ast.TableExpr); return !ok }) {
		return nil, errStars
	}
	all, now := []star{}, first
	for _, one := range b.starBlocks() {
		next, err := now.read(one, b.mainField())
		if err != nil {
			return nil, errStars
		}
		all, now = append(all, star{next, one.others()}), next
	}
	return all, nil
}

// changeStars only writes what's different about each one.
func (b block) changeStars(text string, was, is draft) (string, error) {
	if len(is.Stars) > sim.MostStars-1 {
		return "", errors.New("a card can't have that many stars")
	}
	blocks := b.starBlocks()
	list := b.value("stars")
	var rebuilt []string
	before, now := was.details, is.details
	for i, next := range is.Stars {
		if next.Keywords == nil {
			next.Keywords = now.Keywords
		}
		one, old := was.starAt(blocks, i, before)
		changed, err := changeStar(one, b.mainField(), [2]details{before, old}, [2]details{now, next.details})
		if err != nil {
			return "", err
		}
		list = strings.Replace(list, bare(one), bare(changed), 1)
		rebuilt = append(rebuilt, bare(changed))
		before, now = old, next.details
	}
	return b.finishStars(text, list, rebuilt, len(blocks))
}

// Growing or shrinking rebuilds the surrounding list. Keep handwritten
// comments between records safe when the editor cannot place them.
func (b block) finishStars(text, list string, rebuilt []string, previous int) (string, error) {
	if len(rebuilt) != previous {
		if strings.Contains(list, "--") {
			return "", errStars
		}
		list = "{\n    " + strings.Join(rebuilt, ",\n    ") + ",\n  }"
	}
	return b.withStars(text, list, len(rebuilt)), nil
}

// starAt is a star as it was, and its Lua. A new one starts out the same as the last.
func (d draft) starAt(blocks []block, i int, last details) (string, details) {
	if i < len(blocks) {
		return blocks[i].text, d.Stars[i].details
	}
	return starKind + "{}", last
}

func (b block) withStars(text, list string, many int) string {
	switch {
	case many == 0:
		return remove(text, "stars")
	case list == b.value("stars"):
		return text
	}
	return set(text, "stars", list, "", "\n  ")
}

func bare(star string) string { return strings.TrimPrefix(star, starKind) }

// changeStar is told what the star before it did and what this one did, and then the same for now.
func changeStar(text, main string, was, is [2]details) (string, error) {
	var lua [4]written
	for i, d := range []details{was[0], was[1], is[0], is[1]} {
		var err error
		if lua[i], err = d.lua(); err != nil {
			return "", err
		}
	}
	tidy := !strings.HasSuffix(text, ", }")
	for _, part := range []struct {
		key string
		of  func(written) string
	}{
		{"cost", func(w written) string { return w.cost }},
		{"role", func(w written) string { return w.role }},
		{"keywords", func(w written) string { return w.keywords }},
		{"description", func(w written) string { return w.description }},
		{"critical", func(w written) string { return w.critical }},
		{main, func(w written) string { return w.does }},
		{"range", func(w written) string { return w.ranks }},
		{"in_range", func(w written) string { return w.inRange }},
	} {
		text = setStar(text, part.key, [4]string{part.of(lua[0]), part.of(lua[1]), part.of(lua[2]), part.of(lua[3])})
	}
	if len(again(text).fields) == 0 {
		return starKind + "{}", nil
	}
	if inside, spare := strings.CutSuffix(text, ", }"); tidy && spare {
		return inside + " }", nil
	}
	return text, nil
}

// setStar leaves a part out if it's the same as with the star before.
func setStar(text, key string, v [4]string) string {
	lastWas, was, last, is := v[0], v[1], v[2], v[3]
	switch {
	case is == was && last == lastWas:
		return text
	case is == last:
		return remove(text, key)
	}
	value := cmp.Or(is, "false")
	inside, _ := strings.CutPrefix(text, starKind+"{")
	switch {
	case len(again(text).fields) == 0:
		return starKind + "{ " + key + " = " + value + " }"
	case key == "description" && again(text).has(key) == "": // it's always first
		return starKind + "{ " + key + " = " + value + ", " + strings.TrimLeft(inside, " \n")
	}
	return set(text, key, value, "", " ")
}

// neverNull is for JSON, where the page would get null in place of an empty list.
func (d details) neverNull() details {
	d.Does, d.InRange = append([]deed{}, d.Does...), append([]deed{}, d.InRange...)
	d.Range, d.Keywords = append([]int{}, d.Range...), append([]sim.Keyword{}, d.Keywords...)
	return d
}

func (d draft) neverNull() draft {
	d.details = d.details.neverNull()
	stars := []star{}
	for _, s := range d.Stars {
		stars = append(stars, star{s.details.neverNull(), append([]string{}, slices.Clone(s.Others)...)})
	}
	d.Stars = stars
	return d
}
