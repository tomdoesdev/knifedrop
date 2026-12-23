package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// Anything you can do can be typed, and whole runs can be played that way. If this
// fails after adding a command, teach words.go about it before the page.
func TestEverythingCanBeTyped(t *testing.T) {
	tried := map[sim.CommandKind]int{}
	ended := 0
	for seed := range uint64(60) {
		n := int(seed)
		setup, err := headless.Choice{Delve: sim.Delves()[n%len(sim.Delves())].ID, Adventurer: sim.Adventurers()[n/3%2].ID, Weapon: "hammer"}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		s, err := headless.NewSession(t.TempDir(), setup)
		if err != nil {
			t.Fatal(err)
		}
		luck := rand.New(rand.NewPCG(seed, 3))
		for range 500 {
			if s.Run.Outcome != sim.Ongoing {
				ended++
				break
			}
			if f := s.Run.Fight; !s.Run.Between() { // weak, so runs go on
				for i := range f.Enemies {
					f.Enemies[i].Health = min(f.Enemies[i].Health, 3)
				}
			}
			legal := s.Run.Legal()
			c := legal[luck.IntN(len(legal))]
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn || c.Kind == sim.GoDown }); i >= 0 && luck.IntN(3) == 0 {
				c = legal[i]
			}
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return tried[c.Kind] == 0 }); i >= 0 {
				c = legal[i]
			}
			tried[c.Kind]++
			want := headless.Record(s.Run, c)
			typed := write(want)
			if got, err := read(typed); err != nil || !same(got, want) {
				t.Fatalf("%+v is written %q, which reads as %+v, %v", want, typed, got, err)
			}
			var out strings.Builder
			if err := play(s, strings.NewReader(typed+"\n"), &out, true); err != nil {
				t.Fatal(err)
			}
			// It's drawn before and after, or only before if nothing happened.
			if strings.Count(out.String(), "Health ") != 2 || !strings.Contains(out.String(), "> "+typed+"\n") || strings.Contains(out.String(), "%!") {
				t.Fatalf("after %q:\n%s", typed, &out)
			}
		}
		s.Close()
	}
	for kind := range sim.CommandKinds {
		if tried[kind] == 0 {
			t.Errorf("command %d never came up, so typing it wasn't tested", kind)
		}
	}
	if ended == 0 {
		t.Error("no run was played to the end")
	}
}

func TestReading(t *testing.T) {
	for typed, want := range map[string]string{
		"take flash powder": `{"take":"flash_powder"}`, "play oil on offhand": `{"play":"oil","on":"offhand"}`,
		"play well_rested choose find slash cleave": `{"play":"well_rested","choose":"find","find":["slash","cleave"]}`,
		`{"rest":true}`: `{"rest":true}`,
		"put rope 3":    `{"put":"rope","in":3}`, "put rope#12 3": `{"put":"rope#12","in":3}`, "back rope": `{"back":"rope"}`,
		"give potion": `{"give_up":"potion"}`, "buckle picks": `{"buckle":"picks"}`, "pick none": `{"pick":"none"}`, "walk": `{"walk":true}`, "down": `{"go_down":true}`,
	} {
		line, err := headless.Parse([]byte(want))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := read(typed); err != nil || !same(got, line) {
			t.Errorf("%q: got %+v, %v, want %s", typed, got, err, want)
		}
		if again, err := read(write(line)); err != nil || !same(again, line) {
			t.Errorf("%s is written %q", want, write(line))
		}
	}
	for _, wrong := range []string{"", "dance", "play", "learn siphon", "play slash z9", `{"walk":`, "play slash r1 r2 on", "put rope", "put rope there"} {
		if l, err := read(wrong); err == nil {
			t.Errorf("%q was read as %+v", wrong, l)
		}
	}
}

// The screen shows everything you know, and how to do everything you can.
func TestTheScreenShowsYourChoices(t *testing.T) {
	for seed := range uint64(12) {
		s, err := headless.Start(t.TempDir(), seed, headless.Choice{Adventurer: "pip", Weapon: "hammer", Offhand: "torch"})
		if err != nil {
			t.Fatal(err)
		}
		luck := rand.New(rand.NewPCG(seed, 4))
		for range 120 {
			if s.Run.Outcome != sim.Ongoing {
				break
			}
			var out strings.Builder
			v := player.Look(s.Run)
			screen{&out, v}.draw()
			want := []string{fmt.Sprintf("Health %d/%d", v.Health, v.MaxHealth), fmt.Sprintf("Threat %d", v.Threat)}
			for _, c := range v.Choices {
				want = append(want, write(headless.Record(nil, c.Command)), c.Note)
			}
			for _, e := range v.Enemies {
				want = append(want, e.Name, e.Plan)
			}
			for _, c := range append(v.Hand, v.Belt...) {
				want = append(want, string(c.ID))
			}
			if v.Between {
				for _, c := range v.Row.Hand {
					want = append(want, describe(c))
				}
				for _, p := range v.Row.Places {
					if p.Card != nil && v.Row.Phase != sim.Resting {
						want = append(want, describe(*p.Card))
					}
				}
			}
			for _, text := range want {
				if !strings.Contains(out.String(), text) {
					t.Fatalf("seed %d: there's no %q in\n%s", seed, text, &out)
				}
			}
			legal := s.Run.Legal()
			c := legal[luck.IntN(len(legal))]
			if i := slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.WalkOn }); i >= 0 && luck.IntN(4) == 0 {
				c = legal[i]
			}
			if _, err := s.Do(c); err != nil {
				t.Fatal(err)
			}
		}
	}
}
