package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
)

// Script drives only pointer and key events through the same input as live play.
// Coordinates use the 1920 by 1080 logical stage.
type script struct {
	steps []string
	until float64 // it's waiting
	x, y  float64
	shot  string // to save, once this has been drawn
	queue []input
	draws []time.Duration
}

// Time CPU submission separately from PNG readback. This samples Draw,
// including resource uploads, and makes no claim about total frame time.
func (s *script) measureDraw() func() {
	start := time.Now()
	return func() { s.draws = append(s.draws, time.Since(start)) }
}

func (s *script) report() {
	n := len(s.draws)
	if n > 0 {
		slices.Sort(s.draws)
		log.Printf("Draw CPU, %d frames: median %s, p95 %s, slowest %s", n, s.draws[n/2], s.draws[n*95/100], s.draws[n-1])
	}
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
		s.report()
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
	case "key", "do":
		return s.key(a, what, rest)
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

func (s *script) key(a *app, what, name string) error {
	k, err := binding.Key(name)
	if what == "do" {
		k, err = a.keyFor(binding.Action(name))
	}
	s.queue = append(s.queue, input{x: s.x, y: s.y, keys: []ebiten.Key{k}})
	return err
}

// KeyFor finds whichever key does this where the player is, so a script
// still works after somebody changes the keys.
func (a *app) keyFor(act binding.Action) (ebiten.Key, error) {
	for _, p := range []binding.Place{a.where(), binding.Playback, binding.Preview} {
		if keys := a.binds.Keys(p, act); len(keys) > 0 {
			return keys[0], nil
		}
	}
	return 0, fmt.Errorf("%s does nothing in %s", act, a.where())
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
