package sim

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func skeletonFight(seed uint64) *Fight {
	f, _ := NewFight(seed, Setup{Health: StartingHealth, MaxHealth: StartingHealth, Deck: StartingDeck,
		Enemies: []Enemy{NewEnemy("skeleton", Square{})}})
	return f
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
		setup := Setup{Health: StartingHealth, MaxHealth: StartingHealth, Deck: deck,
			Satchel: StartingSatchel, Belt: Adventurers[0].Belt, Baggage: append([]CardID{Idol}, StartingRations...),
			Enemies: Encounters[n/4%len(Encounters)].Enemies}
		a, _ := NewFight(seed, setup)
		b, _ := NewFight(seed, setup)
		want := slices.Sorted(slices.Values(slices.Concat(deck, setup.Satchel, setup.Belt, setup.Baggage)))
		for range 1000 {
			if a.Outcome != Ongoing {
				break
			}
			cmds := a.Legal()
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
			if a.Exertion < a.Blocked || a.Blocked < 0 || a.Health > a.MaxHealth || len(a.Satchel) > satchelSize {
				t.Fatalf("seed %d: impossible numbers: %+v", seed, a)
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
			if got := slices.Sorted(slices.Values(slices.Concat(a.Hand, a.Draw, a.Discard, a.Graveyard,
				a.Satchel, a.Bag, a.Belt, a.Baggage, a.Dropped))); !slices.Equal(got, want) {
				t.Fatalf("seed %d: cards are %v, want %v", seed, got, want)
			}
		}
		outcomes[a.Outcome]++
		cleared += len(a.Graveyard)
		overexerted += a.Overexertion()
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
	f.Hand = []CardID{"slash", Fumble}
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
		{"no such item", f, Command{Kind: TakeItem, Index: 0}, ErrNoItem},
		{"nothing on the belt", f, Command{Kind: UseBelt, Index: 0}, ErrNoItem},
		{"dropping what you don't have", f, Command{Kind: DropItem, Item: Idol}, ErrNoItem},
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

// The page shows this before you use an item.
func TestItemsCostNoExertion(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck, Enemies: Encounters[0].Enemies})
	f.Exertion = BarSize - 1
	archer := Square{0, 2}
	if got := f.Cost("knife", archer); got != 0 || f.WouldOverexert("knife", archer) {
		t.Errorf("a knife past a Skeleton costs %d", got)
	}
	if got := f.Cost("slash", archer); got != 3 {
		t.Errorf("a Slash past a Skeleton costs %d, want 3", got)
	}
}
