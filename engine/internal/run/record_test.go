package run

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// Edited packs exercise exactly the production loader and hook environment.
// No debug action or preloaded fight is needed.
func edited(t *testing.T, change func(string) string) *Content {
	t.Helper()
	b, err := os.ReadFile("../../../testdata/core/core.lua")
	if err != nil {
		t.Fatal(err)
	}
	src := change(string(b))
	if string(b) == src {
		t.Fatal("the change did not match the test pack")
	}
	c, err := Load(fstest.MapFS{"core.lua": {Data: []byte(src)}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func restore(t *testing.T, r *Run) *Run {
	t.Helper()
	data, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	copy, err := r.content.Restore(data)
	if err != nil {
		t.Fatal(err)
	}
	identical(t, r, copy)
	return copy
}

func identical(t *testing.T, r, other *Run) {
	t.Helper()
	if !reflect.DeepEqual(r.live, other.live) || !reflect.DeepEqual(r.Recording(), other.Recording()) || !reflect.DeepEqual(r.Choices(), other.Choices()) {
		t.Fatal("state, commands or next choices differ")
	}
}

func replay(t *testing.T, r *Run) {
	t.Helper()
	other, err := r.content.Replay(r.Recording())
	if err != nil {
		t.Fatal(err)
	}
	identical(t, r, other)
}

func begin(t *testing.T, c *Content) *Run {
	t.Helper()
	r, err := c.New(c.First(7))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func revealing(t *testing.T) *Run {
	t.Helper()
	c := edited(t, func(s string) string {
		s = strings.Replace(s, "damage=12", "damage=1, reveal={'guard'}, thenblock=3, extradice=1", 1)
		return strings.Replace(s, "faces={1,2,3,4,5,6}", "faces={2,2,2,2,2,2}", 1)
	})
	r := begin(t, c)
	enter(t, r, "fight")
	return r
}

func TestSecondDieAndSecondOffer(t *testing.T) {
	r := revealing(t)
	v := r.View().Combat
	cmd := attack(t, r)
	cmd.Roll = v.Rolls[1].ID
	before := r.live.clone()
	f, err := r.Forecast(cmd)
	if err != nil || !f.Uncertain || !reflect.DeepEqual(before, r.live) {
		t.Fatalf("bad preview %v %v", f, err)
	}
	steps := play(t, r, cmd)
	events(t, steps, "paid", "hit", "roll", "reveal")
	if r.View().Combat.Rolls[0] != v.Rolls[0] || steps[0].Target != v.Rolls[1].ID {
		t.Fatal("spent wrong twin")
	}
	pickSecond(t, r)
}

func events(t *testing.T, steps []Step, want ...string) {
	t.Helper()
	var got []string
	for _, s := range steps {
		got = append(got, s.Kind)
	}
	if !slices.Equal(want, got) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

func pickSecond(t *testing.T, r *Run) {
	t.Helper()
	other := restore(t, r)
	offers := other.View().Offers
	if len(offers) != 3 || offers[0].ID == offers[1].ID || offers[0].Name != offers[1].Name {
		t.Fatal(offers)
	}
	cmd := r.Choices()[1]
	if cmd.Source != offers[1].ID {
		t.Fatal(cmd)
	}
	events(t, play(t, other, cmd), "kept", "block")
	if other.live.Combat.Block != 3 || other.live.Combat.Hand[4].ID != cmd.Source {
		t.Fatal("lost continuation")
	}
	reject(t, other, cmd)
	play(t, r, cmd)
	identical(t, r, other)
	replay(t, other)
}

func reject(t *testing.T, r *Run, c Command) {
	t.Helper()
	before := r.live.clone()
	rec := r.Recording()
	if _, err := r.Play(c); err == nil {
		t.Fatal("accepted", c)
	}
	if !reflect.DeepEqual(before, r.live) || !reflect.DeepEqual(rec, r.Recording()) {
		t.Fatal("rejected command mutated the run")
	}
}

func TestRestoreAndReplay(t *testing.T) {
	r := startFight(t)
	cmd := attack(t, r)
	bad := cmd
	bad.Target = cmd.Roll
	reject(t, r, bad)
	play(t, r, cmd)
	r = restore(t, r)
	reject(t, r, cmd)
	play(t, r, choice(t, r, "end"))
	replay(t, r)
	data, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 1
	if _, err = r.content.Restore(data); err == nil {
		t.Fatal("damaged save loaded")
	}
}
