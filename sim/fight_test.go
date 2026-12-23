package sim

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func TestRandomFights(t *testing.T) {
	outcomes := map[Outcome]int{}
	cleared, overexerted, pushed := 0, 0, 0
	for seed := range uint64(500) {
		same := newSameFight(t, seed)
		same.play(rand.New(rand.NewPCG(seed, 1)))
		outcomes[same.a.Outcome]++
		cleared += len(same.a.Graveyard)
		overexerted += same.a.Strains()
		pushed += same.pushed
	}
	if outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0 {
		t.Errorf("want every fight finished, with some won and some lost: %v", outcomes)
	}
	if cleared == 0 || overexerted == 0 || pushed == 0 {
		t.Errorf("want some clearing, overexerting, and pushing: %d, %d, %d", cleared, overexerted, pushed)
	}
}

// sameFight is one fight played twice, checking everything that always has to be
// true.
type sameFight struct {
	t      *testing.T
	seed   uint64
	a, b   *Fight
	cards  []Card // every one there should be
	pushed int
}

func newSameFight(t *testing.T, seed uint64) *sameFight {
	t.Helper()
	n := int(seed)
	gear := Outfit(Weapons()[n%2], Offhands()[n/2%2])
	setup := Setup{Health: StartingHealth, MaxHealth: StartingHealth, Gear: gear,
		Pack: append(slices.Clone(StartingPack), "healing_flask"), Belt: Adventurers()[0].Belt, Baggage: slices.Repeat([]CardID{Ration}, 12)}
	enemies := someEnemies(n / 4)
	a, _ := NewFight(seed, setup, enemies)
	b, _ := NewFight(seed, setup, enemies)
	cards := a.everyCard()
	for i := 1; i < len(cards); i++ {
		if cards[i].Num == cards[i-1].Num {
			t.Fatalf("seed %d: %v and %v have the same number", seed, cards[i-1], cards[i])
		}
	}
	return &sameFight{t: t, seed: seed, a: a, b: b, cards: cards}
}

// everyCard is every card in the fight, wherever it's got to.
func (f *Fight) everyCard() []Card {
	all := slices.Concat(f.Hand, f.Aside, f.Draw, f.Discard, f.Graveyard, f.Bag, f.Belt, f.Baggage, f.Dropped)
	slices.SortFunc(all, func(a, b Card) int { return a.Num - b.Num })
	for i := range all {
		all[i].Spent = 0 // using something doesn't make it something else
	}
	return all
}

func (s *sameFight) play(choose *rand.Rand) {
	s.t.Helper()
	for range 1000 {
		if s.a.Outcome != Ongoing {
			return
		}
		c := pickOne(choose, s.a.Legal())
		events := mustApply(s.t, s.a, c)
		// The same seed and commands give the same fight.
		if again := mustApply(s.t, s.b, c); !reflect.DeepEqual(events, again) {
			s.t.Fatalf("seed %d: %v then %v", s.seed, events, again)
		}
		s.checkNumbers()
		s.checkRanks()
		s.checkCards(events)
	}
}

func (s *sameFight) checkNumbers() {
	s.t.Helper()
	a := s.a
	// Nothing is left over from the card that was just played.
	if a.using.ID != "" || a.bonus != 0 || a.source != (source{}) || a.cause != "" {
		s.t.Fatalf("seed %d: %v is still happening: +%d, from %+v, %q", s.seed, a.using, a.bonus, a.source, a.cause)
	}
	if a.Exertion < a.Blocked || a.Blocked < 0 || a.Health > a.MaxHealth() || a.OnShow > rummageFinds {
		s.t.Fatalf("seed %d: impossible numbers: %+v", s.seed, a)
	}
}

// checkRanks makes sure every enemy stands in the line, in a rank of its own.
func (s *sameFight) checkRanks() {
	s.t.Helper()
	taken := map[Rank]bool{}
	for _, e := range s.a.Enemies {
		if e.At < 0 || e.At >= Ranks || taken[e.At] {
			s.t.Fatalf("seed %d: enemies are in impossible ranks: %v", s.seed, s.a.Enemies)
		}
		taken[e.At] = true
	}
}

// checkCards makes sure cards never vanish, multiply, or turn into each other.
func (s *sameFight) checkCards(events []Event) {
	s.t.Helper()
	for _, e := range events {
		switch e.Kind {
		case EnemyPushed:
			s.pushed++
		case CardAdded, Overexerted:
			s.cards = append(s.cards, e.Card) // which has the highest number so far
		}
	}
	if got := s.a.everyCard(); !slices.Equal(got, s.cards) {
		s.t.Fatalf("seed %d: cards are %v, want %v", s.seed, got, s.cards)
	}
}

// Any negative card has to cost what it says, not just the ones we have now.
func TestClearingCosts(t *testing.T) {
	withContent(t, `card { id = "curse", name = "Curse", clear = { cards = 2 }, text = "?" }
		card { id = "chain", name = "Chain", clear = { attacks = 4 }, stuck = true, text = "?" }`)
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
		if !says(err, tc.want) {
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
		{"empty rank", f, Command{Kind: PlayCard, Target: 2}, ErrNoTarget},
		{"giving up one card twice", f, Command{Kind: ClearCard, Index: 1, Discard: []int{0, 0}}, ErrBadDiscard},
		{"clearing a card with itself", f, Command{Kind: ClearCard, Index: 1, Discard: []int{1}}, ErrBadDiscard},
		{"giving up a missing card", f, Command{Kind: ClearCard, Index: 1, Discard: []int{5}}, ErrNoCard},
		{"no such item", f, Command{Kind: TakeItem, Index: 0}, ErrNoItem},
		{"nothing on the belt", f, Command{Kind: UseBelt, Index: 0}, ErrNoItem},
		{"dropping what you don't have", f, Command{Kind: DropItem, Item: Ration}, ErrNoItem},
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
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck()}, lineUp([]EnemyID{"skeleton", "skeleton", "archer"}))
	f.Exertion = BarSize - 1
	archer := Rank(2)
	knife, slash := made("knife")[0], made("slash")[0]
	if got := f.Cost(knife, archer); got != 0 || f.WouldOverexert(knife, archer) {
		t.Errorf("a knife past two Skeletons costs %d", got)
	}
	if got := f.Cost(slash, archer); got != 3 {
		t.Errorf("a Slash past two Skeletons costs %d, want 3", got)
	}
}

// The bar you're shown for next turn is the one you get.
func TestNextBar(t *testing.T) {
	turns, cards := 0, 0
	for seed := range uint64(300) {
		choose, f := rand.New(rand.NewPCG(seed, 1)), anyFight(seed)
		for n := 0; n < 200 && f.Outcome == Ongoing; n++ {
			turn, card := checkNextBar(t, seed, f, pickOne(choose, f.Legal()))
			turns += turn
			cards += card
		}
	}
	if turns < 200 || cards < 200 {
		t.Errorf("only checked %d turns and %d cards", turns, cards)
	}
}

// checkNextBar does something, and counts what that let it check: a turn, a card,
// or neither.
func checkNextBar(t *testing.T, seed uint64, f *Fight, c Command) (turns, cards int) {
	t.Helper()
	want, played := f.nextBarAfter(c)
	round := f.Round
	mustApply(t, f, c)
	switch {
	case f.Outcome != Ongoing:
	case played:
		if got := f.NextBar(); got != want {
			t.Fatalf("seed %d: next turn's bar is %d after %+v, want %d", seed, got, c, want)
		}
		return 0, 1
	case c.Kind == EndTurn && f.Round == round+1:
		if f.Exertion != want {
			t.Fatalf("seed %d: the bar is at %d, want %d", seed, f.Exertion, want)
		}
		return 1, 0
	}
	return 0, 0
}

// nextBarAfter is what you'd be shown, and whether that's for a card it can be
// sure of. It can't know what Focus will draw, or who a killing blow leaves
// standing.
func (f *Fight) nextBarAfter(c Command) (bar int, played bool) {
	if c.Kind != PlayCard {
		return f.NextBar(), false
	}
	card := f.Hand[c.Index]
	played = !card.Kind().Item() && card.ID != "focus" && !f.WouldOverexert(card, c.Target)
	return f.NextBarAfter(card, c.Target), played
}

// What you're told you'd lose by stopping is what you lose.
func TestIfYouStop(t *testing.T) {
	hurt, killed := 0, 0
	for seed := range uint64(400) {
		choose, f := rand.New(rand.NewPCG(seed, 2)), anyFight(seed)
		for n := 0; n < 200 && f.Outcome == Ongoing; n++ {
			lost, dies := checkIfYouStop(t, seed, f, pickOne(choose, f.Legal()))
			hurt += min(lost, 1)
			killed += dies
		}
	}
	if hurt < 200 || killed < 20 {
		t.Errorf("only checked %d turns that hurt, and %d that killed", hurt, killed)
	}
}

// checkIfYouStop does something. If that ends your turn, it returns the health you
// lost, and 1 if it killed you.
func checkIfYouStop(t *testing.T, seed uint64, f *Fight, c Command) (lost, killed int) {
	t.Helper()
	lost, dies := f.IfYouStop()
	health := f.Health
	mustApply(t, f, c)
	if c.Kind != EndTurn {
		return 0, 0
	}
	if got := max(0, health-f.Health); got != lost || dies != (f.Outcome == Lost) {
		t.Fatalf("seed %d, round %d: lost %d (%s), but was told %d (dies: %v)", seed, f.Round, got, f.Outcome, lost, dies)
	}
	if dies {
		killed = 1
	}
	return lost, killed
}
