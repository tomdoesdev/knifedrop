package sim

import "slices"

// Note is what something on a card or in a plan means, for anyone who doesn't know it yet. A
// card only names it, so that its own words stay short, and it's never explained twice.
type Note struct {
	Sign Sign   `json:"sign"`
	Name string `json:"name"`
	Text string `json:"text"`
}

// The things a card can do that need explaining, and aren't auras.
var explained = map[string]Note{
	SignBonusCard: {Name: "Bonus card", Text: "if you don't play it, it doesn't help you recover exertion"},
	SignDelaying:  {Name: "Delayed", Text: "lands 1 turn later, but does more damage"},
	SignSpringing: {Name: "Trap", Text: "place it in an empty rank. It affects the next enemy you move there"},
}

// Notes explains everything in some signs that needs it, once each.
func Notes(lines []Signs) []Note {
	notes := []Note{}
	for _, s := range slices.Concat(lines...) {
		n, ok := s.note()
		if ok && !slices.ContainsFunc(notes, func(o Note) bool { return o.Name == n.Name }) {
			notes = append(notes, n)
		}
	}
	return notes
}

func (s Sign) note() (Note, bool) {
	if s.Coin {
		a := AuraID(s.Means).Kind()
		return Note{Sign: s, Name: a.Name, Text: a.explained(a.stacksIn(s), s.On, Term{Turns: s.Turns, Until: s.Until})}, true
	}
	n, ok := explained[s.Means]
	n.Sign = Sign{Means: s.Means}
	return n, ok
}

// Explained is what a card does, and what that means, for anywhere there's only room for a
// sentence.
func (c CardKind) Explained() string {
	text := c.Text
	for _, n := range slices.Concat(c.KeywordNotes(), Notes(c.Signs)) {
		text += ". " + n.Name + ": " + n.Text
	}
	return text
}
