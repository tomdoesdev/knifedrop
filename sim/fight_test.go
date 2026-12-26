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
	cards  []Card // every one there should be, apart from items
	items  int    // how many of those there should be
	pushed int
}

func newSameFight(t *testing.T, seed uint64) *sameFight {
	t.Helper()
	n := int(seed)
	setup := Setup{Health: StartingHealth, MaxHealth: StartingHealth, Talents: someTalents(n),
		Added: []CardID{"strain", "strain"}, Belt: everyItem}
	enemies := someEnemies(n / 4)
	a, _ := NewFight(seed, setup, enemies)
	b, _ := NewFight(seed, setup, enemies)
	cards := a.everyCard()
	for i := 1; i < len(cards); i++ {
		if cards[i].Num == cards[i-1].Num {
			t.Fatalf("seed %d: %v and %v have the same number", seed, cards[i-1], cards[i])
		}
	}
	return &sameFight{t: t, seed: seed, a: a, b: b, cards: cards, items: len(everyItem)}
}

// everyCard is every card in the fight, wherever it's got to. Items are never among
// them.
func (f *Fight) everyCard() []Card {
	all := slices.Concat(f.Hand, f.Draw, f.Discard, f.Graveyard)
	slices.SortFunc(all, func(a, b Card) int { return a.Num - b.Num })
	for i := range all {
		all[i] = all[i].afterHolding()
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
	if a.using.ID != "" || a.bonus != nil || a.source != (source{}) || a.cause != "" {
		s.t.Fatalf("seed %d: %v is still happening: +%v, from %+v, %q", s.seed, a.using, a.bonus, a.source, a.cause)
	}
	if a.Exertion < 0 || a.Health > a.MaxHealth() {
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
		case CardAdded, CardGiven, Overexerted, CardEarned:
			s.cards = append(s.cards, e.Card) // which has the highest number so far
		}
	}
	s.items -= countWhere(events, func(e Event) bool { return e.Kind == ItemUsed && e.Amount == 0 })
	if len(s.a.Belt) != s.items {
		s.t.Fatalf("seed %d: the belt has %v, want %d items", s.seed, s.a.Belt, s.items)
	}
	if got := s.a.everyCard(); !slices.Equal(got, s.cards) {
		s.t.Fatalf("seed %d: cards are %v, want %v", s.seed, got, s.cards)
	}
}

// Any negative card has to cost what it says, not just the ones we have now.
func TestClearingCosts(t *testing.T) {
	withContent(t, `card { id = "curse", name = "Curse", clear = { cards = 2 }, text = "?" }
		card { id = "chain", name = "Chain", clear = { attacks = 2 }, text = "?" }`)
	for _, tc := range []struct {
		card    CardID
		discard []int
		want    string
	}{
		{"curse", nil, "clearing a Curse means discarding 2 other cards"},
		{"curse", []int{1}, "discarding 2 other cards"},
		{"curse", []int{1, 3}, ""},
		{"chain", nil, "clearing a Chain means discarding 2 attacks"},
		{"chain", []int{1}, "discarding 2 attacks"},
		{"chain", []int{1, 3}, "discarding 2 attacks"},
		{"chain", []int{1, 2}, ""},
	} {
		f := skeletonFight(1)
		f.Hand = made(tc.card, "punch", "punch", "brace")
		err := f.Check(Command{Kind: ClearCard, Discard: tc.discard})
		if !says(err, tc.want) {
			t.Errorf("clearing %s with %v: got %v, want %q", tc.card, tc.discard, err, tc.want)
		}
		if mustApply(t, f, Command{Kind: EndTurn}); f.Hand[0].ID != tc.card {
			t.Errorf("want to be stuck with the %s after your turn ends, but you hold %v", tc.card, f.Hand)
		}
	}
}

func TestIllegalCommandsChangeNothing(t *testing.T) {
	f := skeletonFight(1)
	f.Hand = made("punch", "fumble")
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
		{"nothing on the belt", f, Command{Kind: UseBelt, Index: 0}, ErrNoItem},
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

// The game shows this before you use an item.
func TestItemsCostNoExertion(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: StartingDeck()}, lineUp([]EnemyID{"skeleton", "skeleton", "archer"}))
	f.Exertion = BarSize - 1
	knife, punch := made("knife")[0], made("punch")[0]
	if got := f.Cost(knife); got != 0 || f.WouldOverexert(knife) {
		t.Errorf("a knife costs %d", got)
	}
	if got := f.Cost(punch); got != 2 || !f.WouldOverexert(punch) {
		t.Errorf("a Punch costs %d, want 2, and to overexert you", got)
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
	round, held := f.Round, len(f.Hand)
	mustApply(t, f, c)
	switch {
	case f.Outcome != Ongoing, played && len(f.Hand) >= held: // it drew something, which could let you breathe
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
// sure of. It can't know who a killing blow leaves standing.
func (f *Fight) nextBarAfter(c Command) (bar int, played bool) {
	if c.Kind != PlayCard {
		return f.NextBar(), false
	}
	card := f.Hand[c.Index]
	played = c.Way != Absorb && !f.WouldOverexert(card)
	return f.NextBarAfter(card, c.Target), played
}

// What you're told you'd dodge is what you dodge, and it never overexerts you.
func TestIfYouDodge(t *testing.T) {
	dodged, worn := 0, 0
	for seed := range uint64(300) {
		choose, f := rand.New(rand.NewPCG(seed, 3)), aStriker(seed)
		for n := 0; n < 100 && f.Outcome == Ongoing; n++ {
			some, out := checkIfYouDodge(t, seed, f, pickOne(choose, f.Legal()))
			dodged += some
			worn += out
		}
	}
	if dodged < 200 || worn < 20 {
		t.Errorf("only checked %d turns with something to dodge, and %d that took all the breath you had", dodged, worn)
	}
}

func aStriker(seed uint64) *Fight {
	n := int(seed)
	f, _ := NewFight(seed, Setup{Adventurer: Adventurers()[n%2].ID, Health: StartingHealth, MaxHealth: StartingHealth, Talents: []TalentID{BareHands, "striker"}}, someEnemies(n))
	return f
}

// checkIfYouDodge does something. If that ends your turn, it returns 1 if you dodged
// anything, and 1 if that took all the breath you had.
func checkIfYouDodge(t *testing.T, seed uint64, f *Fight, c Command) (dodged, worn int) {
	t.Helper()
	want, room := f.IfYouDodge(), f.Limit()-1-f.Exertion
	events := mustApply(t, f, c)
	if c.Kind != EndTurn {
		return 0, 0
	}
	got := dodgedIn(events)
	if got != want || got.Cost > max(0, room) {
		t.Fatalf("seed %d, round %d: dodged %+v with room for %d, but was told %+v", seed, f.Round, got, room, want)
	}
	if slices.ContainsFunc(events, func(e Event) bool { return e.Kind == Overexerted }) {
		t.Fatalf("seed %d, round %d: ending your turn overexerted you", seed, f.Round)
	}
	if got.Cost == 0 {
		return 0, 0
	}
	if got.Cost == room {
		return 1, 1
	}
	return 1, 0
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

// checkIfYouDo is the same for anything else that ends your turn. It leaves out what you draw,
// so it only might be wrong if that could catch you.
func checkIfYouDo(t *testing.T, seed uint64, c Command, told Aftermath, before, now *Fight) {
	t.Helper()
	catches := func(card Card) bool { return card.Kind().Catches() }
	if slices.ContainsFunc(before.Draw, catches) || slices.ContainsFunc(before.Discard, catches) {
		return
	}
	lost := 0
	if now.Round > before.Round || now.Outcome == Lost {
		lost = max(0, before.Health-now.Health)
	}
	if told.Loses != lost || told.Dies != (now.Outcome == Lost) {
		t.Fatalf("seed %d, round %d, %+v: lost %d (%s), but was told %+v", seed, before.Round, c, lost, now.Outcome, told)
	}
}

// checkIfYouStop does something. If that ends your turn, it returns the health you
// lost, and 1 if it killed you.
func checkIfYouStop(t *testing.T, seed uint64, f *Fight, c Command) (lost, killed int) {
	t.Helper()
	lost, dies := f.IfYouStop()
	then, before := f.IfYouDo(c), f.Copy(0)
	mustApply(t, f, c)
	checkIfYouDo(t, seed, c, then, before, f)
	health := before.Health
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

// What you're told would get through is what the attacks do to you, if you live through them.
func TestWhatGetsThrough(t *testing.T) {
	hurt := 0
	for seed := range uint64(300) {
		choose, f := rand.New(rand.NewPCG(seed, 4)), aStriker(seed)
		for n := 0; n < 100 && f.Outcome == Ongoing; n++ {
			hurt += checkGetsThrough(t, seed, f, pickOne(choose, f.Legal()))
		}
	}
	if hurt < 100 {
		t.Errorf("only checked %d turns where something got through", hurt)
	}
}

// checkGetsThrough does something. If that ends your turn, it returns 1 if you were hurt.
func checkGetsThrough(t *testing.T, seed uint64, f *Fight, c Command) int {
	t.Helper()
	want := f.Coming()[0]
	got := hurtIn(mustApply(t, f, c))
	if c.Kind != EndTurn {
		return 0
	}
	if got > want || f.Outcome != Lost && got != want {
		t.Fatalf("seed %d, round %d: %d got through, but was told %d", seed, f.Round, got, want)
	}
	return min(got, 1)
}
