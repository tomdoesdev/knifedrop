package run

import (
	"fmt"
	"slices"
	"strings"

	core "knifedrop/content"
	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/words"
)

// Progress is how far along each effect of one thing is, so that players can
// plan for it.
func (s *state) progress(p *core.Pack, id ID, effects []core.Effect) []words.Now {
	beside := s.Hero.Beside(id, p)
	out := make([]words.Now, len(effects))
	for i, e := range effects {
		if n := p.Near(e, beside); n > 0 {
			out[i].Amount = most(p, p.Meaning(e), n)
		}
		if s.Combat != nil {
			now := s.Combat.Tally(combat.EffectKey{ID: id, Index: i})
			out[i].Seen, out[i].Used = now.Seen, now.Spent(e.Limit, s.Combat.Turn)
		}
	}
	return out
}

// Most is the strength with some neighbours, up to what anyone can have.
func most(p *core.Pack, e core.Effect, neighbours int) int {
	if e.Op == "aura" {
		return p.Auras[e.Aura].Fit(e.Strength(neighbours))
	}
	return e.Strength(neighbours)
}

// About says all that a piece of equipment does. The first part is short
// enough for a card on the table. The second explains the cards it adds and
// the conditions it gives, because you need to know before you take it.
func about(p *core.Pack, g core.Gear, now ...words.Now) (short, details string) {
	all := []string{words.Gives(p, g.Effects)}
	var names []string
	for _, key := range slices.Compact(slices.Sorted(slices.Values(g.Cards))) {
		card := face(0, p.Cards[key], p)
		names = append(names, copies(card.Name, g.Cards, key))
		text := fmt.Sprintf("%s (%s): %s", card.Name, words.Price(p, card), words.Sentences(words.DescribeCard(card).Lines))
		all = append(all, strings.TrimSuffix(text, ": "))
		if text := words.Gives(p, p.Cards[key].Effects); !slices.Contains(all, text) {
			all = append(all, text)
		}
	}
	short = words.Does(p, g, now...)
	if len(names) > 0 {
		short = strings.TrimSpace(short + " Adds " + words.List(names) + " to each fight.")
	}
	return short, strings.Join(slices.DeleteFunc(all, func(s string) bool { return s == "" }), " ")
}

func copies(name string, cards []string, key string) string {
	n := 0
	for _, c := range cards {
		if c == key {
			n++
		}
	}
	if n == 1 {
		return name
	}
	return fmt.Sprintf("%d × %s", n, name)
}

func itemText(p *core.Pack, g core.Gear, now ...words.Now) string {
	short, details := about(p, g, now...)
	return strings.TrimSpace(short + " " + details)
}
