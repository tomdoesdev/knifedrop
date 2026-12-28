package main

import (
	"math"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
)

// chosen is in the cell, with someone chosen. n counts from the left.
func chosen(t *testing.T, n int) controls {
	t.Helper()
	c := inTheCell(t)
	c.click(t, c.chamber().prisoners[n].zone())
	c.stay(t, nowhere, 60)
	return c
}

// watch lets the scene play, and calls look after every frame of it. It says how many there were.
func (c controls) watch(t *testing.T, look func()) int {
	t.Helper()
	for n := range 60 * 20 {
		if c.where() != "who" {
			return n
		}
		c.frame(t, nowhere)
		look()
	}
	t.Fatal("it never ends")
	return 0
}

func TestTheStrangerLetsYouOut(t *testing.T) {
	t.Run("from the left", func(t *testing.T) { letsYouOut(t, chosen(t, 0), 0, 1) })
	t.Run("from the right", func(t *testing.T) {
		last := len(inTheCell(t).chamber().prisoners) - 1
		t.Chdir("cmd/game") // where a test starts
		letsYouOut(t, chosen(t, last), last, -1)
	})
}

func letsYouOut(t *testing.T, c controls, n int, way float64) {
	t.Helper()
	who := c.chamber().prisoners[n]
	c.click(t, "go")
	check.FatalIf(t, !c.escaping() || c.chamber().escape.stranger.puppet.ID != "stranger", "the stranger should be on their way")
	last := who.x
	c.watch(t, func() {
		if c.escaping() {
			last = c.oneStep(t, who, last, way)
		}
	})
	check.ErrorIf(t, (last-gateX)*way < outOfSight-20, "you only got as far as %v", last)
	if c.where() != "doors" || c.escaping() || c.choice.Adventurer != who.id {
		t.Errorf("you should be choosing a dungeon as %q, and not on %q as %q", who.id, c.where(), c.choice.Adventurer)
	}
}

// oneStep makes sure that you only ever run towards the gate, once it's open, and never jump.
func (c controls) oneStep(t *testing.T, who *prisoner, last, way float64) float64 {
	t.Helper()
	x, _, _, _ := c.chamber().runner(who)
	check.FatalIf(t, x != who.x && c.chamber().escape.opened == 0, "you ran into the gate")
	if far := (x - last) * way; far < 0 || far > 25 {
		t.Fatalf("you went from %v to %v in one frame", last, x)
	}
	return x
}

// Whoever you didn't choose stays asleep in the dark, even if the mouse is over them.
func TestNobodyElseWakes(t *testing.T) {
	c := chosen(t, 0)
	on := c.at(t, c.chamber().prisoners[1].zone())
	c.key(t, ebiten.KeyEnter)
	c.stay(t, on, 90)
	check.ErrorIf(t, !c.escaping() || c.chamber().prisoners[1].awake || c.chamber().prisoners[1].lit, "they should have slept through it")
}

func TestSkippingTheEscape(t *testing.T) {
	for name, in := range map[string]input{
		"click": {pressed: true}, "space": {keys: []ebiten.Key{ebiten.KeySpace}},
		"enter": {keys: []ebiten.Key{ebiten.KeyEnter}}, "escape": {keys: []ebiten.Key{ebiten.KeyEscape}},
	} {
		t.Run(name, func(t *testing.T) {
			c := chosen(t, 0)
			c.click(t, "go")
			c.stay(t, nowhere, 20)
			c.frame(t, in)
			if n := c.watch(t, func() {}); n > 15 {
				t.Errorf("it took %d more frames", n)
			}
		})
	}
}

func TestLessMovementSkipsTheEscape(t *testing.T) {
	c := chosen(t, 0)
	c.prefs.Still = true
	c.click(t, "go")
	check.ErrorIf(t, c.escaping(), "it should go straight to choosing a dungeon")
	c.watch(t, func() {})
}

func TestTheEscapeHasSounds(t *testing.T) {
	c := chosen(t, 0)
	lib := newLibrary(t)
	c.cues = nil
	c.chamber().breakOut()
	c.chamber().playOut()
	for _, want := range []string{"steps", "unlock", "gate", "chain", "run"} {
		check.ErrorIf(t, !slices.ContainsFunc(c.cues, func(got cue) bool { return got[0] == want }), "you never heard %q", want)
	}
	c.checkCues(t, lib)
}

// Your chain stays behind, on the floor.
func TestYourChainFallsOff(t *testing.T) {
	c := chosen(t, 0)
	who := c.chamber().prisoners[0]
	check.ErrorIf(t, c.chamber().chainEnd(who) != who.ankle(), "it should be round your ankle")
	c.click(t, "go")
	var end look.Point
	c.watch(t, func() {
		if c.escaping() {
			end = c.chamber().chainEnd(who)
		}
	})
	check.ErrorIf(t, math.Abs(end[0]-who.x) > 120 || math.Abs(end[1]-cellFloor) > 10, "it's at %v", end)
}
