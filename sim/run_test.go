package sim

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func TestRandomRuns(t *testing.T) {
	outcomes, saw := map[Outcome]int{}, map[EventKind]int{}
	for seed := range uint64(200) {
		choose := rand.New(rand.NewPCG(seed, 1))
		n := int(seed)
		setup := anyRun(n)
		a, _ := NewRun(seed, setup)
		b, _ := NewRun(seed, setup)
		carried := len(setup.Pack) + len(setup.Belt) + len(setup.Baggage)
		for range 5000 {
			if a.Outcome != Ongoing {
				break
			}
			c := a.anything(choose)
			graveyard := a.Fight.Graveyard
			events, err := a.applyWeakly(c, n)
			if err != nil {
				t.Fatalf("seed %d: %+v: %v", seed, c, err)
			}
			if again, _ := b.applyWeakly(c, n); !reflect.DeepEqual(events, again) {
				t.Fatalf("seed %d: %v then %v", seed, events, again)
			}
			for _, e := range events {
				saw[e.Kind]++
				if e.Kind == ItemFound {
					carried++
				}
			}
			// Only items you use up and rations you eat ever leave your pack.
			for _, id := range a.Fight.Graveyard[min(len(graveyard), len(a.Fight.Graveyard)):] {
				if id.Kind().Item() {
					carried--
				}
			}
			if c.Kind == Eat {
				carried--
			}
			if got := len(a.Pack) + len(a.Belt) + len(a.Baggage); a.Between() && got != carried {
				t.Fatalf("seed %d, after fight %d: carrying %d things, want %d", seed, a.Number, got, carried)
			}
			if a.Health > a.MaxHealth() || a.Health < 0 || a.Between() && a.Strains() >= ExhaustedAt || a.Outcome == Ongoing && a.MaxHealth() <= 0 {
				t.Fatalf("seed %d: impossible numbers: %+v", seed, a)
			}
		}
		outcomes[a.Outcome]++
	}
	if outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0 {
		t.Errorf("want every run finished, with some won and some lost: %v", outcomes)
	}
	for _, kind := range []EventKind{Rested, Ate, StillStrained, BecameExhausted, StrainRested, CardFound, AbilityUsed, ItemTaken, TechniqueLearned} {
		if saw[kind] == 0 {
			t.Errorf("event %d never happened", kind)
		}
	}
}

// How you play one fight mustn't change the shuffles in the next.
func TestFightsDontDependOnTheLastOne(t *testing.T) {
	var hands [][]Card
	var first []Card
	for wait := range 3 {
		r := twoFights(7, Setup{Health: StartingHealth, Deck: StartingDeck()})
		first = slices.Clone(r.Fight.Hand)
		for range wait {
			r.Apply(Command{Kind: EndTurn})
		}
		r.winFight()
		if _, err := r.Apply(Command{Kind: WalkOn}); err != nil {
			t.Fatal(err)
		}
		hands = append(hands, r.Fight.Hand)
	}
	if slices.Equal(first, hands[0]) {
		t.Error("the first and second fights are shuffled the same way")
	}
	if !slices.Equal(hands[0], hands[1]) || !slices.Equal(hands[1], hands[2]) {
		t.Errorf("the second fight started differently: %v", hands)
	}
}

// Once a fight gives your things back, they mustn't be counted there as well.
func TestWeightAfterTheLastFight(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck(), Belt: []CardID{"hook"}, Baggage: []CardID{Ration}}, someEnemies(0))
	r := SingleFight(f)
	before := r.Weight()
	mustApply(t, r.Fight, Command{Kind: UseBelt, Target: 1})
	if r.winFight(); r.Outcome != Won || r.Weight() != before {
		t.Errorf("%s, carrying %d, want %d", r.Outcome, r.Weight(), before)
	}
}

// The page warns you before it's too late to clear a Strain, so it has to be right.
func TestExhaustionWarnings(t *testing.T) {
	for _, tc := range []struct {
		strains, more, exhaustion int
		exhausts, kills           bool
	}{
		{4, 0, 0, false, false},
		{4, 1, 0, true, false},
		{5, 0, 3, true, false},
		{4, 0, 4, false, false},
		{4, 1, 4, true, true},
	} {
		f, _ := NewFight(1, Setup{Health: 1, MaxHealth: 50, Deck: StartingDeck(), Lasting: []Lasting{{Aura: Exhausted, Stacks: tc.exhaustion}}}, someEnemies(0))
		f.Discard = made(slices.Repeat([]CardID{Strain}, tc.strains)...)
		if exhausts, kills := SingleFight(f).WouldExhaust(tc.more); exhausts != tc.exhausts || kills != tc.kills {
			t.Errorf("%+v: warned %t and %t", tc, exhausts, kills)
		}
	}
}
