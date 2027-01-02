package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/look"
)

type motionKind int

const (
	pullForward motionKind = iota
	burnAway
	liftAway
)

// Departures name these for whoever follows what's moving.
var departures = []string{"card pulled forward", "card burned", "card lifted away"}

// The new table has already been saved. Keep just the departing public
// face so skipping, quitting or loading cannot reapply a room or a reward.
type stackMotion struct {
	stack           int
	previous        engine.Room
	kind            motionKind
	start, duration float64
}

// Compare copies, not titles. Adjacent Skeletons can look identical. A
// whole new deal, leaving a shop or simply looking below moves no card.
func changedStack(before, after engine.View, now float64) *stackMotion {
	if after.Decision != engine.Table || before.Phase != after.Phase {
		return nil
	}
	switch before.Decision {
	case engine.Victory, engine.Defeat:
		return nil
	}
	for i, old := range before.Stacks {
		if old.ID != 0 && old.ID != after.Stacks[i].ID {
			return moveStack(i, before, after, now)
		}
	}
	return nil
}

// The Hook keeps the old top immediately below the new one, even on a
// blind pull. Let the table fade in before removing a collected card.
func moveStack(i int, before, after engine.View, now float64) *stackMotion {
	old := before.Stacks[i]
	m := &stackMotion{stack: i, previous: old, start: now}
	switch {
	case after.Below[i].ID == old.ID:
		m.kind, m.duration = pullForward, 610
	case (before.Decision == engine.Reward || before.Decision == engine.Carve) && old.Kind == "fight":
		m.kind, m.duration = burnAway, 930
		m.start += 250
	default:
		m.kind, m.duration = liftAway, 475
		if before.Decision != engine.Table {
			m.start += 185
		}
	}
	return m
}

func (a *screens) moving(i int) bool { return a.motion != nil && a.motion.stack == i }

// A click can hurry the animation along but cannot also open the next
// room. Clear the old hit areas before the settled board accepts input.
func (a *app) motionInput() {
	if a.in.released || a.asked(binding.Playback, binding.Skip, binding.Cancel) {
		a.clear()
	}
}

// Draw the moving face last so it can travel over a neighbouring pile.
// Only the Hook moves the incoming face. A spent room uncovers a new one.
func (a *screens) moveCard(screen pen) {
	p := a.stacksPen(screen)
	m := a.motion
	t := min(1, max(0, (a.now-m.start)/m.duration))
	x := stackX(m.stack)
	switch m.kind {
	case pullForward:
		lift := math.Pow(math.Sin(t*math.Pi), 2)
		a.veil(screen, faint(ink, .42*lift))
		p.glow(x, 479, 370, 480, lamp, .28*lift)
		q, angle := p.pull(m.stack, t, lift)
		q.tiltCard(a.captureRoom(p, a.view.Stacks[m.stack], false), angle)
	case burnAway:
		p.to(x-256, 140).burn(a.captureRoom(p, m.previous, false), t)
	case liftAway:
		p.to(x, 479).discard(a.captureRoom(p, m.previous, false), t)
	}
}

// A used service lifts intact and drifts away like a discarded card.
// It has no scorched edge or embers, even if the next room is a fight.
func (p pen) discard(face *ebiten.Image, t float64) {
	by := look.Ease(t)
	lift := math.Sin(math.Pi * by)
	q := p.to(42*by, -169*by).turned(12 * by).sized(1 + .08*lift - .26*by)
	q = q.faded(1 - look.Ease((t-.58)/.42))
	q.to(5, 14).notched(-252, -335, 504, 670, 24, faint(ink, .45*lift))
	q.tiltCard(face, .42*by)
}

// Burn only the old card. The sparks follow its rising edge and use
// fixed offsets so visual effects never touch the run's random stream.
func (p pen) burn(face *ebiten.Image, t float64) {
	size := face.Bounds().Size()
	opts := &ebiten.DrawRectShaderOptions{Images: [4]*ebiten.Image{face}, Uniforms: map[string]any{"Progress": float32(t)}}
	opts.GeoM.Scale(512/float64(size.X), 678/float64(size.Y))
	opts.GeoM.Concat(p.m)
	p.on.DrawRectShader(size.X, size.Y, p.kit.burn, opts)
	for i := range 64 {
		s := float64(i)
		age := (t - .14 - .66*math.Mod(s*.618, 1)) / .20
		if age <= 0 || age >= 1 {
			continue
		}
		glow := math.Sin(age * math.Pi)
		x := 23 + 466*math.Mod(s*.413, 1) + 23*math.Sin(s+age*4)
		y := 833 - 988*(t-.2*age) - age*(174+75*math.Sin(3*s))
		q := p.to(x, y).turned(16 * math.Sin(4*s+t))
		q.glow(0, 0, 15, 22, ember, .65*glow)
		q.stretched(.62, 1.5).diamond(0, 0, glow*(3+math.Sin(s)), candle)
	}
}
