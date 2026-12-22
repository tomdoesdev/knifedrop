package sim

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func skeletonFight(seed uint64) *Fight {
	f, _ := NewFight(seed, Setup{Health: StartingHealth, MaxHealth: StartingHealth, Deck: StartingDeck,
		Enemies: []Enemy{NewEnemy("skeleton", Square{})}})
	return f
}

// made is some cards that aren't part of a fight yet.
func made(ids ...CardID) []Card { return (&Person{Made: 1000}).newCards(ids) }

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
		gear := Outfit(Weapons[n%2], Offhands[n/2%2])
		setup := Setup{Health: StartingHealth, MaxHealth: StartingHealth, Gear: gear,
			Satchel: StartingSatchel, Belt: Adventurers[0].Belt, Baggage: append([]CardID{Idol}, StartingRations...),
			Enemies: Encounters[n/4%len(Encounters)].Enemies}
		a, _ := NewFight(seed, setup)
		b, _ := NewFight(seed, setup)
		everything := func(f *Fight) []Card {
			all := slices.Concat(f.Hand, f.Draw, f.Discard, f.Graveyard, f.Satchel, f.Bag, f.Belt, f.Baggage, f.Dropped)
			slices.SortFunc(all, func(a, b Card) int { return a.Num - b.Num })
			return all
		}
		want := everything(a)
		for i := 1; i < len(want); i++ {
			if want[i].Num == want[i-1].Num {
				t.Fatalf("seed %d: %v and %v have the same number", seed, want[i-1], want[i])
			}
		}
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
			if a.Exertion < a.Blocked || a.Blocked < 0 || a.Health > a.MaxHealth() || len(a.Satchel) > satchelSize {
				t.Fatalf("seed %d: impossible numbers: %+v", seed, a)
			}
			// Cards never vanish, multiply, or turn into each other.
			for _, e := range events {
				if e.Kind == EnemyPushed {
					pushed++
				}
				if e.Kind == CardAdded {
					want = append(want, e.Card) // which has the highest number so far
				}
			}
			if got := everything(a); !slices.Equal(got, want) {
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

// Any negative card has to cost what it says, not just the ones we have now.
func TestClearingCosts(t *testing.T) {
	lib, err := loadText(`card { id = "curse", name = "Curse", clear = { cards = 2 }, text = "?" }
		card { id = "chain", name = "Chain", clear = { attacks = 4 }, stuck = true, text = "?" }`)
	if err != nil {
		t.Fatal(err)
	}
	for id, c := range lib.cards {
		cards[id] = c
		defer delete(cards, id)
	}
	for _, tc := range []struct {
		card    CardID
		discard []int
		want    string
	}{
		{"curse", nil, "clearing a Curse means discarding 2 other cards"},
		{"curse", []int{1}, "discarding 2 other cards"},
		{"curse", []int{1, 3}, ""},
		{"chain", nil, "clearing a Chain means discarding attack cards costing 4 or more"},
		{"chain", []int{1}, "costing 4 or more"},
		{"chain", []int{1, 3}, "discarding attack cards"},
		{"chain", []int{1, 2}, ""},
	} {
		f := skeletonFight(1)
		f.Hand = made(tc.card, "slash", "slash", "brace")
		err := f.Check(Command{Kind: ClearCard, Discard: tc.discard})
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("clearing %s with %v: got %v, want %q", tc.card, tc.discard, err, tc.want)
		}
		if mustApply(t, f, Command{Kind: EndTurn}); f.Hand[0].ID == "chain" != (tc.card == "chain") {
			t.Errorf("after ending your turn with %s, you hold %v", tc.card, f.Hand)
		}
	}
}

func TestIllegalCommandsChangeNothing(t *testing.T) {
	f := skeletonFight(1)
	f.Hand = made("slash", "fumble")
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
		before, you := *tc.f, *tc.f.Person
		before.Person = &you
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
	knife, slash := made("knife")[0], made("slash")[0]
	if got := f.Cost(knife, archer); got != 0 || f.WouldOverexert(knife, archer) {
		t.Errorf("a knife past a Skeleton costs %d", got)
	}
	if got := f.Cost(slash, archer); got != 3 {
		t.Errorf("a Slash past a Skeleton costs %d, want 3", got)
	}
}
