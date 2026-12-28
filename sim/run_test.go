package sim

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

func TestRandomRuns(t *testing.T) {
	outcomes, saw := map[Outcome]int{}, map[EventKind]int{}
	for seed := range uint64(200) {
		same := newSameRun(t, seed, saw)
		same.play(rand.New(rand.NewPCG(seed, 1)))
		outcomes[same.a.Outcome]++
	}
	check.ErrorIf(t, outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0, "want every run finished, with some won and some lost: %v", outcomes)
	for _, kind := range []EventKind{Rested, SlotGained, ImbueSlotGained, MemoriesSpent, CardStarred, CardForgotten, FragmentsOffered, RolledAgain, FragmentFound, NewClass, StillStrained, BecameExhausted, StrainRested, CardFound, AbilityUsed, ItemUsed, ItemFound, MemoriesGained, CardPlaced, StrikeLanded, PlacedActed, PlacedMoved, CardAbsorbed} {
		check.ErrorIf(t, saw[kind] == 0, "event %d never happened", kind)
	}
}

// sameRun is sameFight for a whole run.
type sameRun struct {
	t      *testing.T
	seed   uint64
	a, b   *Run
	threat int // as it was before
	saw    map[EventKind]int
}

func newSameRun(t *testing.T, seed uint64, saw map[EventKind]int) *sameRun {
	cat := testCatalog()
	setup := anyRun(int(seed))
	a, _ := cat.NewRun(seed, setup)
	b, _ := cat.NewRun(seed, setup)
	return &sameRun{t: t, seed: seed, a: a, b: b, saw: saw, threat: a.Threat}
}

func (s *sameRun) play(choose *rand.Rand) {
	s.t.Helper()
	for range 5000 {
		if s.a.Outcome != Ongoing {
			return
		}
		c := s.a.anything(choose)
		s.count(s.apply(c))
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

// count remembers what's happened.
func (s *sameRun) count(events []Event) {
	for _, e := range events {
		s.saw[e.Kind]++
	}
}

func (s *sameRun) check() {
	s.t.Helper()
	a := s.a
	if a.Threat < s.threat {
		s.t.Fatalf("seed %d, after fight %d: threat dropped from %d to %d", s.seed, a.Number, s.threat, a.Threat)
	}
	s.threat = a.Threat
	if a.Health > a.MaxHealth() || a.Health < 0 || a.Between() && a.Strains() >= ExhaustedAt || a.Outcome == Ongoing && a.MaxHealth() <= 0 {
		s.t.Fatalf("seed %d: impossible numbers: %+v", s.seed, a)
	}
}

// How you play one fight mustn't change the shuffles in the next.
func TestFightsDontDependOnTheLastOne(t *testing.T) {
	var hands [][]Card
	var first []Card
	for wait := range 3 {
		r := testCatalog().twoFights(7, Setup{Health: StartingHealth, Deck: testDeck()})
		first = slices.Clone(r.Fight.Hand)
		for range wait {
			r.Fight.pass(t)
		}
		r.winFight()
		mustDo(t, r, Command{Kind: WalkOn}) // rest
		mustDo(t, r, Command{Kind: WalkOn})
		hands = append(hands, r.Fight.Hand)
	}
	check.ErrorIf(t, slices.Equal(first, hands[0]), "the first and second fights are shuffled the same way")
	check.ErrorIf(t, !slices.Equal(hands[0], hands[1]) || !slices.Equal(hands[1], hands[2]), "the second fight started differently: %v", hands)
}

// The game warns you before you overexert once too often, so it has to be right.
func TestExhaustionWarnings(t *testing.T) {
	for _, tc := range []struct {
		strains, more, exhaustion int
		exhausts, kills           bool
	}{
		{4, 0, 0, false, false},
		{4, 1, 0, true, false},
		{5, 0, 3, true, false},
		{9, 0, 3, true, false},
		{9, 1, 3, true, true},
		{4, 0, 4, false, false},
		{4, 1, 4, true, true},
	} {
		f, _ := testCatalog().NewFight(1, Setup{Health: 1, MaxHealth: 50, Deck: testDeck(), Lasting: []Lasting{{Aura: Exhausted, Stacks: tc.exhaustion}}}, someEnemies(0))
		f.Discard = made(slices.Repeat([]CardID{Strain}, tc.strains)...)
		if exhausts, kills := SingleFight(f).WouldExhaust(tc.more); exhausts != tc.exhausts || kills != tc.kills {
			t.Errorf("%+v: warned %t and %t", tc, exhausts, kills)
		}
	}
}
