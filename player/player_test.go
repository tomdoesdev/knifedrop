package player_test

import (
	"slices"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/sim"
)

// Every choice you're offered works, whatever happens.
func TestChoicesWork(t *testing.T) {
	names := map[string]bool{}
	for seed := range uint64(12) {
		setup, err := headless.Choice{Fight: headless.PracticeFight() + 1, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		r, _, err := headless.StartRun(setup)
		if err != nil {
			t.Fatal(err)
		}
		for range 250 {
			if !r.Between() {
				break
			}
			for _, c := range player.Look(r).Choices {
				if c.Name == "" || c.Note == "" {
					t.Fatalf("a choice with nothing on it: %+v", c)
				}
				names[c.Name] = true
				if err := r.Check(c.Command); err != nil {
					t.Fatalf("%s: %v", c.Name, err)
				}
			}
			way, err := r.Explore()
			if down, ok := r.Dungeon.Floor().Known.Find(sim.StairsDown); ok && r.Dungeon.At != down {
				way, err = r.Toward(down)
			}
			if err != nil {
				break
			}
			if _, err := r.Apply(sim.Command{Kind: sim.Step, Dir: way}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, want := range []string{"Leave the dungeon", "Wait", "Go down the stairs"} {
		if !names[want] {
			t.Errorf("%q never came up in %v", want, names)
		}
	}
}

// You're shown found gear next to what you'd leave for it, and how weighed down
// you'd be in the next fight.
func TestWhatYouHave(t *testing.T) {
	r, _, err := headless.StartRun(headless.RunSetup{Seed: 1,
		Bringing: headless.Bringing{Adventurer: "marta", Baggage: slices.Repeat([]sim.CardID{"ration"}, 24)},
		Gear:     []headless.GearSetup{{ID: "rusty_sword"}},
		Dungeon:  &headless.DungeonSetup{Floors: []headless.FloorSetup{{Map: []string{"<g.."}, Legend: map[string]headless.ThingSetup{"g": {Gear: &headless.GearSetup{ID: "longsword"}}}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if v := player.Look(r); len(v.Found) != 0 || len(v.Place.Items) != 1 || v.Place.Items[0].Text != "Guarded slash, Slash, Cleave, Thrust" {
		t.Errorf("before getting there: %+v, %+v", v.Found, v.Place.Items)
	}
	for _, c := range []sim.Command{{Kind: sim.Step, Dir: "e"}, {Kind: sim.Wear, Gear: "longsword"}} {
		if _, err := r.Apply(c); err != nil {
			t.Fatal(err)
		}
	}
	v := player.Look(r)
	if len(v.Found) != 1 || v.Found[0].Name != "Rusty sword" || v.Found[0].Instead.Name != "Longsword" || len(v.Found[0].Cards) != 4 {
		t.Errorf("after swapping: %+v", v.Found)
	}
	if v.Blocked == 0 || v.Exertion != v.Blocked {
		t.Errorf("weighing %d, %d of the bar is blocked, and %d is filled", v.Weight, v.Blocked, v.Exertion)
	}
}
