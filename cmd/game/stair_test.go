package main

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

// A miniature fork tests the actual hit zones without relying on the
// generated deck or on any specific choice of default dimensions.
func forkControls(t *testing.T) controls {
	t.Helper()
	c := newBoard(t, headless.Bringing{}, headless.DelveSetup{
		ID: "debug_dungeon", Shape: &sim.Board{Wide: 2, Floors: 2},
		Row:  []string{"ghouls", "rats", "skeletons", "unknown_memory"},
		Hand: []string{"quiet_corner", "rats"}, Links: [][]int{{1}, {2}},
	})
	c.frame(t, input{})
	return c
}

func TestStairInput(t *testing.T) {
	c := forkControls(t)
	c.prefs.Still = true
	c.button(t, "go", false)
	c.key(t, ebiten.KeyArrowRight)
	c.key(t, ebiten.KeyEnter)
	c.settle(t)
	c.button(t, "slot4", false)
	c.click(t, rowZone(c.view.Row.Hand[1].Num))
	c.click(t, "slot4")
	c.settle(t)
	check.FatalIf(t, c.view.Row.Stair.Extras[1].ID != "rats" || len(c.view.Row.Hand) != 1, "missing forced attacker")
	c.key(t, ebiten.KeyZ)
	c.settle(t)
	c.click(t, rowZone(c.view.Row.Hand[0].Num))
	c.click(t, "slot3")
	c.settle(t)
	check.FatalIf(t, c.view.Row.Hand[0].ID != "skeletons" || c.view.Row.Places[2].Card.ID != "quiet_corner", "replacement lost its copy")
	c.click(t, "undo")
	c.settle(t)
	c.click(t, "slot3")
	c.settle(t)
	check.FatalIf(t, !c.session.Run.Between(), "final pick started combat")
	c.click(t, "go")
	c.settle(t)
	check.FatalIf(t, c.where() != "fight" || len(c.view.Enemies) != 4, "expected mixed fight")
}

func TestStairMotion(t *testing.T) {
	c := forkControls(t)
	c.prefs.Still = false
	c.click(t, "slot2")
	c.settle(t)
	check.FatalIf(t, c.scene.(*stairScene).stair.slide == nil, "no slide")
	c.button(t, "slot4", false)
	c.now += 300
	c.frame(t, input{})
	c.button(t, "slot4", true)
	c.click(t, "undo")
	c.settle(t)
	check.FatalIf(t, c.scene.(*stairScene).stair.slide == nil || !c.scene.(*stairScene).stair.slide.reverse, "no reverse slide")
}

func TestStairLayout(t *testing.T) {
	for _, shape := range []sim.Board{{Wide: 5, Floors: 5}, {Wide: 7, Floors: 7}, {Wide: 5, Floors: 7}, {Wide: 6, Floors: 4}} {
		g := layoutStair(shape.Wide, shape.Floors, 0)
		first, last := g.slot(1), g.slot(shape.Places())
		check.FatalIf(t, first.x < 264 || last.x+last.w > 1466 || first.y+first.h > 946 || last.y < 155, "overlap in %v", shape)
		for n := 1; n <= shape.Places(); n++ {
			checkStairBounds(t, g, n)
		}
	}
}

func checkStairBounds(t *testing.T, g stairLayout, n int) {
	t.Helper()
	z := g.slot(n)
	check.FatalIf(t, !z.has(z.x, z.y) || !z.has(z.x+z.w-1, z.y+z.h-1) || z.has(z.x+z.w, z.y), "slot %d edges disagree", n)
}

// You can tell where you can go by which rooms are lit.
func TestStairLight(t *testing.T) {
	c := forkControls(t) // room 1 leads to 3, and 2 leads to 4
	c.prefs.Still = true
	c.checkLight(t, "before you point", litOpen, litOpen, litLater, litLater)
	c.key(t, ebiten.KeyArrowRight)
	c.checkLight(t, "pointing at the first", litOpen, litOther, litOpen, litBeyond)
	c.key(t, ebiten.KeyArrowRight)
	c.checkLight(t, "pointing at the second", litOther, litOpen, litBeyond, litOpen)
	c.key(t, ebiten.KeyEnter)
	c.settle(t)
	c.checkLight(t, "once you've picked it", litLater, litLater, litLocked, litOpen)
}

func (c controls) checkLight(t *testing.T, when string, want ...float64) {
	t.Helper()
	for range 2 { // what you're pointing at is only known by the next one
		c.frame(t, input{x: c.ptr.x, y: c.ptr.y})
	}
	for i, light := range want {
		if got := c.scene.(*stairScene).stair.lightAt(i + 1); got != light {
			t.Errorf("%s: room %d has %.2f light, want %.2f", when, i+1, got, light)
		}
	}
}

// What a room says about itself doesn't cover the rooms it leads to, even from the bottom row.
func TestStairTipsLeaveTheNextRow(t *testing.T) {
	c := forkControls(t)
	g := layoutStair(5, 5, 0)
	l := c.kit.layTip(says("A room", strings.Repeat("what happens here ", 6), strings.Repeat("what it costs ", 4), "one more thing"), zone{})
	for _, n := range []int{1, 3, 5, 8, 11} {
		z := g.slot(n)
		z.seen = z.y - g.dy
		if _, y := l.beside(z); y < z.y && y+l.tall > z.seen {
			t.Errorf("room %d: the tip goes from %.0f to %.0f, over the row from %.0f to %.0f", n, y, y+l.tall, z.seen, z.y)
		}
	}
}
