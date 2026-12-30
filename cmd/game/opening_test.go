package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// Advance the same clock as Update but leave the cues in the batch so
// the test can compare what the player hears with the sprites on screen.
func (c controls) stepOpening() {
	c.now += c.dt
	c.fading()
	c.rolling()
	c.move()
}

// Each part of the opening should fit within a third of a second. The
// old sequence spent more than a second on the stacks before the fade.
func (c controls) waitOpening(t *testing.T, ready func() bool) {
	t.Helper()
	for range 20 {
		c.stepOpening()
		if ready() {
			return
		}
	}
	t.Fatalf("opening stalled in %s at %.0f ms", c.where(), c.now)
}

// A real click must start the fade on the next tick. There should be
// exactly one opening deal and roll, both on the incoming stage.
func TestOpeningOnCombatStage(t *testing.T) {
	c := stackTable(t)
	c.click(t, "stack2")
	c.stepOpening()
	check.FatalIf(t, c.fade == nil || c.fighting() || len(c.cues) != 0, "fight started playing on the stacks")
	c.waitOpening(t, c.fighting)
	check.FatalIf(t, !c.busy() || len(c.view.Hand) == 0, "expected the opening hand during the fade")
	check.FatalIf(t, len(c.combat().dice) != 0 || len(c.cues) != 2 || c.cues[0][0] != "fight" || c.cues[1][0] != "turn", "opening cues before the roll: %v", c.cues)
	c.waitOpening(t, func() bool { return len(c.combat().dice) > 0 })
	dice := c.combat().dice
	check.FatalIf(t, !c.busy() || len(dice) == 0 || dice[0].rolled != c.now || len(c.cues) != 3 || c.cues[2][0] != "discard", "roll out of sync: %v", c.cues)
	c.finish(t)
	check.ErrorIf(t, !slices.Equal(c.combat().dice, dice) || len(c.cues) != 3+len(dice), "expected one landing per die: %v", c.cues)
	c.checkView(t)
}

// Scripts may skip across both screens at once. A player can also skip mid-roll.
func TestOpeningSkip(t *testing.T) {
	for _, when := range []string{"before", "fade", "roll"} {
		t.Run(when, func(t *testing.T) {
			c := stackTable(t)
			c.click(t, "stack2")
			switch when {
			case "before":
				c.hurry()
			case "fade":
				c.frame(t, nowhere)
				c.hurry()
			case "roll":
				c.skipOpeningRoll(t)
			}
			c.checkSkippedOpening(t)
		})
	}
}

// A skip should leave a playable first turn and preserve the next turn's timeline.
func (c controls) checkSkippedOpening(t *testing.T) {
	t.Helper()
	c.frame(t, nowhere)
	check.FatalIf(t, !c.fighting() || c.busy() || c.view.Round != 1 || len(c.combat().dice) == 0, "skip lost the opening hand")
	for _, d := range c.combat().dice {
		check.ErrorIf(t, !d.landed, "die %d still tumbling", d.num)
	}
	c.checkView(t)
	c.key(t, ebiten.KeyE)
	check.ErrorIf(t, c.session.Run.Fight.Round != 2 || !c.busy(), "next turn lost its normal playback")
}

// The end-turn key must stay locked while the opening roll is in flight.
func (c controls) skipOpeningRoll(t *testing.T) {
	t.Helper()
	for range 36 {
		c.frame(t, nowhere)
	}
	c.key(t, ebiten.KeyE)
	check.FatalIf(t, !c.fighting() || !c.busy() || c.session.Run.Fight.Round != 1, "end turn interrupted the roll")
	c.key(t, ebiten.KeySpace)
}

// The save already includes the opening roll. Reloading during a fade
// must not reveal an old scene or replay that first turn over the save.
func TestOpeningContinue(t *testing.T) {
	a := newTestApp(t)
	a.seed = 11
	a.choice.Delve = "crown"
	a.playAs("pip")
	t.Cleanup(func() { check.NoError(t, a.close()) })
	pile := first(a.view.Row.Stacks.Piles, func(p player.Stack) bool { return p.Top != nil && p.Pass == nil && p.Use != nil })
	check.FatalIf(t, pile == nil || !a.do(*pile.Use), "no opening fight")
	a.dt = 1000.0 / 60
	a.rolling()
	check.FatalIf(t, a.fade == nil || a.fade.change == nil, "expected the outgoing fade")
	a.carryOn()
	check.FatalIf(t, !a.fighting() || a.busy() || a.fade != nil || len(a.opening) != 0, "the previous transition survived resuming")
	a.checkView(t)
}

// Rolling a die can already do something. Each number starts from before
// that and moves once for each die, instead of starting where it ends up.
func TestOpeningNumbers(t *testing.T) {
	block := func(v player.View) int { return v.Block }
	for enchantment, each := range map[string]struct {
		shown func(player.View) int
		by    int
	}{
		"debug_lively": {block, 1},
		"debug_noisy":  {func(v player.View) int { return v.Threat }, 1},
		"debug_thorny": {func(v player.View) int { return v.Health }, -2},
		"debug_spiky":  {func(v player.View) int { return v.Enemies[1].Health }, -1},
	} {
		t.Run(enchantment, func(t *testing.T) {
			die := "debug_same_die:" + enchantment
			c := newBoard(t, headless.Bringing{Adventurer: "debug_roller", Health: 40, Threat: 10, YourDice: []string{die, die}}, oneFight("debug_pack"))
			c.do(sim.Command{Kind: sim.SelectSlot, Place: 1})
			c.finish(t)
			check.FatalIf(t, !c.do(sim.Command{Kind: sim.CommitLine}), "no fight: %s", c.trouble)
			seen := c.watchOpening(each.shown)
			end := each.shown(player.Look(c.session.Run))
			want := []int{end - 2*each.by, end - each.by, end}
			check.ErrorIf(t, !slices.Equal(seen, want), "the screen showed %v, want %v", seen, want)
			c.checkView(t)
		})
	}
}

// Someone can die before your first turn. They're there until then, and you see them fall.
func TestOpeningKeepsWhoeverDies(t *testing.T) {
	for name, skip := range map[string]bool{"watched": false, "skipped": true} {
		t.Run(name, func(t *testing.T) {
			spiky := slices.Repeat([]string{"debug_same_die:debug_spiky"}, 6) // enough for a debug_rat, and not for a giant one
			c := newBoard(t, headless.Bringing{Adventurer: "debug_roller", Health: 40, YourDice: spiky}, oneFight("rats[debug_giant_rat+debug_rat]"))
			c.do(sim.Command{Kind: sim.SelectSlot, Place: 1})
			c.finish(t)
			check.FatalIf(t, !c.do(sim.Command{Kind: sim.CommitLine}), "no fight: %s", c.trouble)
			health, fell := c.watchDeath(t, 2, skip)
			check.ErrorIf(t, !slices.Equal(health, []int{6, 5, 4, 3, 2, 1, 0}) || !fell, "its health was %v, and it fell: %v", health, fell)
			c.checkStage(t)
			c.checkView(t)
		})
	}
}

// watchDeath plays a fight's first turn, and lists each health someone's shown with. It can skip the rest once they fall.
func (c controls) watchDeath(t *testing.T, who sim.Subject, skip bool) (health []int, fell bool) {
	t.Helper()
	health = c.watchOpening(func(v player.View) int {
		foe := enemyIn(v, who)
		if foe == nil {
			return 0
		}
		check.FatalIf(t, c.people[who] == nil, "it's in the fight, but nobody's standing there")
		if fell = fell || c.people[who].died > 0; fell && skip {
			c.hurry()
		}
		return foe.Health
	})
	return health, fell
}

// watchOpening plays a fight's first turn, and lists each value the screen showed.
func (c controls) watchOpening(shown func(player.View) int) []int {
	c.dt = 1000.0 / 60
	var seen []int
	for range 600 {
		if c.fighting() {
			seen = append(seen, shown(c.view))
		}
		if c.next == nil && c.fade == nil {
			break
		}
		c.stepOpening()
	}
	return slices.Compact(seen)
}

// Lethal opening effects can leave no combat scene to receive the turn.
func TestOpeningOnlyForLiveFights(t *testing.T) {
	events := []sim.Event{{Kind: sim.KeeperMet}, {Kind: sim.FightStarted}, {Kind: sim.TurnStarted}}
	for _, v := range []player.View{{Ending: "lost"}, {Between: true}} {
		a := &app{next: &v}
		check.ErrorIf(t, len(a.beforeFight(events)) != len(events) || a.opening != nil, "deferred events with no fight to reveal")
	}
	a := &app{next: &player.View{}}
	before := a.beforeFight(events)
	check.FatalIf(t, len(before) != 1 || before[0].Kind != sim.KeeperMet || len(a.opening) != 2, "lost the approach to the Keeper")
}

// Assert the requests, independent of how quickly background readers finish.
func TestOpeningArt(t *testing.T) {
	c := stackTable(t)
	for _, icon := range []string{"end_turn", "step", "draw", "drop", "swap", "hurt", "scroll"} {
		check.ErrorIf(t, !c.kit.wanted["symbols/"+icon], "missing fight control %q on the stacks", icon)
	}
	enemy := player.Enemy{ID: "rat", Signs: []sim.Signs{{{Means: "bleeding", Coin: true}, {Means: "damage"}}}}
	c.soon(player.View{Enemies: []player.Enemy{enemy}})
	check.ErrorIf(t, !c.kit.wanted["coins/bleeding"] || !c.kit.wanted["symbols/damage"], "missing plan art on direct entry")
}
