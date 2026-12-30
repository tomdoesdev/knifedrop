package main

import (
	"fmt"
	"image/png"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Script drives only pointer and key events through the same input as live play.
// Coordinates use the original game's 1920 by 1080 logical stage.
type script struct {
	steps []string
	until float64 // it's waiting
	x, y  float64
	shot  string // to save, once this has been drawn
	queue []input
}

func newScript(text string) *script {
	s := &script{}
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
	if a.now < s.until || s.capturing() {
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
	case "wait":
		var ms float64
		_, err := fmt.Sscan(rest, &ms)
		s.until = a.now + ms
		return err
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
