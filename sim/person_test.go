package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// A client can only animate what the events tell it. This one watches nothing
// else, and has to end up knowing exactly where everyone is and how hurt.
func TestEventsAreEnoughToFollowAFight(t *testing.T) {
	alike := 0
	for seed := range uint64(300) {
		alike += followFight(t, seed)
	}
	check.ErrorIf(t, alike < 1000, "only %d chances to mix up two of the same enemy", alike)
}

// followFight counts the chances there were to mix up two of the same enemy.
func followFight(t *testing.T, seed uint64) (alike int) {
	t.Helper()
	cat := testCatalog()
	choose := rand.New(rand.NewPCG(seed, 4))
	n := int(seed)
	enemies := lineUp(cat, append(slices.Clone(lineUps[n%len(lineUps)]), "debug_skeleton", "debug_drummer")) // so some have to wait
	f, _ := cat.NewFight(seed, Setup{Adventurer: cat.Adventurers()[n%2].ID, Health: 50, MaxHealth: 50, Deck: someCards(n), Lasting: someAuras(n),
		Equipped: testGear}, enemies)
	c := newClient(f)
	for f.Outcome == Ongoing {
		if err := c.watch(mustApply(t, f, pickOne(choose, f.Legal()))); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if err := c.compare(f); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if at, shared := sharedRank(f.Enemies); shared {
			t.Fatalf("seed %d: two enemies are both in %v: %+v", seed, at, f.Enemies)
		}
		alike += sameKind(f.Enemies)
	}
	return alike
}

// sharedRank finds a rank with two enemies in it, which there should never be.
func sharedRank(enemies []Enemy) (at Rank, shared bool) {
	for i, e := range enemies {
		if slices.ContainsFunc(enemies[:i], func(o Enemy) bool { return o.At == e.At }) {
			return e.At, true
		}
	}
	return 0, false
}

// sameKind counts the enemies that have another like them ahead in the list.
func sameKind(enemies []Enemy) int {
	n := 0
	for i, e := range enemies {
		if slices.ContainsFunc(enemies[:i], func(o Enemy) bool { return o.ID == e.ID }) {
			n++
		}
	}
	return n
}

// client is everything you could know from only watching events.
type client struct {
	enemies map[Subject]seen
	cards   map[int]CardID
}

type seen struct {
	at     Rank
	health int
}

func newClient(f *Fight) client {
	c := client{map[Subject]seen{}, map[int]CardID{}}
	for _, e := range f.Enemies {
		c.enemies[e.Subject()] = seen{e.At, e.Health}
	}
	return c
}

func (c client) watch(events []Event) error {
	for _, e := range events {
		if err := c.see(e); err != nil {
			return err
		}
	}
	return nil
}

func (c client) see(e Event) error {
	switch e.Kind {
	case AuraHurt:
		if e.Who == You {
			return nil
		}
		return c.seeEnemy(e)
	case EnemyHurt, EnemyHealed, EnemyJoined, EnemyMoved, EnemyPushed, EnemyDragged, EnemyLostTurn, EnemyWaited, EnemyPrepared, PlayerAttacked:
		return c.seeEnemy(e)
	case EnemyDied:
		delete(c.enemies, e.Who)
	case CardPlayed, CardCleared, PlayedAgain, CardAdded, ItemUsed, CardPlaced, CardAbsorbed:
		return c.seeCard(e)
	}
	return nil
}

// healthOf is how healthy someone is when they arrive, going by what they're called.
func healthOf(name string) int {
	for _, k := range testCatalog().enemies {
		if k.name == name {
			return k.health
		}
	}
	return 0
}

func (c client) seeEnemy(e Event) error {
	who, known := c.enemies[e.Who]
	switch e.Kind {
	case EnemyHurt, AuraHurt:
		who.health -= e.Amount
	case EnemyHealed:
		who.health += e.Amount
	case EnemyJoined:
		if !known { // as healthy as they come. Anyone else was waiting
			who.health = healthOf(e.Name)
		}
		who.at, known = e.Target, true
	case EnemyMoved, EnemyPushed, EnemyDragged:
		who.at = e.Target
	}
	if !known {
		return fmt.Errorf("%v (%+v) is about nobody", e, e)
	}
	c.enemies[e.Who] = who
	return nil
}

func (c client) seeCard(e Event) error {
	if was, ok := c.cards[e.Card.Num]; e.Card.Num == 0 || ok && was != e.Card.ID {
		return fmt.Errorf("%v is about card %+v, which was %q", e, e.Card, was)
	}
	c.cards[e.Card.Num] = e.Card.ID
	return nil
}

// compare checks what the client knows against the real fight.
func (c client) compare(f *Fight) error {
	if len(c.enemies) != len(f.Enemies) {
		return fmt.Errorf("the client sees %v, but there are %v", c.enemies, f.Enemies)
	}
	for _, e := range f.Enemies {
		if c.enemies[e.Subject()] != (seen{e.At, e.Health}) {
			return fmt.Errorf("the client sees %v, but it's really %+v", c.enemies[e.Subject()], e)
		}
	}
	return nil
}

func TestLastingAuras(t *testing.T) {
	r := testCatalog().twoFights(1, Setup{Health: 50, Deck: testDeck()})
	f := r.Fight
	for _, from := range []string{"a", "b"} { // two sources, and both of them last
		f.source = source{name: from, enemy: 1}
		f.giveAura(You, "vulnerability", 1, Term{Until: atRest})
	}
	f.giveAura(You, "bleeding", 1, Term{})
	f.source = source{}
	r.winFight()
	if on := r.Auras(); !r.Between() || len(on) != 1 || on[0].ID != "vulnerability" {
		t.Fatalf("after the fight you have %v, want only what lasts until you rest", on)
	}
	mustDo(t, r, Command{Kind: WalkOn}) // rest
	mustDo(t, r, Command{Kind: WalkOn})
	if r.Fight.Stacks(You, "vulnerability") != 2 || r.Fight.extra(You, DamageTaken) != 2 || r.Lasting != nil {
		t.Errorf("in the next fight you have %v", r.Auras())
	}
	r.winFight()
	r.Health = 10
	r.Delve.atCamp()
	events := mustDo(t, r, sleepHere)
	ended := countWhere(events, func(e Event) bool { return e.String() == "Your Vulnerability ends." })
	if ended != 1 || len(r.Auras()) != 0 {
		t.Errorf("resting said it ended %d times, and you have %v", ended, r.Auras())
	}
}

func TestSomeAurasOutlastARest(t *testing.T) {
	lib := withContent(t, `aura { id = "x", name = "X", ends = "run", text = "?", on_turn = { hurt(n) } }`)
	r := lib.twoFights(1, Setup{Health: 50, Deck: testDeck()})
	r.Fight.giveAura(You, "x", 1, Term{})
	r.Fight.giveAura(You, "vulnerability", 1, Term{Until: atRest})
	r.winFight()
	r.Delve.atCamp()
	if _, err := r.Apply(sleepHere); err != nil {
		t.Fatal(err)
	}
	if on := r.Auras(); len(on) != 1 || on[0].ID != "x" {
		t.Errorf("after resting you have %v, want only x", on)
	}
}

// You're dealt your class's deck, unless you say which cards you have. Its rule is yours either way.
func TestWhatYouStartWith(t *testing.T) {
	cat := testCatalog()
	s := Setup{Adventurer: "debug_marta", Health: 50, MaxHealth: 50, Class: "debug_always"}
	if got, want := s.Dealt(cat), s.Class.Kind(cat).Deck; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	s.Deck = []CardID{"debug_hit", "debug_hit", "debug_big_block"}
	if got := s.Dealt(cat); !slices.Equal(got, s.Deck) {
		t.Errorf("got %v, want only %v", got, s.Deck)
	}
	f, _ := cat.NewFight(1, s, []Enemy{cat.NewEnemy("debug_rat", 0)})
	if f.Block = 0; f.always()[1] != "debug_always" {
		t.Errorf("your class should still help you: %v", f.always())
	}
}
