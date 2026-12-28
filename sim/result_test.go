package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// A sweep can defeat two namesakes at once. Keep both identities on the
// original swing, even after the surviving line has closed up.
func TestPlayResultSweep(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0), cat.NewEnemy("debug_ogre", 1), cat.NewEnemy("debug_ogre", 2))
	f.Hand = []Card{{ID: "debug_sweep", Num: 22}}
	f.Enemies[0].Health, f.Enemies[1].Health = 1, 2
	first, second := f.Enemies[0].num, f.Enemies[1].num
	events := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	p := events[0].Play
	check.FatalIf(t, p == nil || p.Aim != first || events[0].Card.Num != 22, "lost the original card or aim")
	check.ErrorIf(t, !slices.Equal(p.Defeated[1], []Subject{first, second}), "defeated: %v", p.Defeated)
	for _, e := range events {
		if e.Kind == EnemyHurt {
			check.ErrorIf(t, e.After.Health != 0 || !e.Lethal || e.Swing != 1, "lost the lethal blow on %d", e.Who)
		}
	}
}

// A reaction can defeat a second enemy between an impact and its death
// animation. The finisher still belongs only to the direct target.
func TestPlayResultSeparatesReactions(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0), cat.NewEnemy("debug_ogre", 1))
	f.SetAura(You, AuraStack{Aura: "debug_follow_through", Stacks: 1})
	f.Hand = made("debug_hit")
	f.Enemies[0].Health, f.Enemies[1].Health = 1, 1
	first := f.Enemies[0].num
	p := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})[0].Play
	check.FatalIf(t, f.Outcome != Won, "spill did not defeat the second opponent")
	check.ErrorIf(t, !slices.Equal(p.Defeated[1], []Subject{first}) || len(p.Defeated) != 1, "reaction joined the finisher: %v", p.Defeated)
}

// Two changes on the same enemy should play the targeted effect once.
func TestPlayResultDirectTargets(t *testing.T) {
	cat := withContent(t, `card { id = "mark", name = "Mark", cost = 1, on_use = { delay(), apply("stunned") } }`)
	f, target := cat.ogreFight()
	f.Hand = made("mark")
	p := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})[0].Play
	check.ErrorIf(t, !slices.Equal(p.Reached, []Subject{target}), "targets: %v", p.Reached)
}

// Later reactions must not change the block and health shown at impact.
func TestImpactTotals(t *testing.T) {
	f, _ := testCatalog().ogreFight()
	f.Block, f.KeptBlock = 2, 4
	f.hurtPlayer(f.Enemies[0], Sum{{N: 4}}, 0, Physical)
	f.gainBlock(3)
	f.hurt(You, 3, Physical)
	f.heal(2)
	want := []Vitals{{50, 2, 2}, {50, 5, 2}, {47, 5, 2}, {49, 5, 2}}
	check.FatalIf(t, len(f.events) != len(want), "got %d events", len(f.events))
	check.ErrorIf(t, f.events[0].Incoming.Enemy != "debug_ogre", "lost the attacker")
	for i, e := range f.events {
		check.ErrorIf(t, e.After != want[i], "event %d has %v, want %v", i, e.After, want[i])
	}
}

// Only a complete dodge avoids retaliation. Even if dodging prevents
// all the remaining damage, a blow that touched block made contact.
func TestDodgeIsPartOfTheStrike(t *testing.T) {
	cat := withContent(t, `
		effect { id = "prick", name = "Prick", text = "?", adds = "damage_returned" }
		aura { id = "briars", name = "Briars", effects = { prick = 2 } }`)
	for _, tc := range []struct {
		block, exertion int
		dodge           Dodging
		lost, returned  int
	}{
		{0, 0, Dodging{8, 3}, 0, 0},
		{2, 0, Dodging{6, 2}, 0, 2},
		{2, 8, Dodging{3, 1}, 3, 2},
	} {
		f := cat.workshopFight("debug_fleet_footed", "briars")
		f.Block, f.Exertion = tc.block, tc.exertion
		events := f.pass(t)
		strikes := collect(events, func(e Event) (Event, bool) { return e, e.Kind == PlayerAttacked })
		check.FatalIf(t, len(strikes) != 1, "expected a single strike, got %v", events)
		hit := strikes[0]
		check.ErrorIf(t, hit.Incoming.Dodge != tc.dodge || hit.Blocked != tc.block || hit.Amount != tc.lost, "unexpected outcome for %+v: %s", tc, hit)
		check.ErrorIf(t, hit.After.Health != 50-tc.lost || f.Enemies[0].Health != 100-tc.returned, "wrong totals for %+v", tc)
	}
}
