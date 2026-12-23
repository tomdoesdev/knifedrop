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
		choice := headless.StartSetup{Seed: seed, Adventurer: sim.Adventurers()[seed%2].ID, Idol: seed%3 == 0, Weapon: "hammer"}
		if seed%4 != 0 {
			choice.Dungeon = sim.Dungeons()[0].ID
		}
		c, err := choice.Choice()
		if err != nil {
			t.Fatal(err)
		}
		setup, err := c.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		if seed%4 == 1 { // somewhere small, with something of everything
			setup.Dungeon = &headless.DungeonSetup{Floors: []headless.FloorSetup{
				{Map: []string{"######", "#<._>#", "##=###", "##.###", "######"}},
				{Map: []string{"#####", "#<ab#", "#####"}, Legend: map[string]headless.ThingSetup{"a": {Items: []sim.CardID{"potion"}}, "b": {Gear: &headless.GearSetup{ID: "longsword"}}}},
			}}
		}
		if seed%4 == 2 {
			setup.Dungeon, setup.Delve = nil, &headless.DelveSetup{ID: sim.Delves()[seed/4%uint64(len(sim.Delves()))].ID}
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
		"explore": `{"explore":true,"far":true}`, "step explore": `{"explore":true}`, "NE": `{"go":"ne"}`,
		"to 12 4": `{"toward":{"x":12,"y":4},"far":true}`, "to down": `{"to_stairs":"down","far":true}`,
		"take flash powder": `{"take":"flash_powder"}`, "play oil on offhand": `{"play":"oil","on":"offhand"}`,
		"play well_rested choose find slash cleave": `{"play":"well_rested","choose":"find","find":["slash","cleave"]}`,
		`{"wait":true}`: `{"wait":true}`,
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
	for _, wrong := range []string{"", "dance", "play", "to nowhere special", "learn siphon", "play slash z9", `{"wait":`, "play slash a1 b1 on", "put rope", "put rope there"} {
		if l, err := read(wrong); err == nil {
			t.Errorf("%q was read as %+v", wrong, l)
		}
	}
}

// The screen shows everything you know, and how to do everything you can.
func TestTheScreenShowsYourChoices(t *testing.T) {
	for seed := range uint64(12) {
		s, err := headless.Start(t.TempDir(), seed, headless.Choice{Fight: headless.PracticeFight() + 1, Adventurer: "pip", Weapon: "hammer", Offhand: "torch"})
		if err != nil {
			t.Fatal(err)
		}
		luck := rand.New(rand.NewPCG(seed, 4))
		for range 60 {
			if s.Run.Outcome != sim.Ongoing {
				break
			}
			var out strings.Builder
			v := player.Look(s.Run)
			screen{&out, v}.draw()
			want := []string{fmt.Sprintf("Health %d/%d", v.Health, v.MaxHealth), fmt.Sprintf("Attention %d", v.Attention)}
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
				for _, l := range v.Place.Items {
					want = append(want, l.Name+" ")
				}
				for _, p := range v.Place.Packs {
					want = append(want, mood(p))
				}
			}
			for _, text := range want {
				if !strings.Contains(out.String(), text) {
					t.Fatalf("seed %d: there's no %q in\n%s", seed, text, &out)
				}
			}
			if _, err := s.Play(headless.Line{Explore: true, Far: true}); err != nil {
				legal := s.Run.Legal()
				if _, err := s.Do(legal[luck.IntN(len(legal))]); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
