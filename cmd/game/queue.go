package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"knifedrop/cmd/game/internal/binding"
)

// Everything that plays the game comes through here. The queue holds whole
// frames: a click is a press and a later release, and two keys in one frame
// are one choice. Each tick takes one. Only a script puts in more than that.
type queue struct {
	frames []input
	line   func(ready bool) // plays one typed line, if somebody has sent one
}

func (a *app) read() (input, error) {
	if len(a.queue.frames) == 0 {
		frames, err := a.gather()
		if err != nil {
			return input{}, err
		}
		a.queue.frames = frames
	}
	in := a.queue.frames[0]
	a.queue.frames = a.queue.frames[1:]
	return in, nil
}

func (a *app) gather() ([]input, error) {
	if a.script != nil {
		return a.script.next(a)
	}
	x, y := a.stagePoint(ebiten.CursorPosition())
	_, scroll := ebiten.Wheel()
	in := input{x: x, y: y, scroll: scroll, pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft), keys: binding.Pressed()}
	if a.remote != nil {
		in = a.noticed(in, ebiten.IsFocused())
	}
	return []input{in}, nil
}

// The mouse and keys go first in each tick. If they did anything, a typed line
// waits for the next one. It never stands in the queue, where it would hold
// them up. Whoever sends it keeps it until now, and can still give up.
func (a *app) takeLine() {
	if a.queue.line != nil {
		a.queue.line(a.in.quiet() && len(a.queue.frames) == 0 && a.ready())
	}
}

func (in input) quiet() bool {
	return !in.pressed && !in.released && in.scroll == 0 && len(in.keys) == 0
}

// Ready means that a typed line wouldn't cut anything off.
func (a *app) ready() bool {
	return !a.busy() && a.failure == nil && a.err == nil && !a.holding()
}

// A press can start outside a control. A bag item picked up with a click
// can outlive the press. Both must keep a typed command from cutting in.
type pointerState struct {
	down   bool
	held   zone
	carry  bagHand
	opener pointerGuard
}

// A release event is still in the input snapshot when the frame is drawn.
// Only a live press owns the pointer, even when Tab changes focus.
func (p *pointerState) pointerPress() bool {
	return p.down || p.held.kind != ""
}

func (p *pointerState) holding() bool {
	return p.pointerPress() || p.carry.id != 0
}

// LetGo also handles focus loss, when the release may happen in another
// window. Only a deliberate click or keyboard pickup survives the release.
func (p *pointerState) letGo() {
	p.down, p.held = false, zone{}
	if p.carry.fresh {
		p.carry = bagHand{}
	}
}

// Busy is true until the last move has been shown.
func (a *app) busy() bool { return len(a.unfinished()) > 0 }
