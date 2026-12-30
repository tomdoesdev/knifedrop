package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/session"
	"knifedrop/sim"
)

// Use real input and hit regions. Added definitions are in memory only.
func fightControls(t *testing.T, setup string) controls {
	a := scriptedFight(t, setup)
	return scriptedControls(t, a)
}

func scriptedControls(t *testing.T, a *app) controls {
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	c := controls{a, ebiten.NewImage(wide, high)}
	t.Cleanup(c.screen.Deallocate)
	c.settle(t)
	return c
}

func authoredControls(t *testing.T, mod, setup string) controls {
	a := newTestApp(t)
	cat, err := sim.Compile(os.DirFS("assets/content"), os.DirFS("scenarios/content"), fstest.MapFS{"probe.lua": {Data: []byte(mod)}})
	check.NoError(t, err)
	a.catalog = cat
	s, err := session.Replay(cat, a.dir, "fixture", strings.NewReader(`{"setup":{"seed":1,`+setup+`}}`))
	check.NoError(t, err)
	a.enter(s)
	t.Cleanup(func() {
		if err := a.close(); err != nil {
			t.Error(err)
		}
	})
	return scriptedControls(t, a)
}

const findHand = `"hand":["debug_well_rested","debug_block"],"draw":["debug_star_hit","debug_hit","debug_block"],"enemies":[{"id":"debug_rat","at":"r1"}]`

func TestFindMasksCombatKeys(t *testing.T) {
	c := fightControls(t, findHand)
	c.click(t, cardZone(0))
	c.click(t, "way0")
	check.FatalIf(t, c.ptr.named("find0") == nil || c.ptr.named("end") != nil, "picker not shown")
	before := c.session.Run.Fight.Round
	c.key(t, ebiten.KeyE)
	if round := c.session.Run.Fight.Round; before != round {
		t.Fatalf("E advanced combat behind the Find overlay from round %d to %d", before, round)
	}
}

func TestCancelFindBeforeMouseRelease(t *testing.T) {
	c := fightControls(t, findHand)
	c.click(t, cardZone(0))
	c.click(t, "way0")
	pos := c.at(t, "find0")
	pos.pressed = true
	c.frame(t, pos)
	// Several updates can run before Ebitengine next draws.
	pos.pressed = false
	pos.released = true
	c.script.queue = append(c.script.queue, input{keys: []ebiten.Key{ebiten.KeyEscape}}, pos)
	if err := c.Update(); err != nil {
		t.Fatal(err)
	}
	if err := c.Update(); err != nil {
		t.Fatal(err)
	}
}

func TestFindEveryResultFits(t *testing.T) {
	c := fightControls(t, `"hand":["debug_well_rested"],"draw":["debug_hit","debug_far_hit","debug_loud_hit","debug_dear_hit","debug_three_hits","debug_sweep","debug_small_sweep","debug_delay_hit","debug_stun_hit","debug_small_stun_hit","debug_weaken_hit","debug_push_hit","debug_near_push_hit","debug_push_block","debug_pull_hit","debug_chain_hit","debug_finisher","debug_delay","debug_blind","debug_weaken","debug_swap","debug_block","debug_big_block","debug_huge_block","debug_star_hit"],"enemies":[{"id":"debug_rat","at":"r1"}]`)
	c.click(t, cardZone(0))
	c.click(t, "way0")
	check.FatalIf(t, len(c.view.Search) != 25, "expected a second page")
	for i := range findPageSize {
		z := c.ptr.named(fmt.Sprintf("find%d", i))
		check.FatalIf(t, z == nil, "missing result %d", i)
		check.ErrorIf(t, z.y+z.h > high || z.x < 0 || z.x+z.w > wide, "slot %d entirely offscreen: top=%g, screen=%g", i, z.y, float64(high))
	}
	c.click(t, "nextFind")
	c.click(t, "find24")
	c.button(t, "find24", false)
	c.click(t, "previousFind")
	c.click(t, "find0")
	c.settle(t)
	check.FatalIf(t, c.combat().way != nil || len(c.view.Hand) != 2, "could not select last result")
}

func TestMouseLeavingEnemyClearsAim(t *testing.T) {
	c := authoredControls(t, `placeholder{id="debug_hp",name="Target",value="target_health",fallback="aim"} card{id="debug_shot",name="Test shot",cost=1,on_use={damage(2)},description="Deal {damage}. Health {debug_hp}."}`, `"hand":["debug_shot"],"enemies":[{"id":"debug_rat","at":"r1"},{"id":"debug_ogre","at":"r2"}]`)
	c.click(t, cardZone(0))
	c.frame(t, c.at(t, rankID(1)))
	c.frame(t, input{x: 500, y: 820})
	f := c.combat()
	if target := f.handTarget(0); target != nil && f.selectedTarget() == nil {
		t.Fatalf("unselected target on the card: %q (expected %q)", target.Words.String(), f.view.Hand[0].Words.String())
	}
}

func TestEndTurnUsesActualLossWhileAiming(t *testing.T) {
	c := fightControls(t, `"hand":["punch"],"health":2,"enemies":[{"id":"rat","at":"r1"}]`)
	c.key(t, ebiten.Key1)
	c.frame(t, c.at(t, "end"))
	c.now += 500
	c.frame(t, c.at(t, "end"))
	z := c.ptr.pointedAt()
	check.FatalIf(t, z == nil || z.id != "end" || c.ptr.quiet || c.ptr.dragging || c.next != nil || c.fade != nil || c.now-c.ptr.since < 440, "couldn't hover End turn")
	loss := z.tip().rows[0].text
	c.click(t, "end")
	c.settle(t)
	check.ErrorIf(t, !strings.Contains(loss, "2 health") || !c.view.Over, "end turn misled")
}

func TestDragBorrowedDefense(t *testing.T) {
	c := authoredControls(t, `effect { id = "debug_borrow", name = "Borrow", text = "Play a negative card to gain block", play_as = { brace = "junk" } } aura { id = "debug_borrow", name = "Borrow", effects = { debug_borrow = true } }`, `"always":["debug_borrow"],"hand":["fumble","punch"],"enemies":[{"id":"rat","at":"r1"}]`)
	f := c.session.Run.Fight
	use := sim.Command{Kind: sim.PlayCard, Num: c.view.Hand[0].Num}
	if err := f.Check(use); err != nil {
		t.Fatal(err)
	}
	pos := c.at(t, cardZone(0))
	pos.pressed = true
	c.frame(t, pos)
	drop := c.at(t, "you")
	c.frame(t, drop)
	drop.released = true
	c.frame(t, drop)
	after := f.Block
	if after != 4 {
		if _, err := f.Apply(use); err != nil {
			t.Fatal(err)
		}
		t.Errorf("drag ignored; sim received same command and produced block=%d", f.Block)
	}
}

func TestOneStackStatusWithoutArtIsVisible(t *testing.T) {
	c := authoredControls(t, `aura { id = "not_drawn", name = "Stings", lasts = 2, effects = { barbs = 1 } }
 card { id = "debug_stings", name = "Sting", cost = 1, on_use = { gain("not_drawn") } }`, `"hand":["debug_stings","punch"],"enemies":[{"id":"rat","at":"r1"}]`)
	c.click(t, cardZone(0))
	c.settle(t)
	check.FatalIf(t, len(c.view.Auras) == 0, "aura not applied")
	check.ErrorIf(t, len(c.affecting(c.view.Auras)) == 0 || len(c.aboutYou().rows) == 0, "visible aura omitted")
}

func TestClearAndBorrowAreSeparateChoices(t *testing.T) {
	const mod = `effect{id="debug_borrow",name="Borrow",text="Play junk as Brace",play_as={brace="junk"}}
        aura{id="debug_borrow",name="Borrow",effects={debug_borrow=true}}`
	for _, way := range []string{"Enter", "Play", "Clear"} {
		t.Run(way, func(t *testing.T) { checkBorrowedChoice(t, mod, way) })
	}
}

func checkBorrowedChoice(t *testing.T, mod, way string) {
	t.Helper()
	c := authoredControls(t, mod, `"always":["debug_borrow"],"hand":["fumble","punch"],"enemies":[{"id":"rat","at":"r1"}]`)
	c.click(t, cardZone(0))
	switch way {
	case "Enter":
		c.key(t, ebiten.KeyEnter)
	case "Play":
		c.click(t, "play")
	case "Clear":
		c.click(t, cardZone(1))
		c.click(t, "clear")
	}
	f := c.session.Run.Fight
	if way == "Clear" {
		check.FatalIf(t, f.Block != 0 || len(f.Hand) != 0, "did not pay discard: %v", f.Hand)
	} else {
		check.FatalIf(t, f.Block != 4, "%s did not play Brace", way)
	}
}

// You can redraw once a fight, whenever you like. While you're choosing, nothing else in the fight works.
func TestRedraw(t *testing.T) {
	const hand = `"hand":["debug_hit","debug_dear_hit","debug_hit"],"draw":["debug_block","debug_block"],"enemies":[{"id":"debug_ogre","at":"r1"}]`
	held := func(c controls) (ids []sim.CardID) {
		for _, card := range c.view.Hand {
			ids = append(ids, card.ID)
		}
		return ids
	}
	t.Run("swapping", func(t *testing.T) {
		c := fightControls(t, hand)
		c.button(t, "end", true) // it doesn't ask until you do
		c.click(t, "redraw")
		c.button(t, "end", false)
		c.key(t, ebiten.KeyE)
		c.key(t, ebiten.KeyA)
		check.FatalIf(t, c.next != nil || c.view.Round != 1, "a shortcut did something while you were choosing")
		c.click(t, cardZone(0))
		c.key(t, ebiten.Key2)
		c.key(t, ebiten.Key3)
		c.click(t, cardZone(2)) // and changing your mind
		c.click(t, "swap")
		c.settle(t)
		check.FatalIf(t, !slices.Equal(held(c), []sim.CardID{"debug_hit", "debug_block", "debug_block"}), "you have %v", held(c))
		c.button(t, "end", true)
		c.button(t, "redraw", false)
		c.key(t, ebiten.KeyQ)
		check.ErrorIf(t, c.combat().redrawing(), "you can only do it once")
	})
	for name, stop := range map[string]ebiten.Key{"not now": ebiten.KeyEnter, "escape": ebiten.KeyEscape, "the same key": ebiten.KeyQ} {
		t.Run(name, func(t *testing.T) {
			c := fightControls(t, hand)
			c.key(t, ebiten.KeyQ)
			check.FatalIf(t, !c.combat().redrawing(), "Q didn't start it")
			c.key(t, stop)
			c.settle(t)
			check.ErrorIf(t, c.combat().redrawing() || !c.view.CanRedraw, "you should still have it for later")
			c.button(t, "end", true)
			c.key(t, ebiten.Key1)
			check.ErrorIf(t, c.combat().held() == nil, "you should be able to pick up a card")
		})
	}
	t.Run("later in the fight", func(t *testing.T) {
		c := fightControls(t, hand)
		c.key(t, ebiten.KeyE)
		c.settle(t)
		check.FatalIf(t, c.view.Round != 2, "it's round %d", c.view.Round)
		c.click(t, "redraw")
		c.click(t, cardZone(0))
		c.click(t, "swap")
		c.settle(t)
		c.button(t, "redraw", false)
	})
}
