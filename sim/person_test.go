package sim

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// A client can only animate what the events tell it. This one watches nothing
// else, and has to end up knowing exactly where everyone is and how hurt.
func TestEventsAreEnoughToFollowAFight(t *testing.T) {
	alike := 0
	for seed := range uint64(300) {
		alike += followFight(t, seed)
	}
	if alike < 1000 {
		t.Errorf("only %d chances to mix up two of the same enemy", alike)
	}
}

// followFight counts the chances there were to mix up two of the same enemy.
func followFight(t *testing.T, seed uint64) (alike int) {
	t.Helper()
	choose := rand.New(rand.NewPCG(seed, 4))
	n := int(seed)
	enemies := lineUp(append(slices.Clone(lineUps[n%len(lineUps)]), "skeleton", "drummer")) // so some have to wait
	f, _ := NewFight(seed, Setup{Adventurer: Adventurers()[n%2].ID, Health: 50, MaxHealth: 50, Gear: Outfit(Weapons()[n%2], Offhands()[n/2%2]),
		Pack: append(slices.Clone(StartingPack), "water_flask", "fused_bomb"), Belt: Adventurers()[n%2].Belt}, enemies)
	c := newClient(f)
	for f.Outcome == Ongoing {
		if err := c.watch(mustApply(t, f, pickOne(choose, f.Legal()))); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if err := c.compare(f); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		alike += sameKind(f.Enemies)
	}
	return alike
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
	case CardPlayed, CardCleared, PlayedAgain, CardAdded, ItemUsed, ItemTaken, ItemApplied, ItemDropped:
		return c.seeCard(e)
	}
	return nil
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
			who.health = NewEnemy("skeleton", 0).Health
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

// Changing your sword mustn't change every other sword like it.
func TestGearHasItsOwnCards(t *testing.T) {
	sword, _ := FindGear("rusty_sword")
	better := sword
	better.Cards = []CardID{"slash", "crush", "cleave"} // a new technique, and no Fumble
	mine := newPerson(Setup{MaxHealth: 50, Gear: []GearKind{better, sword}})
	ids := func(g Gear) (ids []CardID) {
		for _, c := range g.Cards {
			ids = append(ids, c.ID)
		}
		return ids
	}
	if got := ids(mine.Worn[0]); !slices.Equal(got, better.Cards) {
		t.Errorf("the better sword has %v", got)
	}
	if got := ids(mine.Worn[1]); !slices.Equal(got, sword.Cards) {
		t.Errorf("the ordinary sword has %v", got)
	}
	mine.Worn[0].Cards[0].ID = "smash"
	if again, _ := FindGear("rusty_sword"); again.Cards[0] != "slash" || mine.Worn[1].Cards[0].ID != "slash" {
		t.Error("changing one sword changed another")
	}
}

// Oil goes on a slot, so a card has to count as part of whatever it's on.
func TestACardWorksThroughTheGearItsOn(t *testing.T) {
	odd := GearKind{ID: "spiked_shield", Name: "Spiked shield", Slot: Offhand, Cards: []CardID{"slash", "fumble"}}
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Gear: []GearKind{odd}, Deck: []CardID{"slash"}}, someEnemies(0))
	f.Applied[Weapon] = "oil"
	got := map[Card]int{}
	for _, card := range slices.Concat(f.Hand, f.Draw) {
		got[card] = f.AttackBonus(card)
	}
	// The gear is number 1. The loose Slash goes where a Slash usually would.
	want := map[Card]int{{ID: "slash", Num: 2, Slot: Offhand}: 0, {ID: "fumble", Num: 3}: 0, {ID: "slash", Num: 4, Slot: Weapon}: 2}
	if !maps.Equal(got, want) {
		t.Errorf("oil on your weapon gives %v, want %v", got, want)
	}
}

func TestLastingAuras(t *testing.T) {
	r := twoFights(1, Setup{Health: 50, Deck: StartingDeck(), Baggage: StartingRations})
	f := r.Fight
	for _, from := range []string{"a", "b"} { // two sources, but one aura
		f.source = source{name: from, enemy: 1}
		f.giveAura(You, "hexed", 1)
	}
	f.giveAura(You, "bleeding", 1)
	f.source = source{}
	r.winFight()
	if on := r.Auras(); !r.Between() || len(on) != 1 || on[0].ID != "hexed" {
		t.Fatalf("after the fight you have %v, want only the hex", on)
	}
	mustDo(t, r, Command{Kind: WalkOn})
	if r.Fight.Stacks(You, "hexed") != 1 || r.Fight.extra(You, DamageTaken) != 1 || r.Lasting != nil {
		t.Errorf("in the next fight you have %v", r.Auras())
	}
	r.winFight()
	r.Health, r.Delve.Phase = 10, Resting
	events := mustDo(t, r, Command{Kind: Eat, Item: Ration})
	ended := countWhere(events, func(e Event) bool { return e.String() == "You are no longer hexed." })
	if ended != 1 || len(r.Auras()) != 0 {
		t.Errorf("resting said it ended %d times, and you have %v", ended, r.Auras())
	}
}

func TestSomeAurasOutlastARest(t *testing.T) {
	withContent(t, `aura { id = "x", name = "X", ends = "run", text = "?", on_turn = "damage" }`)
	r := twoFights(1, Setup{Health: 50, Deck: StartingDeck(), Baggage: StartingRations})
	r.Fight.giveAura(You, "x", 1)
	r.Fight.giveAura(You, "hexed", 1)
	r.winFight()
	r.Delve.Phase = Resting
	if _, err := r.Apply(Command{Kind: Eat, Item: Ration}); err != nil {
		t.Fatal(err)
	}
	if on := r.Auras(); len(on) != 1 || on[0].ID != "x" {
		t.Errorf("after resting you have %v, want only x", on)
	}
}
