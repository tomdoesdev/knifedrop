package content

import (
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Compared with trying every way there is, in small phases.
func TestReveals(t *testing.T) {
	luck := rand.New(rand.NewPCG(5, 5))
	found := map[bool]int{}
	for range 4000 {
		p, ph := anyPhase(luck)
		got, ok := p.Reveals(ph, ph.Cards, func([]string) {})
		found[ok]++
		check.FatalIf(t, ok != p.possible(ph, ph.Opening, ph.Cards, nil), "%t for %+v in %+v", ok, ph, p.Rooms)
		check.FatalIf(t, ok && !p.keeps(ph, got), "%v breaks %+v in %+v", got, ph, p.Rooms)
	}
	check.ErrorIf(t, min(found[true], found[false]) < 200, "too few of one kind: %v", found)
}

// AnyPhase has a few mysteries and some limits. Often no deal fits them.
func anyPhase(luck *rand.Rand) (*Pack, Phase) {
	p, ph := &Pack{Rooms: map[string]Room{}}, Phase{Limits: map[string]int{}}
	kinds := []string{"shop", "event", "fight"}
	for _, kind := range kinds {
		p.Rooms[kind] = Room{Kind: kind}
		if luck.IntN(3) > 0 {
			ph.Limits[kind] = luck.IntN(3)
		}
	}
	for _, card := range []string{"a", "b", "c", "d"}[:1+luck.IntN(4)] {
		ph.Cards = append(ph.Cards, card)
		p.Rooms[card] = Room{Kind: "mystery", Outcomes: some(luck, 1+luck.IntN(3), kinds)}
	}
	ph.Opening = some(luck, 3, []string{"mystery", "mystery", "shop", "event"})
	return p, ph
}

func some(luck *rand.Rand, n int, of []string) (out []string) {
	for range n {
		out = append(out, of[luck.IntN(len(of))])
	}
	return out
}

// Possible tries everything, one place at a time.
func (p *Pack) possible(ph Phase, places, cards, so []string) bool {
	if len(places) == 0 {
		return within(ph, so)
	}
	if places[0] != "mystery" {
		return p.possible(ph, places[1:], cards, append(slices.Clone(so), places[0]))
	}
	for i, card := range cards {
		rest := slices.Delete(slices.Clone(cards), i, i+1)
		if slices.ContainsFunc(p.Rooms[card].Outcomes, func(room string) bool {
			return p.possible(ph, places[1:], rest, append(slices.Clone(so), p.Rooms[room].Kind))
		}) {
			return true
		}
	}
	return false
}

func within(ph Phase, kinds []string) bool {
	for kind, limit := range ph.Limits {
		others := slices.DeleteFunc(slices.Clone(kinds), func(k string) bool { return k == kind })
		if len(kinds)-len(others) > limit {
			return false
		}
	}
	return true
}

// Keeps checks an answer: real outcomes, each card once, and all the limits.
func (p *Pack) keeps(ph Phase, all []Reveal) bool {
	kinds := slices.DeleteFunc(slices.Clone(ph.Opening), func(k string) bool { return k == "mystery" })
	left := slices.Clone(ph.Cards)
	for _, r := range all {
		i := slices.Index(left, r.Card)
		if i < 0 || !slices.Contains(p.Rooms[r.Card].Outcomes, r.Room) {
			return false
		}
		left = slices.Delete(left, i, i+1)
		kinds = append(kinds, p.Rooms[r.Room].Kind)
	}
	return len(kinds) == 3 && within(ph, kinds)
}
