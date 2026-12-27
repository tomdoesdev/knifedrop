package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/yuin/gopher-lua/ast"

	"knifedrop/sim"
)

// The Classes tab changes a class and its memory fragments together. Its deck is changed in the Decks
// tab, and its cards with the others.

// class is one of them as it's saved.
type class struct {
	Draft     classDraft   `json:"draft"`
	Fragments []fragment   `json:"fragments"`
	File      string       `json:"file"`
	Always    string       `json:"always"`           // what's always true of you, in the game's words
	Locked    string       `json:"locked,omitempty"` // why the form can't change that
	Cards     []sim.CardID `json:"cards"`            // the ones it could offer you
	Elites    []string     `json:"elites"`           // who could teach you its fragments
	Was       string       `json:"was"`              // all of its Lua, to see if it's changed since
}

type classDraft struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	Always    []strength      `json:"always"`
	Fragments []fragmentDraft `json:"fragments"` // only ones that are new, or that you've changed
	Gone      []string        `json:"gone"`      // the fragments you've deleted
}

// strength is an effect, and how strong it is.
type strength struct {
	ID string `json:"id"`
	N  int    `json:"n"` // 0 if it doesn't have one
}

// effect is something that could always be true of a class.
type effect struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Says string `json:"says"`
}

func effects(files fs.FS) []effect {
	all := []effect{}
	blocks, _ := findBlocks(files, "effect") // the cards were in the same files, so they can be read
	for id, b := range blocks {
		all = append(all, effect{id, unquoted(b.value("name")), unquoted(b.value("text"))})
	}
	slices.SortFunc(all, func(a, b effect) int { return strings.Compare(a.Name+a.ID, b.Name+b.ID) })
	return all
}

func (b *builder) classes() ([]class, error) {
	written, wrong := findBlocks(b.files(), "class")
	fragments, worse := findBlocks(b.files(), "fragment")
	if err := errors.Join(wrong, worse); err != nil {
		return nil, err
	}
	var all []class
	for _, c := range sim.Classes() {
		one := written[string(c.ID)].class(c)
		for _, id := range c.ID.Fragments() {
			f := fragments[string(id)].fragment()
			f.Says = id.Kind().Text
			one.Fragments = append(one.Fragments, f)
			one.Was += "\n" + f.Lua
		}
		all = append(all, one)
	}
	return all, nil
}

func (b block) class(c sim.Class) class {
	one := class{
		Draft:     classDraft{ID: string(c.ID), Name: c.Name, Text: c.Text, Always: []strength{}, Fragments: []fragmentDraft{}, Gone: []string{}},
		Fragments: []fragment{}, File: b.file, Always: c.Always, Cards: append([]sim.CardID{}, c.ID.Cards()...), Elites: elitesOf(c.ID), Was: b.text,
	}
	always, err := b.always()
	if err != nil {
		one.Locked = "some of what's always true is written as code, so you can only change it in its file"
		return one
	}
	one.Draft.Always = always
	return one
}

func elitesOf(id sim.ClassID) []string {
	all := []string{}
	for _, card := range sim.EveryDelveCard() {
		if k := card.Kind(); slices.Contains(k.Classes, id) {
			all = append(all, k.Name)
		}
	}
	return all
}

const table = "table "

// always reads always = { effects = { relentless = 2, fleet_footwork = true } }.
func (b block) always() ([]strength, error) {
	text := b.value("always")
	if text == "" {
		return []strength{}, nil
	}
	inside := again(table + text)
	if len(inside.fields) != 1 || inside.has("effects") == "" {
		return nil, errCode
	}
	return strengthsIn(inside.value("effects"))
}

func strengthsIn(text string) ([]strength, error) {
	e, err := expression(text)
	if err != nil {
		return nil, err
	}
	list, ok := e.(*ast.TableExpr)
	if !ok {
		return nil, errCode
	}
	all := []strength{}
	for _, f := range list.Fields {
		s, ok := strengthOf(f)
		if !ok {
			return nil, errCode
		}
		all = append(all, s)
	}
	return all, nil
}

func strengthOf(f *ast.Field) (strength, bool) {
	key, ok := f.Key.(*ast.StringExpr)
	if !ok {
		return strength{}, false
	}
	if _, yes := f.Value.(*ast.TrueExpr); yes {
		return strength{key.Value, 0}, true
	}
	n, ok := literal(f.Value).(float64)
	return strength{key.Value, int(n)}, ok
}

func alwaysLua(all []strength) string {
	if len(all) == 0 {
		return ""
	}
	var list []string
	for _, s := range all {
		value := "true"
		if s.N > 0 {
			value = fmt.Sprint(s.N)
		}
		list = append(list, s.ID+" = "+value)
	}
	return "{ effects = { " + strings.Join(list, ", ") + " } }"
}

// classTrial is what the game makes of a class you've changed.
type classTrial struct {
	layers
	Problem string            `json:"problem,omitempty"`
	Always  string            `json:"always"`
	Says    map[string]string `json:"says"` // what each fragment does, by what the page calls it
	real    map[string]string // the ID that each new fragment gets
}

func (b *builder) tryClass(d classDraft, was string) (*classTrial, error) {
	t, err := b.changeClass(d, was)
	if err != nil {
		return nil, err
	}
	if _, err := b.load(t.files, b.prices()); err != nil {
		t.Problem = err.Error()
		return t, nil
	}
	t.Always = sim.ClassID(d.ID).Kind().Always
	for _, f := range d.Fragments {
		t.Says[f.ID] = sim.FragmentID(t.real[f.ID]).Kind().Text
	}
	return t, nil
}

// saveClass only saves something that the game can load.
func (b *builder) saveClass(d classDraft, was string) (*page, error) {
	t, err := b.tryClass(d, was)
	if err != nil {
		return nil, err
	}
	if t.Problem != "" {
		return nil, errors.New(t.Problem)
	}
	return b.writeAll(t.layers)
}

var errClassMoved = errors.New("this class has changed in its files since you opened it. Reload the page to get the new one")

// changeClass works out every line that would change.
func (b *builder) changeClass(d classDraft, was string) (*classTrial, error) {
	if _, err := b.load(b.files(), b.prices()); err != nil {
		return nil, err
	}
	all, err := b.classes()
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(all, func(c class) bool { return c.Draft.ID == d.ID })
	if i < 0 || all[i].Was != was {
		return nil, errClassMoved
	}
	t := &classTrial{layers: b.unchanged(), Says: map[string]string{}, real: map[string]string{}}
	if err := errors.Join(t.writeClass(all[i], d), t.writeFragments(all[i], d)); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *classTrial) writeClass(was class, d classDraft) error {
	if i := slices.IndexFunc(d.Always, func(s strength) bool { return !isWord(s.ID) }); i >= 0 {
		return fmt.Errorf("%q can't be an effect", d.Always[i].ID) // because it's written into code
	}
	_, err := t.rewrite("class", d.ID, func(b block) (string, error) {
		text := changed(b.text, "name", quote(was.Draft.Name), quote(d.Name), "id", " ")
		text = changed(text, "text", quote(was.Draft.Text), quote(d.Text), "name", " ")
		if was.Locked != "" {
			return text, nil
		}
		return changed(text, "always", alwaysLua(was.Draft.Always), alwaysLua(d.Always), "", "\n  "), nil
	})
	return err
}

func isWord(text string) bool {
	return text != "" && !strings.ContainsFunc(text, func(r rune) bool { return !inWord(r) })
}

func (t *classTrial) writeFragments(was class, d classDraft) error {
	taken, err := findBlocks(t.files, "fragment")
	if err != nil {
		return err
	}
	ids := slices.Collect(maps.Keys(taken))
	for _, f := range d.Fragments {
		if err := t.putFragment(was, f, &ids); err != nil {
			return err
		}
	}
	for _, id := range d.Gone {
		if _, err := t.rewrite("fragment", id, func(block) (string, error) { return "", nil }); err != nil {
			return err
		}
	}
	return nil
}

func (t *classTrial) putFragment(was class, f fragmentDraft, taken *[]string) error {
	if f.Was == "" {
		return t.addFragment(was, f, taken)
	}
	return t.writeFragment(f)
}

func (t *classTrial) writeFragment(f fragmentDraft) error {
	t.real[f.ID] = f.ID
	_, err := t.rewrite("fragment", f.ID, func(b block) (string, error) {
		if b.text != f.Was {
			return "", errClassMoved
		}
		return b.changeFragment(f)
	})
	return err
}

// addFragment puts a new one with the class's others. The game makes sure that every class has some.
func (t *classTrial) addFragment(was class, f fragmentDraft, taken *[]string) error {
	id := idFor(f.Name)
	if id == "" {
		return errors.New("every new fragment needs a name")
	}
	if slices.Contains(*taken, id) {
		return fmt.Errorf("there's already a fragment with the ID %s, so it needs another name", id)
	}
	*taken, t.real[f.ID] = append(*taken, id), id
	f.ID = id
	lua, err := f.newLua(was.Draft.ID)
	if err != nil {
		return err
	}
	return t.add(was.Fragments[0].File, lua)
}
