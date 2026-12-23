package sim

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

// A client can only animate what the events tell it. This one watches nothing
// else, and has to end up knowing exactly where everyone is and how hurt.
func TestEventsAreEnoughToFollowAFight(t *testing.T) {
	type seen struct {
		at     Square
		health int
	}
	alike := 0
	for seed := range uint64(300) {
		choose := rand.New(rand.NewPCG(seed, 4))
		n := int(seed)
		enemies := slices.Clone(Encounters()[n%8].Enemies)
		enemies = append(enemies, NewEnemy("skeleton", Square{2, 1}), NewEnemy("drummer", Square{2, 2}))
		f, _ := NewFight(seed, Setup{Adventurer: Adventurers()[n%2].ID, Health: 50, MaxHealth: 50, Gear: Outfit(Weapons()[n%2], Offhands()[n/2%2]),
			Pack: append(slices.Clone(StartingPack), "water_flask", "fused_bomb"), Belt: Adventurers()[n%2].Belt}, enemies)
		client, cards := map[Subject]seen{}, map[int]CardID{}
		for _, e := range f.Enemies {
			client[e.Subject()] = seen{e.At, e.Health}
		}
		for f.Outcome == Ongoing {
			legal := f.Legal()
			for _, e := range mustApply(t, f, legal[choose.IntN(len(legal))]) {
				who, known := client[e.Who]
				switch e.Kind {
				case EnemyHurt:
					who.health -= e.Amount
				case AuraHurt:
					if e.Who == You {
						continue
					}
					who.health -= e.Amount
				case EnemyHealed:
					who.health += e.Amount
				case EnemyJoined: // as healthy as they come
					who, known = seen{e.Target, NewEnemy("skeleton", e.Target).Health}, true
				case EnemyMoved, EnemyPushed, EnemyDragged:
					who.at = e.Target
				case EnemyDied:
					delete(client, e.Who)
					continue
				case EnemyLostTurn, EnemyWaited, EnemyPrepared, PlayerAttacked:
				case CardPlayed, CardCleared, PlayedAgain, CardAdded, ItemUsed, ItemTaken, ItemApplied, ItemDropped:
					if was, ok := cards[e.Card.Num]; e.Card.Num == 0 || ok && was != e.Card.ID {
						t.Fatalf("seed %d: %v is about card %+v, which was %q", seed, e, e.Card, was)
					}
					cards[e.Card.Num] = e.Card.ID
					continue
				default:
					continue
				}
				if !known {
					t.Fatalf("seed %d: %v (%+v) is about nobody", seed, e, e)
				}
				client[e.Who] = who
			}
			if len(client) != len(f.Enemies) {
				t.Fatalf("seed %d: the client sees %v, but there are %v", seed, client, f.Enemies)
			}
			for i, e := range f.Enemies {
				if client[e.Subject()] != (seen{e.At, e.Health}) {
					t.Fatalf("seed %d: the client sees %v, but it's really %+v", seed, client[e.Subject()], e)
				}
				if slices.ContainsFunc(f.Enemies[:i], func(o Enemy) bool { return o.ID == e.ID }) {
					alike++
				}
			}
		}
	}
	if alike < 1000 {
		t.Errorf("only %d chances to mix up two of the same enemy", alike)
	}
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
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Gear: []GearKind{odd}, Deck: []CardID{"slash"}}, Encounters()[0].Enemies)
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
	r, _ := NewRun(1, weakRun(0))
	f := r.Fight
	for _, from := range []string{"a", "b"} { // two sources, but one aura
		f.source = source{name: from, enemy: 1}
		f.giveAura(You, "hexed", 1)
	}
	f.giveAura(You, "bleeding", 1)
	f.source = source{}
	win := func() []Event {
		for i := range r.Fight.Enemies {
			r.Fight.Enemies[i].Health = 1
		}
		for len(r.Fight.Enemies) > 0 {
			r.Fight.damage(r.Fight.Enemies[0].At, 1)
		}
		r.Fight.settle()
		r.catchUp()
		return r.takeEvents()
	}
	win()
	if !r.Between() || !r.Has("exposed") || r.Has("bleeding") || len(r.Auras()) != 1 {
		t.Fatalf("after the fight you have %v, want only the hex", r.Auras())
	}
	if _, err := r.Apply(Command{Kind: NextFight}); err != nil {
		t.Fatal(err)
	}
	if r.Fight.Stacks(You, "hexed") != 1 || r.Fight.extra(You, DamageTaken) != 1 || r.Lasting != nil {
		t.Errorf("in the next fight you have %v", r.Auras())
	}
	win()
	r.Health = 10
	events, err := r.Apply(Command{Kind: Eat, Item: Ration})
	if err != nil {
		t.Fatal(err)
	}
	ended := 0
	for _, e := range events {
		if e.Kind == AuraEnded && e.String() == "You are no longer hexed." {
			ended++
		}
	}
	if ended != 1 || r.Has("exposed") {
		t.Errorf("resting said it ended %d times, and you have %v", ended, r.Auras())
	}
	// What you carry works outside a fight too, with nothing to keep in step.
	r.Baggage = append(r.Baggage, r.newCard("seers_gem"))
	if !r.Has("true_sight") {
		t.Error("the gem doesn't work between fights")
	}
	r.Baggage, r.Pack = nil, append(r.Pack, r.newCard("seers_gem"))
	if !r.Has("true_sight") {
		t.Error("the gem doesn't work from your pack")
	}
}

func TestSomeAurasOutlastARest(t *testing.T) {
	withContent(t, `aura { id = "x", name = "X", ends = "run", text = "?", on_turn = "damage" }`)
	setup := weakRun(0)
	r, _ := NewRun(1, setup)
	r.Fight.giveAura(You, "x", 1)
	r.Fight.giveAura(You, "hexed", 1)
	r.Fight.Enemies = nil
	r.Fight.settle()
	r.catchUp()
	r.Health = 10
	if _, err := r.Apply(Command{Kind: Eat, Item: Ration}); err != nil {
		t.Fatal(err)
	}
	if on := r.Auras(); len(on) != 1 || on[0].ID != "x" {
		t.Errorf("after resting you have %v, want only x", on)
	}
}

// Whoever doesn't fit has to wait, rather than stopping the game.
func TestAmbushesOnAFullGrid(t *testing.T) {
	setup := weakRun(0)
	setup.Attention = 75
	var crowd []Enemy
	for i := range 7 {
		crowd = append(crowd, NewEnemy("archer", Square{i % 3, i / 3}))
	}
	setup.Fights[0] = crowd
	r, _ := NewRun(1, setup)
	if len(r.Fight.Enemies) != 9 || r.Ambush != 2 || r.NextAmbush() != 1 {
		t.Errorf("%d enemies, %d of them an ambush, and %d still to come; want 9, 2, and 1", len(r.Fight.Enemies), r.Ambush, r.NextAmbush())
	}
}
