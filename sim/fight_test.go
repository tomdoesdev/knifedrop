package sim

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func skeletonFight(seed uint64) *Fight {
	f, _ := NewFight(seed, StartingDeck, StartingHealth, StartingHealth, []Enemy{NewEnemy(Skeleton, Square{})})
	return f
}

// legal lists every command you could give right now.
func legal(f *Fight) []Command {
	cmds := []Command{{Kind: EndTurn}}
	for i := range f.Hand {
		for j := range f.Hand { // giving up one or two cards is enough to clear anything
			for _, give := range [][]int{{j}, {i, j}, {j, (j + 1) % len(f.Hand)}} {
				if c := (Command{Kind: ClearCard, Index: i, Discard: give}); f.Check(c) == nil {
					cmds = append(cmds, c)
				}
			}
		}
		for _, e := range f.Enemies {
			if c := (Command{Kind: PlayCard, Index: i, Target: e.At}); f.Check(c) == nil {
				cmds = append(cmds, c)
			}
		}
	}
	return cmds
}

func mustApply(t *testing.T, f *Fight, c Command) []Event {
	t.Helper()
	events, err := f.Apply(c)
	if err != nil {
		t.Fatalf("%+v: %v", c, err)
	}
	return events
}

func TestRandomFights(t *testing.T) {
	outcomes := map[Outcome]int{}
	cleared, overexerted, pushed := 0, 0, 0
	for seed := range uint64(500) {
		choose := rand.New(rand.NewPCG(seed, 1))
		n := int(seed)
		deck := Deck(Weapons[n%2], Offhands[n/2%2])
		enemies := Encounters[n/4%len(Encounters)].Enemies
		a, _ := NewFight(seed, deck, StartingHealth, StartingHealth, enemies)
		b, _ := NewFight(seed, deck, StartingHealth, StartingHealth, enemies)
		want := slices.Sorted(slices.Values(deck))
		for range 1000 {
			if a.Outcome != Ongoing {
				break
			}
			cmds := legal(a)
			c := cmds[choose.IntN(len(cmds))]
			events := mustApply(t, a, c)

			// The same seed and commands give the same fight.
			if again := mustApply(t, b, c); !reflect.DeepEqual(events, again) {
				t.Fatalf("seed %d: %v then %v", seed, events, again)
			}
			// Every enemy stands on the grid, on a square of its own.
			taken := map[Square]bool{}
			for _, e := range a.Enemies {
				if e.At.Col < 0 || e.At.Col >= GridSize || e.At.Row < 0 || e.At.Row >= GridSize || taken[e.At] {
					t.Fatalf("seed %d: enemies are at impossible squares: %v", seed, a.Enemies)
				}
				taken[e.At] = true
			}
			// Cards never vanish or multiply.
			for _, e := range events {
				if e.Kind == EnemyPushed {
					pushed++
				}
				if e.Kind == CardAdded {
					want = append(want, Daze)
					slices.Sort(want)
				}
			}
			if got := slices.Sorted(slices.Values(slices.Concat(a.Hand, a.Draw, a.Discard, a.Graveyard))); !slices.Equal(got, want) {
				t.Fatalf("seed %d: cards are %v, want %v", seed, got, want)
			}
		}
		outcomes[a.Outcome]++
		cleared += len(a.Graveyard)
		overexerted += a.Overexertion
	}
	if outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0 {
		t.Errorf("want every fight finished, with some won and some lost: %v", outcomes)
	}
	if cleared == 0 || overexerted == 0 || pushed == 0 {
		t.Errorf("want some clearing, overexerting, and pushing: %d, %d, %d", cleared, overexerted, pushed)
	}
}

func TestIllegalCommandsChangeNothing(t *testing.T) {
	f := skeletonFight(1)
	f.Hand = []CardID{Slash, Fumble}
	won := skeletonFight(1)
	won.Outcome = Won
	for _, tc := range []struct {
		name string
		f    *Fight
		c    Command
		want error
	}{
		{"no such card", f, Command{Kind: PlayCard, Index: 2}, ErrNoCard},
		{"negative index", f, Command{Kind: PlayCard, Index: -1}, ErrNoCard},
		{"unplayable", f, Command{Kind: PlayCard, Index: 1}, ErrUnplayable},
		{"empty square", f, Command{Kind: PlayCard, Target: Square{Col: 2}}, ErrNoTarget},
		{"giving up one card twice", f, Command{Kind: ClearCard, Index: 1, Discard: []int{0, 0}}, ErrBadDiscard},
		{"clearing a card with itself", f, Command{Kind: ClearCard, Index: 1, Discard: []int{1}}, ErrBadDiscard},
		{"giving up a missing card", f, Command{Kind: ClearCard, Index: 1, Discard: []int{5}}, ErrNoCard},
		{"fight over", won, Command{Kind: EndTurn}, ErrFightOver},
	} {
		before := *tc.f
		before.Hand = slices.Clone(tc.f.Hand)
		before.Enemies = slices.Clone(tc.f.Enemies)
		events, err := tc.f.Apply(tc.c)
		if !errors.Is(err, tc.want) || events != nil {
			t.Errorf("%s: got %v, %v", tc.name, events, err)
		}
		if !reflect.DeepEqual(before, *tc.f) {
			t.Errorf("%s: the fight changed", tc.name)
		}
	}
}
