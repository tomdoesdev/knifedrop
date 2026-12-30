package sim

import (
	"slices"
	"strings"
)

// Note is what something on a card or in a plan means, for anyone who doesn't know it yet. A
// card only names it, so that its own words stay short, and it's never explained twice.
type Note struct {
	Sign Sign   `json:"sign"`
	Name string `json:"name"`
	Text string `json:"text"`

	Lasts string `json:"lasts,omitempty"` // how long it's for, if it's an aura that ends
}

// Whole is what it means and how long it's for, for anywhere that's all one sentence.
func (n Note) Whole() string {
	if n.Lasts != "" {
		return n.Text + ", " + n.Lasts
	}
	return n.Text
}

// The things a card can do that need explaining, and aren't auras.
var explained = map[string]Note{
	SignBonusCard: {Name: "Bonus card", Text: "an extra card, which doesn't count as one of yours that you left unplayed"},
	SignDelaying:  {Name: "Delayed", Text: "lands 1 turn later, but does more damage"},
}

// Notes explains everything in some signs that needs it, once each.
func (cat *Catalog) Notes(lines []Signs) []Note {
	notes := []Note{}
	for _, s := range slices.Concat(lines...) {
		n, ok := s.note(cat)
		if ok && !slices.ContainsFunc(notes, func(o Note) bool { return o.Name == n.Name }) {
			notes = append(notes, n)
		}
	}
	return notes
}

func (s Sign) note(cat *Catalog) (Note, bool) {
	if s.Coin {
		a := AuraID(s.Means).Kind(cat)
		if a.Hidden {
			return Note{}, false
		}
		return Note{Sign: s, Name: a.Name, Text: a.words(a.stacksIn(s), s.On), Lasts: strings.TrimSpace(Term{Turns: s.Turns, Until: s.Until}.words())}, true
	}
	if s.Puts != "" {
		k := s.Puts.kind(cat)
		return Note{Sign: Sign{Means: s.Means}, Name: k.Name, Text: k.Words(cat)}, true
	}
	n, ok := explained[s.Means]
	n.Sign = Sign{Means: s.Means}
	return n, ok
}

// Explained is what a card does, and what that means, for anywhere there's only room for a
// sentence.
func (c CardKind) Explained(cat *Catalog) string {
	text := c.Text
	for _, n := range slices.Concat(c.KeywordNotes(), cat.Notes(c.Signs)) {
		text += ". " + n.Name + ": " + n.Whole()
	}
	return text
}
