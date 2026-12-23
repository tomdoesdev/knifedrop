package sim

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// weakRun can be won by playing at random, so every part of a run gets reached.
func weakRun(n int) RunSetup {
	who := Adventurers()[n%len(Adventurers())]
	s := RunSetup{
		Adventurer: who.ID, Gear: Outfit(Weapons()[n/2%2], Offhands()[n/4%2]), Satchel: StartingSatchel,
		Belt: who.Belt, Baggage: StartingRations, IdolAfter: 2, Health: StartingHealth, Attention: n % 60, Fatigue: n % ExhaustedAt,
	}
	for _, e := range Encounters() {
		enemies := slices.Clone(e.Enemies)
		for i := range enemies {
			enemies[i].Health = 1 + n%5
		}
		s.Fights = append(s.Fights, enemies)
	}
	return s
}

func TestRandomRuns(t *testing.T) {
	outcomes, saw := map[Outcome]int{}, map[EventKind]int{}
	for seed := range uint64(500) {
		choose := rand.New(rand.NewPCG(seed, 1))
		setup := weakRun(int(seed))
		a, _ := NewRun(seed, setup)
		b, _ := NewRun(seed, setup)
		carried := len(setup.Satchel) + len(setup.Belt) + len(setup.Baggage)
		for range 5000 {
			if a.Outcome != Ongoing {
				break
			}
			legal := a.Legal()
			c := legal[choose.IntN(len(legal))]
			graveyard := a.Fight.Graveyard
			events, err := a.Apply(c)
			if err != nil {
				t.Fatalf("seed %d: %+v: %v", seed, c, err)
			}
			if again, _ := b.Apply(c); !reflect.DeepEqual(events, again) {
				t.Fatalf("seed %d: %v then %v", seed, events, again)
			}
			for _, e := range events {
				saw[e.Kind]++
				if e.Kind == ItemFound || e.Kind == IdolTaken {
					carried++
				}
			}
			// Only items you use up and rations you eat ever leave your pack.
			for _, id := range a.Fight.Graveyard[min(len(graveyard), len(a.Fight.Graveyard)):] {
				if id.Kind().Item() {
					carried--
				}
			}
			if c.Kind == EatToHeal || c.Kind == EatForFatigue {
				carried--
			}
			if got := len(a.Pack) + len(a.Belt) + len(a.Baggage); a.Between() && got != carried {
				t.Fatalf("seed %d, after fight %d: carrying %d things, want %d", seed, a.Number, got, carried)
			}
			if a.Health > a.MaxHealth() || a.Health < 0 || a.Fatigue < 0 || a.Fatigue >= ExhaustedAt || a.Outcome == Ongoing && a.MaxHealth() <= 0 {
				t.Fatalf("seed %d: impossible numbers: %+v", seed, a)
			}
		}
		outcomes[a.Outcome]++
	}
	if outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0 {
		t.Errorf("want every run finished, with some won and some lost: %v", outcomes)
	}
	for _, kind := range []EventKind{Rested, FatigueGained, StartedTired, BecameExhausted, FatigueCleared, Ambushed, IdolTaken, AbilityUsed, ItemTaken} {
		if saw[kind] == 0 {
			t.Errorf("event %d never happened", kind)
		}
	}
}

// How you play one fight mustn't change the shuffles in the next.
func TestFightsDontDependOnTheLastOne(t *testing.T) {
	var hands [][]Card
	for wait := range 3 {
		r, _ := NewRun(7, RunSetup{Setup: Setup{Health: StartingHealth, Deck: StartingDeck()}, Fights: [][]Enemy{Encounters()[0].Enemies, Encounters()[1].Enemies}})
		for range wait {
			r.Apply(Command{Kind: EndTurn})
		}
		for i := range r.Fight.Enemies {
			r.Fight.Enemies[i].Health = 1
		}
		for r.Fight.Outcome == Ongoing {
			r.Fight.damage(r.Fight.Enemies[0].At, 1)
			if len(r.Fight.Enemies) == 0 {
				r.Fight.finish(Won)
			}
		}
		if _, err := r.Apply(Command{Kind: NextFight}); err != nil {
			t.Fatal(err)
		}
		hands = append(hands, r.Fight.Hand)
	}
	first, _ := NewRun(7, RunSetup{Setup: Setup{Health: StartingHealth, Deck: StartingDeck()}, Fights: [][]Enemy{Encounters()[1].Enemies}})
	if slices.Equal(first.Fight.Hand, hands[0]) {
		t.Error("the first and second fights are shuffled the same way")
	}
	if !slices.Equal(hands[0], hands[1]) || !slices.Equal(hands[1], hands[2]) {
		t.Errorf("the second fight started differently: %v", hands)
	}
}

// Once a fight gives your things back, they mustn't be counted there as well.
func TestWeightAfterTheLastFight(t *testing.T) {
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 50, Deck: StartingDeck(), Belt: []CardID{"hook"}, Baggage: []CardID{Idol}}, Fights: [][]Enemy{Encounters()[0].Enemies}})
	before := r.Weight()
	mustApply(t, r.Fight, Command{Kind: UseBelt, Target: Square{0, 2}})
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = 1
	}
	for len(r.Fight.Enemies) > 0 {
		r.Fight.damage(r.Fight.Enemies[0].At, 1)
	}
	r.Fight.settle()
	if r.catchUp(); r.Outcome != Won || r.Weight() != before {
		t.Errorf("%s, carrying %d, want %d", r.Outcome, r.Weight(), before)
	}
}

// Each stack has an even chance of becoming Fatigue, up to two a fight.
func TestFatigueOdds(t *testing.T) {
	const tries = 4000
	for _, tc := range []struct {
		stacks int
		want   [3]float64 // the chance of 0, 1, and 2 Fatigue
	}{
		{0, [3]float64{1, 0, 0}},
		{1, [3]float64{.5, .5, 0}},
		{2, [3]float64{.25, .5, .25}},
		{3, [3]float64{.125, .375, .5}},
	} {
		var got [3]int
		for seed := range uint64(tries) {
			f := skeletonFight(seed)
			f.SetAura(You, Overexertion, tc.stacks)
			r := SingleFight(f)
			r.tire()
			got[r.Fatigue]++
		}
		for n, want := range tc.want {
			if share := float64(got[n]) / tries; share < want-.03 || share > want+.03 {
				t.Errorf("%d stacks gave %d Fatigue %.2f of the time, want about %.2f", tc.stacks, n, share, want)
			}
		}
	}
}

// The page warns you before you overexert yourself, so it has to be right.
func TestExhaustionWarnings(t *testing.T) {
	for _, tc := range []struct {
		fatigue, exhaustion int
		exhaust, die        bool
	}{
		{2, 0, false, false},
		{3, 0, true, false},
		{4, 3, true, false},
		{2, 4, false, false},
		{3, 4, true, true},
	} {
		r, _ := NewRun(1, RunSetup{Fights: [][]Enemy{Encounters()[0].Enemies}, Setup: Setup{Health: 1, Deck: StartingDeck(),
			Fatigue: tc.fatigue, Lasting: []Lasting{{Aura: Exhausted, Stacks: tc.exhaustion}}}})
		if r.CouldExhaust() != tc.exhaust || r.CouldDieExhausted() != tc.die {
			t.Errorf("%d Fatigue and %d Exhaustion: warned %t and %t", tc.fatigue, tc.exhaustion, r.CouldExhaust(), r.CouldDieExhausted())
		}
	}
}
