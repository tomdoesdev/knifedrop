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
		same := newSameRun(t, seed, saw)
		same.play(rand.New(rand.NewPCG(seed, 1)))
		outcomes[same.a.Outcome]++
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

// sameRun is sameFight for a whole run.
type sameRun struct {
	t       *testing.T
	seed    uint64
	a, b    *Run
	carried int // how many things you should have
	saw     map[EventKind]int
}

func newSameRun(t *testing.T, seed uint64, saw map[EventKind]int) *sameRun {
	setup := anyRun(int(seed))
	a, _ := NewRun(seed, setup)
	b, _ := NewRun(seed, setup)
	return &sameRun{t: t, seed: seed, a: a, b: b, saw: saw, carried: len(setup.Pack) + len(setup.Belt) + len(setup.Baggage)}
}

func (s *sameRun) play(choose *rand.Rand) {
	s.t.Helper()
	for range 5000 {
		if s.a.Outcome != Ongoing {
			return
		}
		c := s.a.anything(choose)
		graveyard := len(s.a.Fight.Graveyard)
		s.carry(c, s.apply(c), graveyard)
		s.check()
	}
}

func (s *sameRun) apply(c Command) []Event {
	s.t.Helper()
	events, err := s.a.applyWeakly(c, int(s.seed))
	if err != nil {
		s.t.Fatalf("seed %d: %+v: %v", s.seed, c, err)
	}
	if again, _ := s.b.applyWeakly(c, int(s.seed)); !reflect.DeepEqual(events, again) {
		s.t.Fatalf("seed %d: %v then %v", s.seed, events, again)
	}
	return events
}

// carry works out how much you should have now. Only items you use up and rations
// you eat ever leave your pack.
func (s *sameRun) carry(c Command, events []Event, graveyard int) {
	for _, e := range events {
		s.saw[e.Kind]++
	}
	s.carried += countWhere(events, func(e Event) bool { return e.Kind == ItemFound })
	gone := s.a.Fight.Graveyard
	s.carried -= countWhere(gone[min(graveyard, len(gone)):], func(c Card) bool { return c.Kind().Item() })
	if c.Kind == Eat {
		s.carried--
	}
}

func (s *sameRun) check() {
	s.t.Helper()
	a := s.a
	if got := len(a.Pack) + len(a.Belt) + len(a.Baggage); a.Between() && got != s.carried {
		s.t.Fatalf("seed %d, after fight %d: carrying %d things, want %d", s.seed, a.Number, got, s.carried)
	}
	if a.Health > a.MaxHealth() || a.Health < 0 || a.Between() && a.Strains() >= ExhaustedAt || a.Outcome == Ongoing && a.MaxHealth() <= 0 {
		s.t.Fatalf("seed %d: impossible numbers: %+v", s.seed, a)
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
			mustDo(t, r, Command{Kind: EndTurn})
		}
		r.winFight()
		mustDo(t, r, Command{Kind: WalkOn})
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
