package sim

import (
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// Keyword is a rule that many cards share, so that each one only has to name it. A card lists its
// own in "keywords". An effect can give one to some of your cards, or take it away.
type Keyword string

const (
	Unplayable Keyword = "unplayable"
	Innate     Keyword = "innate"
	Retain     Keyword = "retain"
	Ethereal   Keyword = "ethereal"
	Expend     Keyword = "expend"
	Purge      Keyword = "purge"
	Movement   Keyword = "movement"
)

// Name is what it's called on a card.
func (w Keyword) Name() string { return capital(string(w)) }

// meaning is what a keyword does.
type meaning struct {
	word Keyword
	text string
}

// keywords is all of them, in the order a card lists them.
var keywords = []meaning{
	{Unplayable, "you can't play this card"},
	{Innate, "always in your first hand of a fight"},
	{Retain, "stays in your hand when your turn ends"},
	{Ethereal, "removed for the rest of the fight if you don't play it this turn"},
	{Expend, "removed for the rest of the fight once you play it"},
	{Purge, "removed for the rest of the run once you play it"},
	{Movement, "you must be able to move to use this"},
}

// EveryKeyword is all of them, in order.
func EveryKeyword() []Keyword {
	var all []Keyword
	for _, k := range keywords {
		all = append(all, k.word)
	}
	return all
}

// Explain says what a keyword means.
func (w Keyword) Explain() string {
	k, _ := find(keywords, func(k meaning) bool { return k.word == w })
	return k.text
}

func isKeyword(name string) bool { return slices.Contains(EveryKeyword(), Keyword(name)) }

// Has says whether a card has a keyword.
func (c CardKind) Has(w Keyword) bool { return slices.Contains(c.Keywords, w) }

// goes is whether something takes it out of the fight, so you might not see it again.
func (c CardKind) goes() bool { return c.Has(Expend) || c.Has(Purge) || c.Has(Ethereal) }

// readKeywords reads a card's own.
func readKeywords(d *definition) []Keyword {
	var words []Keyword
	for _, name := range d.list("keywords") {
		if !isKeyword(name) {
			d.fail("there's no keyword called %q", name)
			return nil
		}
		words = append(words, Keyword(name))
	}
	for _, pair := range [][2]Keyword{{Retain, Ethereal}, {Expend, Purge}} {
		if slices.Contains(words, pair[0]) && slices.Contains(words, pair[1]) {
			d.fail("can't have both %s and %s", pair[0], pair[1])
		}
	}
	return inOrder(words)
}

// inOrder puts keywords in the order a card lists them, once each.
func inOrder(words []Keyword) []Keyword {
	var sorted []Keyword
	for _, k := range keywords {
		if slices.Contains(words, k.word) {
			sorted = append(sorted, k.word)
		}
	}
	return sorted
}

// everyKind is every card of yours that isn't only there to get in your way.
const everyKind = "all"

// rewording is a keyword that an effect gives to some of your cards, or takes away from them.
type rewording struct {
	word  Keyword
	takes bool
	who   []string // shapes, IDs of cards, or everyKind
}

// keywordSigns is the closest there is to each of them, for an effect that gives you one.
var keywordSigns = map[Keyword]Signs{
	Movement:   means(SignStepping),
	Unplayable: means(SignNo, SignExerting), Innate: means(SignStarting), Retain: means(SignHoldingOn),
	Ethereal: means(SignEnding, SignNo), Expend: means(SignNo, SignDrawing), Purge: means(SignNo, SignDrawing),
}

func (r rewording) signs() Signs {
	which := SignAnyCard
	if slices.Equal(r.who, []string{string(Attack)}) {
		which = SignAttackCard
	}
	line := means(which, SignThen)
	if r.takes {
		line = means(which, SignThen, SignNo)
	}
	return slices.Concat(line, keywordSigns[r.word])
}

func (r rewording) covers(id CardID, k CardKind) bool {
	shape := k.Shape()
	return slices.ContainsFunc(r.who, func(who string) bool {
		return who == string(id) || k.CountsAs(Shape(who)) || who == everyKind && shape != Junk
	})
}

// readRewordings reads give_keywords and take_keywords, such as { retain = "defend" }.
func readRewordings(d *definition) []rewording {
	return append(d.rewordings("give_keywords", false), d.rewordings("take_keywords", true)...)
}

func (d *definition) rewordings(field string, takes bool) []rewording {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	who := map[string][]string{}
	t.ForEach(func(k, v lua.LValue) { who[k.String()] = d.oneOrMore(field, v) })
	var all []rewording
	for _, name := range slices.Sorted(maps.Keys(who)) { // because Lua has no order
		if !isKeyword(name) {
			d.fail("there's no keyword called %q", name)
		}
		all = append(all, rewording{Keyword(name), takes, who[name]})
	}
	return all
}

// oneOrMore reads a name, or a list of them.
func (d *definition) oneOrMore(field string, v lua.LValue) []string {
	switch v := v.(type) {
	case lua.LString:
		return []string{string(v)}
	case *lua.LTable:
		return d.namesIn(v, field)
	}
	d.fail("%s should say which cards each keyword is for", field)
	return nil
}

var shapes = []Shape{Attack, Defend, Trick, Storm, Junk, Carry}

// isSort is whether it's a card, or a sort of card.
func (c content) isSort(who string) bool {
	_, card := c.cards[CardID(who)]
	return card || who == everyKind || slices.Contains(shapes, Shape(who))
}

// checkRewordings makes sure that every card or sort of card they name is real.
func (in *interpreter) checkRewordings() error {
	for _, e := range in.effects {
		for _, r := range e.rewords {
			if who, stray := find(r.who, func(who string) bool { return !in.isSort(who) }); stray {
				return in.wrong("effect", string(e.ID), ": there's no card or sort of card called %q", who)
			}
		}
	}
	return nil
}

// reworded is a card with whatever your effects do to its keywords. If one gives a keyword and
// another takes it away, it's gone.
func (f *Fight) reworded(id CardID, k CardKind) CardKind {
	var given, taken []Keyword
	for _, r := range f.rewordings() {
		switch {
		case !r.covers(id, k):
		case r.takes:
			taken = append(taken, r.word)
		default:
			given = append(given, r.word)
		}
	}
	if given != nil || taken != nil {
		k.Keywords = slices.DeleteFunc(inOrder(slices.Concat(k.Keywords, given)), func(w Keyword) bool { return slices.Contains(taken, w) })
	}
	return k
}

// rewordings is everything that your effects do to keywords.
func (f *Fight) rewordings() []rewording {
	var all []rewording
	for _, g := range f.grants {
		if g.on != You {
			continue
		}
		for _, p := range g.aura.Kind().parts {
			all = append(all, p.rewords...)
		}
	}
	return all
}

// HasKeyword says whether a card has one now, with your effects counted.
func (f *Fight) HasKeyword(card Card, w Keyword) bool { return f.Kind(card).Has(w) }

// Words is what the card does. Its keywords aren't in there, because a client shows them apart.
func (c CardKind) Words() Description {
	if len(c.Description) == 0 && len(c.Keywords) > 0 && c.Text != "" {
		return Description{{Text: capital(c.Text) + "."}}
	}
	return c.Description
}

// KeywordNotes explains each of a card's keywords.
func (c CardKind) KeywordNotes() []Note {
	var notes []Note
	for _, w := range c.Keywords {
		notes = append(notes, Note{Name: w.Name(), Text: w.Explain()})
	}
	return notes
}

// Plainly is everything on a card, for anywhere that can only show text.
func (c CardKind) Plainly() string { return c.Aloud(c.Words()) }

// Aloud puts a card's keywords in front of what it does, which can be different in a fight.
func (c CardKind) Aloud(words Description) string {
	var all strings.Builder
	for _, w := range c.Keywords {
		all.WriteString(w.Name() + ". ")
	}
	if len(words) == 0 {
		return all.String() + c.Text
	}
	return all.String() + words.String()
}
