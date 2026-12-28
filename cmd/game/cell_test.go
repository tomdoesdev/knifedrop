package main

import (
	"math"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
	"knifedrop/session"
	"knifedrop/sim"
)

func inTheCell(t *testing.T) controls {
	t.Helper()
	a := newTestApp(t)
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	a.wakeAt("who")
	c := controls{a, ebiten.NewImage(wide, high)}
	c.frame(t, nowhere)
	return c
}

var nowhere = input{x: gateX, y: 20}

// stay leaves the mouse where it is for a while.
func (c controls) stay(t *testing.T, in input, frames int) {
	t.Helper()
	for range frames {
		c.frame(t, in)
	}
}

func TestPointingWakesSomeone(t *testing.T) {
	c := inTheCell(t)
	who := c.prisoners[0]
	c.nobodyIsChosen(t)
	who.is(t, false)
	c.stay(t, c.at(t, who.zone()), 60)
	c.nobodyIsChosen(t) // pointing isn't choosing
	who.is(t, true)
	if c.shown() != who.id {
		t.Errorf("it's about %q, and not who you're pointing at", c.shown())
	}
	c.stay(t, nowhere, 60)
	who.is(t, false)
	if c.shown() != "" {
		t.Errorf("it's still about %q", c.shown())
	}
}

func (c controls) nobodyIsChosen(t *testing.T) {
	t.Helper()
	if c.choice.Adventurer != "" || c.ptr.named("go") != nil {
		t.Errorf("nobody should be chosen yet, and it's %q", c.choice.Adventurer)
	}
}

// is checks that someone's standing in the light, or sitting in the dark. They're still breathing,
// so they're only near the pose.
func (w *prisoner) is(t *testing.T, awake bool) {
	t.Helper()
	pose, light := pick(awake, "idle", "sit"), pick(awake, 1.0, 0)
	if w.awake != awake || math.Abs(w.light-light) > .1 {
		t.Errorf("awake is %v, and the light is %v", w.awake, w.light)
	}
	if far := apart(w.pose, w.puppet.Pose(pose)); far > 10 {
		t.Errorf("they should be in the pose %q, and they're %v away", pose, far)
	}
}

func TestChoosingKeepsSomeoneAwake(t *testing.T) {
	c := inTheCell(t)
	who, other := c.prisoners[0], c.prisoners[1]
	c.click(t, who.zone())
	c.stay(t, c.at(t, other.zone()), 60)
	if !who.awake || !other.awake || c.shown() != other.id {
		t.Errorf("both should be awake, and it should be about the one you're pointing at, not %q", c.shown())
	}
	c.stay(t, nowhere, 60)
	if !who.awake || other.awake || c.shown() != who.id {
		t.Errorf("only the one you chose should be awake, and it's about %q", c.shown())
	}
	c.button(t, "go", true)
}

// Nobody jumps from one pose to another if you change your mind while they're getting up.
func TestChangingYourMindHalfway(t *testing.T) {
	c := inTheCell(t)
	who := c.prisoners[0]
	on := c.at(t, who.zone())
	for _, frames := range []int{12, 7, 20, 3, 40} {
		c.smoothly(t, who, on, frames)
		c.smoothly(t, who, nowhere, frames)
	}
}

func (c controls) smoothly(t *testing.T, who *prisoner, in input, frames int) {
	t.Helper()
	for range frames {
		before := who.pose
		c.frame(t, in)
		if far := apart(before, who.pose); far > 15 {
			t.Fatalf("something moved by %v in one frame", far)
		}
	}
}

// apart is the most that anything's moved between two poses, in degrees or steps.
func apart(a, b look.Turns) float64 {
	most := math.Hypot(a.Hips[0]-b.Hips[0], a.Hips[1]-b.Hips[1])
	for bone := range look.Between(a, b, 0).By {
		most = max(most, math.Abs(a.By[bone]-b.By[bone]))
	}
	return most
}

func TestLessMovementInTheCell(t *testing.T) {
	c := inTheCell(t)
	c.prefs.Still = true
	who := c.prisoners[0]
	c.stay(t, c.at(t, who.zone()), 2)
	if who.light != 1 || apart(who.pose, who.puppet.Pose("idle")) > 0 {
		t.Error("they should be standing in the light straight away")
	}
	c.stay(t, nowhere, 2)
	if who.light != 0 || apart(who.pose, who.puppet.Pose("sit")) > 0 {
		t.Error("they should be sitting in the dark straight away")
	}
}

func TestChoosingWithTheArrows(t *testing.T) {
	c := inTheCell(t)
	last := len(c.prisoners) - 1
	for i, step := range []struct {
		key  ebiten.Key
		want int
	}{
		{ebiten.KeyArrowLeft, last}, {ebiten.KeyArrowRight, 0}, {ebiten.KeyArrowRight, 1}, {ebiten.KeyArrowLeft, 0}, {ebiten.KeyArrowLeft, last},
	} {
		c.key(t, step.key)
		if want := c.prisoners[step.want].id; c.choice.Adventurer != want {
			t.Errorf("press %d chose %q, and not %q", i+1, c.choice.Adventurer, want)
		}
	}
}

func TestEveryoneHasRoomToSit(t *testing.T) {
	const gate = 165 // how far the gate goes each way
	for n := 1; n <= 6; n++ {
		last := 0.0
		for i := range n {
			x := cellAt(i, n)
			if x-last < 150 || math.Abs(x-gateX) < gate+90 || x > wide-150 {
				t.Errorf("%d of %d is at %v, just after %v", i+1, n, x, last)
			}
			last = x
		}
	}
}

// You hear them once, when they get up or sit down, and not all the time that you're pointing.
func TestHearingSomeoneWake(t *testing.T) {
	a := newTestApp(t)
	lib := newLibrary(t)
	a.wakeAt("who")
	who := a.prisoners[0].id
	for _, step := range []struct {
		choice sim.AdventurerID
		want   []cue
	}{
		{"", nil}, {who, []cue{{"chain"}, {"lantern"}}}, {who, nil}, {"", []cue{{"chain"}}}, {"", nil},
	} {
		a.cues, a.choice.Adventurer = nil, step.choice
		a.moveCell()
		if !slices.EqualFunc(a.cues, step.want, slices.Equal[cue]) {
			t.Errorf("choosing %q, you heard %q, and not %q", step.choice, a.cues, step.want)
		}
		a.checkCues(t, lib)
	}
}

// This is about the words that ship with the game, so it uses the real ones.
func TestWhatEveryoneDoesFits(t *testing.T) {
	a := newTestApp(t)
	if err := session.LoadContent(); err != nil {
		t.Fatal(err)
	}
	for _, one := range sim.Adventurers() {
		for i, each := range abilities(one) {
			a.kit.hasRoom(t, each, aboutRoom[i])
		}
	}
}

func (k *kit) hasRoom(t *testing.T, each ability, room float64) {
	t.Helper()
	if k.fits(aboutSize, room, aboutTall, each.text) < aboutSize || k.width(label, 24, each.title) > room {
		t.Errorf("there isn't room for %q: %s", each.title, each.text)
	}
}
