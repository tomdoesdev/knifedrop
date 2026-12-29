package player_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// brokenFight has an effect that works as the fight starts, and breaks once you have block.
func brokenFight(t *testing.T, hook string) *sim.Run {
	t.Helper()
	draft := fmt.Sprintf(`
effect { id = "debug_brittle", name = "Brittle", text = "Test", %s = function(game) if game.block > 0 then error("brittle") end return 0 end }
aura { id = "debug_brittle", name = "Brittle", effects = { debug_brittle = 1 }, max_stacks = 1 }`, hook)
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"draft.lua": {Data: []byte(draft)}})
	check.NoError(t, err)
	p, err := headless.Play(cat, "fight", strings.NewReader(`{"setup":{"seed":1,"always":["debug_brittle"],"hand":["debug_hit","debug_block"],"draw":["debug_block"],"enemies":[{"id":"debug_rat","at":"r1","health":40},{"id":"debug_rat","at":"r2","health":40}]}}`))
	check.NoError(t, err)
	p.Run.Fight.Block = 3
	return p.Run
}

func panics(do func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	do()
	return false
}

// Whichever kind of rule breaks, you still see everyone and everything you're holding. Without a
// guard it has to panic, or a scenario could pass with a broken rule in it.
func TestGuardShowsWhatItCan(t *testing.T) {
	for hook, turn := range map[string]bool{
		"before_attack": false, "before_cost": false, "before_repeat": false, "before_scale": false,
		"before_dodge": false, "on_wait": true, // your block already covers what you would dodge
	} {
		t.Run(hook, func(t *testing.T) {
			r := brokenFight(t, hook)
			told := 0
			g := &player.Guard{Report: func(any) { told++ }}
			look, frame := g.Look(r), g.Frame(r)
			check.FatalIf(t, told != 1, "told %d times about 1 problem", told)
			checkStillShown(t, look, turn)
			checkStillShown(t, frame, turn)
			check.ErrorIf(t, !panics(func() { player.Look(r) }), "a broken rule has to panic without a guard")
		})
	}
}

func checkStillShown(t *testing.T, v player.View, unknown bool) {
	t.Helper()
	check.FatalIf(t, len(v.Hand) != 2 || len(v.Enemies) != 2, "saw %d cards and %d enemies", len(v.Hand), len(v.Enemies))
	check.ErrorIf(t, v.Unknown != unknown, "the turn being unknown: %t, want %t", v.Unknown, unknown)
	for i := range v.Hand {
		c := v.Hand[i].Inspect()
		check.ErrorIf(t, c.Name == "" || len(c.Signs) == 0, "a card has no face: %+v", c)
	}
}
