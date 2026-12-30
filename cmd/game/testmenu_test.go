package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// opensTests is pressing the key, wherever you are.
func opensTests(t *testing.T, a *app) controls {
	t.Helper()
	c := controls{a, ebiten.NewImage(wide, high)}
	a.in = input{keys: []ebiten.Key{ebiten.KeyBackquote}}
	a.press(false)
	a.in = input{}
	check.FatalIf(t, !a.testing() || a.session == nil, "the test menu didn't open: %T, %s", a.top(), a.trouble)
	c.Draw(c.screen)
	return c
}

func (c controls) presses(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		c.now++
		c.Draw(c.screen)
		z := c.ptr.named(id)
		check.FatalIf(t, z == nil || z.do == nil, "there's no %q to press on the %s page", id, c.debug.page)
		if z.do(); c.trouble != "" {
			t.Fatalf("%s: %s", id, c.trouble)
		}
	}
	c.now++
	c.Draw(c.screen)
}

func (c controls) types(words string) {
	c.in = input{typed: []rune(words)}
	c.press(false)
	c.in = input{}
}

// You can build someone from nothing, and none of it touches your real run.
func TestBuildingACharacterInTheTestMenu(t *testing.T) {
	a := newTestApp(t)
	c := opensTests(t, a)
	defer func() {
		if err := a.close(); err != nil {
			t.Error(err)
		}
	}()
	c.presses(t, "page You", "be debug_pip", "empty", "max_health +10", "page Equipment")
	c.types("debug shield")
	c.presses(t, "test debug_shield", "page Cards", "stars 3")
	c.types("debug star hit")
	c.presses(t, "test debug_star_hit", "page Fragments", "page Effects", "page Your cards")
	i := slices.IndexFunc(a.session.Run.Cards, func(card sim.Card) bool { return card.ID == "debug_star_hit" })
	check.FatalIf(t, i < 0, "the card isn't in your deck")
	a.debug.about = a.session.Run.Cards[i].Num
	c.presses(t, "set 2")
	r := a.session.Run
	if got := r.Cards[i]; got.Stars() != 2 {
		t.Errorf("the card has %d stars", got.Stars())
	}
	if r.Adventurer != "debug_pip" || r.Toughness != sim.StartingHealth+10 || len(r.Cards) != 2 || len(r.Worn) != 1 {
		t.Errorf("you're %s, with %d health at most, %v and %d pieces on", r.Adventurer, r.Toughness, r.Cards, len(r.Worn))
	}
	check.ErrorIf(t, session.CanContinue(a.dir), "it saved a run you were only testing with")
}

func TestDealingAGridFromTheTestMenu(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"quiet_corner"}, Grids: []sim.Grid{{}, {}, {}}})
	c = opensTests(t, c.app)
	c.presses(t, "page Grid", "grid 3")
	c.finish(t)
	if at := c.session.Run.Delve.Round; at != 3 {
		t.Errorf("you're on grid %d", at)
	}
}

// Any place in the menu takes you straight there, and closes the menu so you can see it.
func TestGoingSomewhereFromTheTestMenu(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, headless.DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"quiet_corner"}})
	c = opensTests(t, c.app)
	c.debug.all, c.debug.allStars = player.Catalogue{Places: []player.RowCard{{ID: "debug_vault", Name: "Debug Vault", Kind: sim.Stopping}}}, c.debug.stars
	c.presses(t, "page Grid", "test debug_vault")
	c.finish(t)
	if at := c.session.Run.Delve.Visit; at == nil || at.Stop != "debug_vault" || c.top() != nil {
		t.Errorf("you're at %+v with %T open", at, c.top())
	}
}

// Nobody playing the real game can open it.
func TestTheShippedGameHasNoTestMenu(t *testing.T) {
	a := newTestApp(t)
	shipped = "yes"
	defer func() { shipped = "" }()
	a.in = input{keys: []ebiten.Key{ebiten.KeyBackquote}}
	if a.press(false); a.top() != nil || a.session != nil {
		t.Error("the test menu opened")
	}
}
