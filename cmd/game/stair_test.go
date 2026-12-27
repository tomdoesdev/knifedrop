package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/sim"
)

// A miniature fork tests the actual hit zones without relying on the
// generated deck or on any specific choice of default dimensions.
func forkControls(t *testing.T) controls {
	t.Helper()
	c := newBoard(t, headless.Bringing{Talents: []sim.TalentID{"debug_striker"}}, headless.DelveSetup{
		ID: "crown", Shape: &sim.Board{Wide: 2, Floors: 2},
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
	if c.view.Row.Stair.Extras[1].ID != "rats" || len(c.view.Row.Hand) != 1 {
		t.Fatal("missing forced attacker")
	}
	c.key(t, ebiten.KeyZ)
	c.settle(t)
	c.click(t, rowZone(c.view.Row.Hand[0].Num))
	c.click(t, "slot3")
	c.settle(t)
	if c.view.Row.Hand[0].ID != "skeletons" || c.view.Row.Places[2].Card.ID != "quiet_corner" {
		t.Fatal("replacement lost its copy")
	}
	c.click(t, "undo")
	c.settle(t)
	c.click(t, "slot3")
	c.settle(t)
	if !c.session.Run.Between() {
		t.Fatal("final pick started combat")
	}
	c.click(t, "go")
	c.settle(t)
	if c.where() != "fight" || len(c.view.Enemies) != 4 {
		t.Fatal("expected mixed fight")
	}
}

func TestStairMotion(t *testing.T) {
	c := forkControls(t)
	c.prefs.Still = false
	c.click(t, "slot2")
	c.settle(t)
	if c.stair.slide == nil {
		t.Fatal("no slide")
	}
	c.button(t, "slot4", false)
	c.now += 300
	c.frame(t, input{})
	c.button(t, "slot4", true)
	c.click(t, "undo")
	c.settle(t)
	if c.stair.slide == nil || !c.stair.slide.reverse {
		t.Fatal("no reverse slide")
	}
}

func TestStairLayout(t *testing.T) {
	for _, shape := range []sim.Board{{Wide: 5, Floors: 5}, {Wide: 7, Floors: 7}, {Wide: 5, Floors: 7}, {Wide: 6, Floors: 4}} {
		g := layoutStair(shape.Wide, shape.Floors)
		first, last := g.slot(1), g.slot(shape.Places())
		if first.x < 264 || last.x+last.w > 1466 || first.y+first.h > 946 || last.y < 155 {
			t.Fatalf("overlap in %v", shape)
		}
		for n := 1; n <= shape.Places(); n++ {
			checkStairBounds(t, g, n)
		}
	}
}

func checkStairBounds(t *testing.T, g stairLayout, n int) {
	t.Helper()
	z := g.slot(n)
	if !z.has(z.x, z.y) || !z.has(z.x+z.w-1, z.y+z.h-1) || z.has(z.x+z.w, z.y) {
		t.Fatalf("slot %d edges disagree", n)
	}
}
