package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
)

// script plays the game by itself, to check it and take pictures of it. It moves the mouse
// and presses keys, so whatever it does is something you could do.
//
//	click 960 540     drag 700 950 915 600     point 1345 500     key e
//	wait 400          line {"end": true}       shot fight.png     hurry
//	manual            play {"end": true}       type war horn
//	size 1920 1200    dismiss
//
// line and play do what a line in a scenario would, and play waits for you to have seen it.
// manual stops you walking on across the board by yourself after a fight, and fast is for a long script.
//
// size is how big the window is. Places are still counted from the corner of the stage, so on a tall screen the top
// is less than 0.
//
// Steps are split by semicolons or new lines.
type script struct {
	steps []string
	until float64 // it's waiting
	x, y  float64
	w, h  float64 // how big the window is
	shot  string  // to save, once this has been drawn
	queue []input

	manual   bool // it says when to walk on
	watching bool // it waits for everything to finish
}

func newScript(text string) *script {
	s := &script{w: wide, h: high}
	for _, step := range strings.FieldsFunc(text, func(r rune) bool { return r == ';' || r == '\n' }) {
		if step = strings.TrimSpace(step); step != "" {
			s.steps = append(s.steps, step)
		}
	}
	return s
}

// A requested frame stays pending until Draw has saved it.
func (s *script) capturing() bool { return s != nil && s.shot != "" }

// next is what the mouse and keyboard do now. It finishes the game when it runs out.
func (s *script) next(a *app) (input, error) {
	still := input{x: s.x, y: s.y}
	if len(s.queue) > 0 {
		in := s.queue[0]
		s.queue = s.queue[1:]
		return in, nil
	}
	if a.now < s.until || s.watching && (a.next != nil || a.fade != nil) {
		return still, nil
	}
	if len(s.steps) == 0 {
		return still, ebiten.Termination
	}
	step := s.steps[0]
	s.steps = s.steps[1:]
	if err := s.do(a, step); err != nil {
		return still, fmt.Errorf("%s: %w", step, err)
	}
	return still, nil
}

func (s *script) do(a *app, step string) error {
	what, rest, _ := strings.Cut(step, " ")
	switch what {
	case "point", "click", "drag":
		return s.mouse(what, rest)
	case "key":
		var k ebiten.Key
		if err := k.UnmarshalText([]byte(rest)); err != nil {
			return err
		}
		s.queue = append(s.queue, input{x: s.x, y: s.y, keys: []ebiten.Key{k}})
	case "type":
		s.queue = append(s.queue, input{x: s.x, y: s.y, typed: []rune(rest)})
	case "wait":
		var ms float64
		_, err := fmt.Sscan(rest, &ms)
		s.until = a.now + ms
		return err
	case "fast":
		ebiten.SetTPS(20 * ebiten.DefaultTPS)
	case "manual":
		s.manual = true
	case "size":
		_, err := fmt.Sscan(rest, &s.w, &s.h)
		return err
	case "hurry":
		a.hurry()
	case "dismiss":
		// Recordings omit UI-only actions such as closing the deck
		// after learning a fragment. Long scripted runs need them too.
		for a.top() != nil {
			a.pop()
		}
	case "line":
		return a.line(rest, true)
	case "play":
		s.watching = true
		return a.line(rest, false)
	case "shot":
		s.shot = rest
	default:
		return fmt.Errorf("there's no step called %q", what)
	}
	return nil
}

func (s *script) mouse(what, rest string) error {
	var x, y, u, v float64
	if n, err := fmt.Sscan(rest, &x, &y, &u, &v); n < 2 {
		return err
	}
	at := input{x: x, y: y}
	s.queue = append(s.queue, at, at)
	down, up := at, at
	down.pressed, up.released = true, true
	switch what {
	case "click":
		s.queue = append(s.queue, down, at, up)
	case "drag":
		x, y = u, v
		at = input{x: u, y: v}
		up.x, up.y = u, v
		s.queue = append(s.queue, down, at, at, up)
	}
	s.x, s.y = x, y
	return nil
}

// line does what a line in a scenario would.
func (a *app) line(text string, hurry bool) error {
	l, err := headless.Parse([]byte(text))
	if err != nil {
		return err
	}
	c, err := a.session.Resolve(l)
	if err != nil {
		return err
	}
	a.do(c)
	if hurry {
		a.hurry()
	}
	return nil
}

func savePicture(name string, img *ebiten.Image) error {
	file, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := png.Encode(file, img); err != nil {
		_ = file.Close() // the first problem is the one worth hearing about
		return err
	}
	return file.Close()
}
