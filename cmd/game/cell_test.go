package main

import (
	"bytes"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/session"
	"knifedrop/sim"
)

func (c controls) chamber() *cellScene { return c.scene.(*cellScene) }

func inTheCell(t *testing.T) controls {
	t.Helper()
	a := newTestApp(t)
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	a.wakeAt(a.lockUp())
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

func TestPointingLightsSomeone(t *testing.T) {
	c := inTheCell(t)
	who := c.chamber().prisoners[0]
	c.nobodyIsChosen(t)
	who.is(t, "sit", 0)
	c.stay(t, c.at(t, who.zone()), 60)
	c.nobodyIsChosen(t) // pointing isn't choosing
	who.is(t, "sit", 1)
	if c.chamber().shown() != who.id {
		t.Errorf("it's about %q, and not who you're pointing at", c.chamber().shown())
	}
	c.stay(t, nowhere, 60)
	who.is(t, "sit", 0)
	if c.chamber().shown() != "" {
		t.Errorf("it's still about %q", c.chamber().shown())
	}
}

func (c controls) nobodyIsChosen(t *testing.T) {
	t.Helper()
	check.ErrorIf(t, c.choice.Adventurer != "" || c.ptr.named("go") != nil, "nobody should be chosen yet, and it's %q", c.choice.Adventurer)
}

// is checks that someone's standing or sitting, and how bright their lamp is. They're still
// breathing, so they're only near the pose.
func (w *prisoner) is(t *testing.T, pose string, light float64) {
	t.Helper()
	check.ErrorIf(t, math.Abs(w.light-light) > .1, "their lamp is at %v, and should be at %v", w.light, light)
	if far := apart(w.pose, w.puppet.Pose(pose)); far > 20 {
		t.Errorf("they should be in the pose %q, and they're %v away", pose, far)
	}
}

func TestChoosingGetsSomeoneUp(t *testing.T) {
	c := inTheCell(t)
	who, other := c.chamber().prisoners[0], c.chamber().prisoners[1]
	c.click(t, who.zone())
	c.stay(t, c.at(t, other.zone()), 60)
	who.is(t, "idle", 1)
	other.is(t, "sit", 1)
	if c.chamber().shown() != other.id {
		t.Errorf("it should be about the one you're pointing at, not %q", c.chamber().shown())
	}
	c.stay(t, nowhere, 60)
	who.is(t, "idle", 1)
	other.is(t, "sit", 0)
	if c.chamber().shown() != who.id {
		t.Errorf("it should be about the one you chose, not %q", c.chamber().shown())
	}
	c.button(t, "go", true)
	c.click(t, other.zone())
	c.stay(t, nowhere, 60)
	who.is(t, "sit", 0)
	other.is(t, "idle", 1)
}

// Nobody jumps from one pose to another if you change your mind while they're getting up.
func TestChangingYourMindHalfway(t *testing.T) {
	c := inTheCell(t)
	who := c.chamber().prisoners[0]
	for _, frames := range []int{12, 7, 20, 3, 40} {
		c.choice.Adventurer = who.id
		c.smoothly(t, who, nowhere, frames)
		c.choice.Adventurer = c.chamber().prisoners[1].id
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
	who := c.chamber().prisoners[0]
	straightAway := func(pose string, light float64) {
		t.Helper()
		check.ErrorIf(t, who.light != light || apart(who.pose, who.puppet.Pose(pose)) > 0, "they should be in the pose %q straight away, with their lamp at %v", pose, light)
	}
	c.stay(t, c.at(t, who.zone()), 2)
	straightAway("sit", 1)
	c.stay(t, nowhere, 2)
	straightAway("sit", 0)
	c.choice.Adventurer = who.id
	c.stay(t, nowhere, 2)
	straightAway("idle", 1)
}

func TestChoosingWithTheArrows(t *testing.T) {
	c := inTheCell(t)
	last := len(c.chamber().prisoners) - 1
	for i, step := range []struct {
		key  ebiten.Key
		want int
	}{
		{ebiten.KeyArrowLeft, last}, {ebiten.KeyArrowRight, 0}, {ebiten.KeyArrowRight, 1}, {ebiten.KeyArrowLeft, 0}, {ebiten.KeyArrowLeft, last},
	} {
		c.key(t, step.key)
		if want := c.chamber().prisoners[step.want].id; c.choice.Adventurer != want {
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
			check.ErrorIf(t, x-last < 150 || math.Abs(x-gateX) < gate+90 || x > wide-150, "%d of %d is at %v, just after %v", i+1, n, x, last)
			last = x
		}
	}
}

// Choosing someone lights their lantern once. Standing up adds no sound.
func TestHearingSomeoneWake(t *testing.T) {
	a := newTestApp(t)
	lib := newLibrary(t)
	a.wakeAt(a.lockUp())
	who := a.scene.(*cellScene).prisoners[0].id
	for _, step := range []struct {
		choice sim.AdventurerID
		want   []cue
	}{
		{"", nil}, {who, []cue{{"lantern"}}}, {who, nil}, {"", nil},
	} {
		a.cues, a.choice.Adventurer = nil, step.choice
		a.scene.tick()
		check.ErrorIf(t, !slices.EqualFunc(a.cues, step.want, slices.Equal[cue]), "choosing %q, you heard %q, and not %q", step.choice, a.cues, step.want)
		a.checkCues(t, lib)
	}
}

// Hovering lights the lamp once. Choosing the same person should only add the button press.
func TestHearingALamp(t *testing.T) {
	c := inTheCell(t)
	who := c.chamber().prisoners[0]
	c.ptr.hot = who.zone()
	c.scene.tick()
	c.scene.tick()
	c.press1(who.zone())
	c.scene.tick()
	c.ptr.hot = ""
	c.scene.tick()
	want := []cue{{"lantern"}, {"press"}}
	if !slices.EqualFunc(c.cues, want, slices.Equal[cue]) {
		t.Errorf("heard %q when choosing under a lit lamp, want %q", c.cues, want)
	}
}

// Check the decoded samples as well as the count. A stale numbered take
// would otherwise bring back the metallic sound every few hovers.
func TestLanternInGame(t *testing.T) {
	t.Chdir("../..")
	master, err := os.ReadFile("cmd/compose/recordings/lantern.wav")
	check.NoError(t, err)
	want, err := unpack(master)
	check.NoError(t, err)
	takes := newLibrary(t).effects["lantern"]
	check.FatalIf(t, len(takes) != 1, "got %d lantern takes", len(takes))
	check.ErrorIf(t, !bytes.Equal(takes[0], want), "the lantern differs from Warm Flare")
}

// Moving between people lights each new lamp immediately. The keyboard
// also confirms the choice with a separate press, even if the lamp is lit.
func TestChangingLamps(t *testing.T) {
	c := inTheCell(t)
	for i := range 10 {
		c.ptr.hot = c.chamber().prisoners[i%2].zone()
		c.scene.tick()
		c.scene.tick()
	}
	check.FatalIf(t, len(c.cues) != 10, "heard %q while hovering", c.cues)
	for _, got := range c.cues {
		check.ErrorIf(t, !slices.Equal(got, cue{"lantern"}), "unexpected hover cue %q", got)
	}
	c.cues = nil
	c.in.keys = []ebiten.Key{ebiten.KeyArrowRight}
	c.chamber().keys()
	c.scene.tick()
	c.chamber().keys()
	c.scene.tick()
	want := []cue{{"press"}, {"lantern"}, {"press"}}
	check.ErrorIf(t, !slices.EqualFunc(c.cues, want, slices.Equal[cue]), "heard %q with arrows, want %q", c.cues, want)
}

// This is about the words that ship with the game, so it uses the real ones.
func TestWhatEveryoneDoesFits(t *testing.T) {
	a := newTestApp(t)
	catalog, err := session.LoadContent()
	check.NoError(t, err)
	for _, one := range catalog.Adventurers() {
		for i, each := range abilities(one, one.Class.Kind(catalog)) {
			a.kit.hasRoom(t, each, aboutRoom[i])
		}
	}
}

func (k *kit) hasRoom(t *testing.T, each ability, room float64) {
	t.Helper()
	check.ErrorIf(t, k.fits(aboutSize, room, aboutTall, each.text) < aboutSize || k.width(label, 24, each.title) > room, "there isn't room for %q: %s", each.title, each.text)
}
