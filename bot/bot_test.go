package bot

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
)

// The bot mustn't know the order of anything a player couldn't see.
func TestTheBotCantSeeHiddenCards(t *testing.T) {
	for seed := range uint64(40) {
		setup, err := headless.Choice{Fight: 4, Adventurer: "marta", Weapon: "hammer", Offhand: "shield"}.Setup(seed)
		if err != nil {
			t.Fatal(err)
		}
		r, _, err := headless.StartRun(setup)
		if err != nil {
			t.Fatal(err)
		}
		want := New(Styles[0], 1).planTurn(r.Fight, false)
		slices.Reverse(r.Fight.Draw)
		slices.Reverse(r.Fight.Bag)
		if got := New(Styles[0], 1).planTurn(r.Fight, false); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: it planned %v, but with the hidden cards reversed, %v", seed, want, got)
		}
	}
}

func TestPlanningChangesNothing(t *testing.T) {
	setup, err := headless.Choice{Fight: 5, Adventurer: "pip", Weapon: "rusty_sword", Offhand: "torch", Idol: true}.Setup(3)
	if err != nil {
		t.Fatal(err)
	}
	a, _, _ := headless.StartRun(setup)
	b, _, _ := headless.StartRun(setup)
	New(Styles[0], 1).planTurn(a.Fight, false)
	if !reflect.DeepEqual(a.Fight, b.Fight) {
		t.Error("planning changed the real fight")
	}
}

func TestStylesKeepTheirPromises(t *testing.T) {
	builds := Builds()[:1]
	results, err := PlayAll(builds, Styles, 12, 1)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := PlayAll(builds, Styles, 12, 1)
	if !reflect.DeepEqual(results, again) {
		t.Error("the same seeds gave a different report")
	}
	normal, noSatchel, never := results[0][0], results[0][1], results[0][2]
	if noSatchel.Taken != 0 || noSatchel.Quick[3] != 0 || never.Overexerted != 0 {
		t.Errorf("a style did what it shouldn't: %+v, %+v", noSatchel, never)
	}
	if normal.Taken == 0 || normal.Overexerted == 0 {
		t.Errorf("it never tried items or overexerting: %+v", normal)
	}
	// Every turn has exactly one entry, and every run ends once.
	turns := 0
	for _, n := range normal.Quick {
		turns += n
	}
	if turns != normal.Rounds {
		t.Errorf("counted %d turns in %d rounds", turns, normal.Rounds)
	}
	ends := normal.Won
	for _, n := range normal.DiedIn {
		ends += n
	}
	if ends != 12 || normal.Runs != 12 {
		t.Errorf("%d endings for %d runs", ends, normal.Runs)
	}
	if normal.Learned == 0 || results[0][5].Learned != 0 {
		t.Errorf("learned %d techniques playing normally, and %d refusing them all", normal.Learned, results[0][5].Learned)
	}
	var out strings.Builder
	results.Print(&out, builds, Styles)
	if !strings.Contains(out.String(), "RUNS CLEARED") {
		t.Error("the report is empty")
	}
}
