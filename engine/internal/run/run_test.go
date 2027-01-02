package run

import (
	"os"
	"reflect"
	"testing"

	"knifedrop/internal/check"
)

func startFight(t *testing.T) *Run {
	t.Helper()
	content, err := Load(os.DirFS("../../../testdata/core"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := content.New(content.First(7))
	if err != nil {
		t.Fatal(err)
	}
	enter(t, r, "fight")
	return r
}

func enter(t *testing.T, r *Run, kind string) {
	t.Helper()
	for _, room := range r.View().Stacks {
		if room.Kind == kind {
			play(t, r, Command{Number: r.live.Number, Action: "enter", Source: room.ID})
			return
		}
	}
	t.Fatalf("missing %s", kind)
}

func choice(t *testing.T, r *Run, action string) Command {
	t.Helper()
	for _, cmd := range r.Choices() {
		if cmd.Action == action {
			return cmd
		}
	}
	t.Fatalf("no %s in %s", action, r.live.Decision)
	return Command{}
}

func play(t *testing.T, r *Run, c Command) []Step {
	t.Helper()
	steps := attempt(t, r, c)
	check.ErrorIf(t, len(r.Skipped()) > 0, "left out by mistake: %v", r.Skipped())
	return steps
}

// Skips plays a move with effects that go wrong. They have to be these, and
// each one only once.
func skips(t *testing.T, r *Run, c Command, want ...string) []Step {
	t.Helper()
	steps := attempt(t, r, c)
	var got []string
	for _, s := range r.Skipped() {
		got = append(got, s.Effect+" on "+s.When)
	}
	equal(t, "left out", got, want)
	return steps
}

func attempt(t *testing.T, r *Run, c Command) []Step {
	t.Helper()
	steps, err := r.Play(c)
	if err != nil {
		t.Fatal(err)
	}
	for i, s := range steps {
		check.ErrorIf(t, s.Parent < 0 || s.Parent > i, "step %d comes before its cause, %d", i+1, s.Parent)
	}
	return steps
}

func TestAim(t *testing.T) {
	r := startFight(t)
	before := r.live.clone()
	cmd := attack(t, r)
	f, err := r.Forecast(cmd)
	if err != nil || !reflect.DeepEqual(before, r.live) {
		t.Fatalf("forecast: %v", err)
	}
	steps, err := r.Play(cmd)
	if err != nil || len(steps) < 2 || steps[1].Amount != f.Loss {
		t.Fatalf("hit: %v %v", steps, err)
	}
	if _, err = r.Play(cmd); err != ErrInvalid {
		t.Fatal("accepted stale command")
	}
}

func attack(t *testing.T, r *Run) Command {
	t.Helper()
	for _, c := range r.Choices() {
		if c.Action == "play" && c.Target != 0 {
			return c
		}
	}
	t.Fatal("no attack")
	return Command{}
}
