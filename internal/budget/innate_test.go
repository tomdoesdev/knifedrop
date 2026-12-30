package budget

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

func TestGuaranteedAttackInOpeningHand(t *testing.T) {
	cat, e := sim.Compile(os.DirFS("../../assets/content"), fstest.MapFS{"card.lua": {Data: []byte(`card{id="debug_ready",name="Ready",cost="2+",keywords={"innate"},on_use={damage(4)}}`)}})
	check.NoError(t, e)
	d := Deck{Name: "Ready", Adventurer: "marta", Cards: append(slices.Repeat([]sim.CardID{"thick_hide"}, 9), "debug_ready")}
	p, e := Read(cat, os.DirFS("../.."), File)
	check.NoError(t, e)
	score := p.ScoreDeck(d, testRules)
	misses := 0
	for seed := range uint64(50) {
		f, _ := cat.NewFight(seed, sim.Setup{Deck: d.Cards, Adventurer: d.Adventurer, MaxHealth: 50, Health: 50}, []sim.Enemy{cat.NewEnemy("skeleton", 0)})
		if !slices.ContainsFunc(f.Hand, func(card sim.Card) bool { return card.ID == "debug_ready" }) {
			misses++
		}
	}
	check.FatalIf(t, misses != 0 || score.NoHit != 0, "misses %d, estimated %g%%", misses, score.NoHit)
	d.Cards = slices.Repeat([]sim.CardID{"debug_ready"}, sim.CardsATurn)
	d.Cards = append(d.Cards, "thick_hide")
	check.FatalIf(t, p.ScoreDeck(d, testRules).NoGuard != 100, "ordinary defense displaced a guaranteed attack")
}

func TestInnateGuardAndOpeningLimit(t *testing.T) {
	cat, err := sim.Compile(os.DirFS("../../assets/content"), fstest.MapFS{"card.lua": {Data: []byte(`
		card{id="debug_ready_guard",name="Guard",cost="1-6",keywords={"innate"},on_use={block(4)}}
		card{id="debug_ready_attack",name="Hit",cost="1-6",keywords={"innate"},on_use={damage(4)}}`)}})
	check.NoError(t, err)
	p, err := Read(cat, os.DirFS("../.."), File)
	check.NoError(t, err)
	d := Deck{Name: "Prepared", Adventurer: "marta", Cards: []sim.CardID{"debug_ready_guard", "debug_ready_attack", "punch", "punch", "punch", "punch"}}
	s := p.ScoreDeck(d, testRules)
	check.FatalIf(t, s.NoGuard != 0 || s.NoHit != 0, "both guaranteed, got %g, %g", s.NoGuard, s.NoHit)
	// One of eleven innate cards must miss a ten-card hand. The ordinary
	// guard cannot replace that eleventh card, even if it is also a defense.
	d.Cards = append(slices.Repeat([]sim.CardID{"debug_ready_attack"}, sim.OpeningLimit), "debug_ready_guard", "brace")
	score := p.ScoreDeck(d, testRules)
	if want := 100.0 / (sim.OpeningLimit + 1); score.NoGuard != want {
		t.Fatalf("expected %g%% chance of no guard, got %g%%", want, score.NoGuard)
	}
}
