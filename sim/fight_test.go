package sim

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"knifedrop/internal/check"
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
	check.ErrorIf(t, outcomes[Ongoing] > 0 || outcomes[Won] == 0 || outcomes[Lost] == 0, "want every fight finished, with some won and some lost: %v", outcomes)
	check.ErrorIf(t, cleared == 0 || overexerted == 0 || pushed == 0, "want some clearing, overexerting, and pushing: %d, %d, %d", cleared, overexerted, pushed)
}

// Both public forks detach player storage. A delayed preview can survive
// another command or an edit to the live deck, without learning draw order.
func TestFightForks(t *testing.T) {
	f := testCatalog().skeletonFight(1)
	bot, visible := f.Copy(1), f.Visible()
	check.FatalIf(t, len(visible.Draw) != len(f.Draw) || !slices.IsSortedFunc(visible.Draw, func(a, b Card) int { return a.Num - b.Num }), "visible fork must preserve the pile without its order")
	check.FatalIf(t, len(bot.Draw) != len(f.Draw), "bot fork lost its draw pile")
	card := f.Cards[0]
	f.Cards[0].Num++
	for _, g := range []*Fight{bot, visible} {
		check.ErrorIf(t, g.Cards[0] != card || len(g.log) != 0, "fork retained live player state or log")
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
	cat := testCatalog()
	n := int(seed)
	setup := Setup{Health: StartingHealth, MaxHealth: StartingHealth, Deck: someCards(n), Lasting: someAuras(n),
		Added: []CardID{"debug_well_rested", "debug_well_rested"}, Equipped: testGear}
	enemies := someEnemies(n / 4)
	a, _ := cat.NewFight(seed, setup, enemies)
	b, _ := cat.NewFight(seed, setup, enemies)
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
	all := slices.Concat(f.Hand, f.Draw, f.Discard, f.Graveyard, f.Equipped)
	slices.SortFunc(all, func(a, b Card) int { return a.Num - b.Num })
	for i := range all {
		all[i] = all[i].afterHolding()
		all[i].Spent = 0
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
			s.cards = append(s.cards, e.Card.afterHolding()) // which has the highest number so far
		}
	}
	if got := s.a.everyCard(); !slices.Equal(got, s.cards) {
		s.t.Fatalf("seed %d: cards are %v, want %v", s.seed, got, s.cards)
	}
}

// Any negative card has to cost what it says, not just the ones we have now.
func TestClearingCosts(t *testing.T) {
	lib := withContent(t, `card { id = "curse", name = "Curse", keywords = { "retain" }, clear = { cards = 2 }, text = "?" }
		card { id = "chain", name = "Chain", keywords = { "retain" }, clear = { attacks = 2 }, text = "?" }`)
	for _, tc := range []struct {
		card    CardID
		discard []int
		want    string
	}{
		{"curse", nil, "to clear a Curse, discard 2 other cards"},
		{"curse", []int{1}, "discard 2 other cards"},
		{"curse", []int{1, 3}, ""},
		{"chain", nil, "to clear a Chain, discard 2 attacks"},
		{"chain", []int{1}, "discard 2 attacks"},
		{"chain", []int{1, 3}, "discard 2 attacks"},
		{"chain", []int{1, 2}, ""},
	} {
		f := lib.skeletonFight(1)
		f.Hand = made(tc.card, "debug_hit", "debug_hit", "debug_block")
		pay := project(tc.discard, func(i int) int { return f.Hand[i].Num })
		err := f.Check(Command{Kind: ClearCard, Num: f.Hand[0].Num, Discard: pay})
		check.ErrorIf(t, !says(err, tc.want), "clearing %s with %v: got %v, want %q", tc.card, tc.discard, err, tc.want)
		if mustApply(t, f, Command{Kind: EndTurn}); f.Hand[0].ID != tc.card {
			t.Errorf("want to be stuck with the %s after your turn ends, but you hold %v", tc.card, f.Hand)
		}
	}
}

func TestIllegalCommandsChangeNothing(t *testing.T) {
	cat := testCatalog()
	f := cat.skeletonFight(1)
	f.Hand = made("debug_hit", "fumble")
	won := cat.skeletonFight(1)
	won.Outcome = Won
	for _, tc := range []struct {
		name string
		f    *Fight
		c    Command
		want error
	}{
		{"no such card", f, Command{Kind: PlayCard, Num: 99999}, ErrNoCard},
		{"negative number", f, Command{Kind: PlayCard, Num: -1}, ErrNoCard},
		{"unplayable", f, Command{Kind: PlayCard, Num: f.Hand[1].Num}, ErrUnplayable},
		{"empty rank", f, Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 2}, ErrNoTarget},
		{"giving up one card twice", f, Command{Kind: ClearCard, Num: f.Hand[1].Num, Discard: []int{f.Hand[0].Num, f.Hand[0].Num}}, ErrBadDiscard},
		{"clearing a card with itself", f, Command{Kind: ClearCard, Num: f.Hand[1].Num, Discard: []int{f.Hand[1].Num}}, ErrBadDiscard},
		{"giving up a missing card", f, Command{Kind: ClearCard, Num: f.Hand[1].Num, Discard: []int{5}}, ErrNoCard},
		{"nothing equipped", f, Command{Kind: Activate, Num: 1}, ErrNoItem},
		{"fight over", won, Command{Kind: EndTurn}, ErrFightOver},
	} {
		before, you := *tc.f, *tc.f.Person
		before.Person = &you
		before.Hand = slices.Clone(tc.f.Hand)
		before.Enemies = slices.Clone(tc.f.Enemies)
		events, err := tc.f.Apply(tc.c)
		check.ErrorIf(t, !errors.Is(err, tc.want) || events != nil, "%s: got %v, %v", tc.name, events, err)
		check.ErrorIf(t, !reflect.DeepEqual(before, *tc.f), "%s: the fight changed", tc.name)
	}
}

// The game shows this before you use an item.
func TestEquipmentIsFree(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: testDeck()}, lineUp(cat, []EnemyID{"debug_skeleton", "debug_skeleton", "debug_archer"}))
	f.Exertion = BarSize - 1
	shield, hit := made("debug_shield")[0], made("debug_hit")[0]
	if got := f.Cost(shield); got != 0 || f.WouldOverexert(shield) {
		t.Errorf("a shield costs %d", got)
	}
	if got := f.Cost(hit); got != 2 || !f.WouldOverexert(hit) {
		t.Errorf("a Punch costs %d, want 2, and to overexert you", got)
	}
}

// A legal command must be predictable before it is played.
func mustPredict(t *testing.T, f *Fight, c Command) Prediction {
	t.Helper()
	p, err := f.Predict(c)
	if err != nil {
		t.Fatal(err)
	}
	return p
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
	check.ErrorIf(t, turns < 200 || cards < 200, "only checked %d turns and %d cards", turns, cards)
}

// checkNextBar does something, and counts what that let it check: a turn, a card,
// or neither.
func checkNextBar(t *testing.T, seed uint64, f *Fight, c Command) (turns, cards int) {
	t.Helper()
	bar, want := f.PreviewTurn().NextBar, mustPredict(t, f, c).Then.Next
	round := f.Round
	mustApply(t, f, c)
	switch {
	case f.Outcome != Ongoing:
	case c.Kind == EndTurn && f.Round == round+1:
		check.FatalIf(t, f.Exertion != bar, "seed %d: the bar is at %d, want %d", seed, f.Exertion, bar)
		return 1, 0
	case c.Kind == PlayCard && f.Round == round && want != nil:
		got := f.PreviewTurn().next
		check.FatalIf(t, got == nil || *got != *want, "seed %d: next turn's bar is %+v after %+v, want %+v", seed, got, c, want)
		return 0, 1
	}
	return 0, 0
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
	check.ErrorIf(t, dodged < 200 || worn < 20, "only checked %d turns with something to dodge, and %d that took all the breath you had", dodged, worn)
}

func aStriker(seed uint64) *Fight {
	cat := testCatalog()
	n := int(seed)
	f, _ := cat.NewFight(seed, Setup{Adventurer: cat.Adventurers()[n%2].ID, Health: StartingHealth, MaxHealth: StartingHealth, Lasting: []Lasting{ForTheRun("debug_striker")},
		Deck: slices.Repeat([]CardID{"debug_hit", "debug_chain_hit", "debug_three_hits", "debug_block", "debug_blind", "debug_weave"}, 2)}, someEnemies(n))
	return f
}

// checkIfYouDodge does something. If that ends your turn, it returns 1 if you dodged
// anything, and 1 if that took all the breath you had.
func checkIfYouDodge(t *testing.T, seed uint64, f *Fight, c Command) (dodged, worn int) {
	t.Helper()
	want, room := f.PreviewTurn().Dodges, f.Limit()-1-f.Exertion
	events := mustApply(t, f, c)
	if c.Kind != EndTurn {
		return 0, 0
	}
	got := dodgedIn(events)
	check.FatalIf(t, got != want || got.Cost > max(0, room), "seed %d, round %d: dodged %+v with room for %d, but was told %+v", seed, f.Round, got, room, want)
	check.FatalIf(t, slices.ContainsFunc(events, func(e Event) bool { return e.Kind == Overexerted }), "seed %d, round %d: ending your turn overexerted you", seed, f.Round)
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
	check.ErrorIf(t, hurt < 200 || killed < 20, "only checked %d turns that hurt, and %d that killed", hurt, killed)
}

// Check the forecast against the action, including actions that end the turn.
func checkIfYouDo(t *testing.T, seed uint64, c Command, told Aftermath, before, now *Fight) {
	t.Helper()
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
	turn := f.PreviewTurn()
	lost, dies := turn.Loses, turn.Dies
	then, before := mustPredict(t, f, c).Then, f.Copy(0)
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
	check.ErrorIf(t, hurt < 100, "only checked %d turns where something got through", hurt)
}

// checkGetsThrough does something. If that ends your turn, it returns 1 if you were hurt.
func checkGetsThrough(t *testing.T, seed uint64, f *Fight, c Command) int {
	t.Helper()
	want := f.PreviewTurn().Coming[0]
	got := hurtIn(mustApply(t, f, c))
	if c.Kind != EndTurn {
		return 0
	}
	check.FatalIf(t, got > want || f.Outcome != Lost && got != want, "seed %d, round %d: %d got through, but was told %d", seed, f.Round, got, want)
	return min(got, 1)
}
