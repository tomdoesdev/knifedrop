package main

import (
	"math"
	"testing"

	"knifedrop/engine"
)

// Reuse one window across scale changes to catch a cached monitor density.
// The same point on a card must remain clickable at every resolution.
func TestStageResolution(t *testing.T) {
	var a app
	for _, tc := range []struct {
		w, h         int
		density      float64
		wantW, wantH int
	}{
		{1280, 720, 1, 1280, 720},
		{1280, 720, 2, 2560, 1440},
		{1440, 900, 2, 2880, 1620},
		{1600, 720, 2, 2560, 1440},
		{1280, 720, 1.25, 1600, 900},
		{1280, 719, 2, 2556, 1438},
		{1280, 720, 1, 1280, 720},
	} {
		w, h := a.resolution(tc.w, tc.h, tc.density)
		if w != tc.wantW || h != tc.wantH {
			t.Fatalf("%+v rendered at %dx%d", tc, w, h)
		}
		x, y := a.stagePoint(w/4, 3*h/4)
		if math.Abs(x-wide/4) > 1 || math.Abs(y-3*high/4) > 1 {
			t.Fatalf("%+v mapped to (%g,%g)", tc, x, y)
		}
	}
}

// The table and its rooms should occupy the same Retina surface as the
// fight. A transition must never reinsert bars above or below the stacks.
func TestExplorationHeight(t *testing.T) {
	var a app
	for _, scene := range []engine.Decision{engine.Table, engine.Visit, engine.Reward, engine.Carve, engine.Camp, engine.Fight, engine.Pick} {
		a.view.Decision = scene
		w, h := a.resolution(1280, 800, 2)
		if w != 2560 || h != 1600 {
			t.Fatalf("%v rendered at %d by %d", scene, w, h)
		}
	}
}

// A pointer near the outside edge exposes a stale hit box that a click
// at the centre would miss. Repeat after resizing and returning to 16:9.
func TestStackControlsFollowResize(t *testing.T) {
	var a app
	a.view.Decision = engine.Table
	for _, size := range [][3]int{{1280, 720, 1}, {1280, 800, 2}, {1024, 768, 2}, {1600, 720, 1}, {1280, 720, 2}} {
		w, h := a.resolution(size[0], size[1], float64(size[2]))
		a.fitScreen(w, h)
		p := pen{}.sized(float64(w) / wide)
		table := a.stacksPen(p)
		a.zones = nil
		a.panelArea(table, "enter", 1, stackX(2)-250, 146, 500, 666)
		a.panelArea(table, "pass", 1, stackX(2)+90, 167, 134, 64)
		x, y := slotPosition(5)
		a.panelArea(p.to(x, beltTop+a.extra+y), "item", 6, 0, 0, slotSize, slotSize)
		checkPointer(t, &a, table, stackX(2)+245, 805, "enter")
		checkPointer(t, &a, table, stackX(2)+220, 170, "pass")
		checkPointer(t, &a, p, x+slotSize-5, high+a.extra-18, "item")
		checkPointer(t, &a, p, x+slotSize-5, high+a.extra-5, "")
	}
}

// Hover belongs to the action a click would take, even where the
// Pass button or an open panel covers the room.
func TestRoomHoverFollowsAction(t *testing.T) {
	var a app
	a.area("enter", 1, 0, 0, 500, 666)
	a.in = input{x: 405, y: 50}
	if !a.roomHovered(1) || a.roomHovered(2) {
		t.Fatal("only the room under the pointer should light up")
	}
	a.panel = "gear"
	if a.roomHovered(1) {
		t.Fatal("a room lit up through the equipment panel")
	}
	a.panel = ""
	a.area("pass", 1, 340, 21, 134, 64)
	if a.roomHovered(1) {
		t.Fatal("Pass also lit up the room action")
	}
}

func checkPointer(t *testing.T, a *app, p pen, x, y float64, want string) {
	t.Helper()
	u, v := p.m.Apply(x, y)
	a.in.x, a.in.y = a.stagePoint(int(u), int(v))
	if got := a.under().kind; got != want {
		t.Fatalf("height %.0f, pointer (%.0f,%.0f): got %q, want %q", high+a.extra, u, v, got, want)
	}
}
