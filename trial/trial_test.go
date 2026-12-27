package trial

import (
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"knifedrop/budget"
	"knifedrop/sim"
)

// ready is the real prices and fights.
func ready(t *testing.T) (*budget.Prices, []budget.Fight) {
	t.Helper()
	if err := sim.Load(os.DirFS("../assets/content"), os.DirFS("../scenarios/content")); err != nil {
		t.Fatal(err)
	}
	p, err := budget.Read(os.DirFS(".."), budget.File)
	if err != nil {
		t.Fatal(err)
	}
	d, err := budget.ReadDecks(os.DirFS(".."), budget.DecksFile)
	if err != nil {
		t.Fatal(err)
	}
	return p, d.Fights
}

func deckOf(good, bad sim.CardID, goods, bads int) budget.Deck {
	return budget.Deck{Name: "Test", Adventurer: "debug_marta", Cards: slices.Concat(slices.Repeat([]sim.CardID{good}, goods), slices.Repeat([]sim.CardID{bad}, bads))}
}

func play(t *testing.T, d budget.Deck, fights []budget.Fight, p *budget.Prices) *Result {
	t.Helper()
	r, err := Play(d, fights, p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// A deck with weak cards in it has to do worse, or the fights aren't telling you anything.
func TestWorseDecksLoseMore(t *testing.T) {
	p, fights := ready(t)
	good, bad := play(t, deckOf("debug_hit", "debug_big_block", 6, 4), fights, p), play(t, deckOf("debug_three_hits", "debug_block", 6, 4), fights, p)
	if d := good.Against(bad); d.Saves < 5 || !d.Sure {
		t.Errorf("sound cards should save a lot of health, and not %+v", d)
	}
	if d := bad.Against(good); d.Saves > -5 || !d.Sure {
		t.Errorf("the other way round, it should lose a lot: %+v", d)
	}
	if d := good.Against(good); d.Saves != 0 || d.Sure {
		t.Errorf("a deck is no better than itself: %+v", d)
	}
}

func TestSameDeckSameResult(t *testing.T) {
	p, fights := ready(t)
	d := deckOf("debug_hit", "debug_big_block", 6, 4)
	a := play(t, d, fights[:1], p)
	if b := play(t, d, fights[:1], p); !reflect.DeepEqual(a, b) {
		t.Errorf("got %+v and then %+v", a, b)
	}
	if len(a.Fights) != 1 || a.Lost != a.Fights[0].Lost || a.Turns < 1 {
		t.Errorf("1 group of enemies is all of them: %+v", a)
	}
}

// Some cards only help later, so the player has to see that they're worth something now.
func TestItPlaysCardsThatHelpLater(t *testing.T) {
	p, _ := ready(t)
	ogre := []budget.Fight{{Name: "Ogre", Enemies: []budget.Foe{{ID: "debug_ogre", Rank: 1}}}}
	f := start(1, deckOf("debug_strike", "debug_strike", 3, 3), ogre[0])
	if c := (player{p, rand.New(rand.NewPCG(1, 1))}).choose(f); c.Kind != sim.PlayCard {
		t.Errorf("it lands next turn, but it chose to %v", c.Kind)
	}
}

// Every deck you could start with has to be playable from start to finish.
func TestEveryStartingDeck(t *testing.T) {
	p, fights := ready(t)
	for _, who := range sim.Adventurers() {
		for _, keystone := range who.Tree.Kind().Keystones {
			talents := []sim.TalentID{sim.BareHands, keystone}
			d := budget.Deck{Name: string(keystone), Adventurer: who.ID, Talents: talents, Cards: sim.Setup{Talents: talents}.Dealt()}
			r := play(t, d, fights, p)
			t.Logf("%-12s lost %5.1f, won %3.0f%%, %4.1f turns", keystone, r.Lost, r.Wins, r.Turns)
		}
	}
}
