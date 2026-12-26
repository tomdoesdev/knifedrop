package main

import (
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/session"
	"knifedrop/sim"
)

// controls drives the normal Update and Draw loop with scripted input so clicks
// use the zones the player actually sees, including their stacking order.
type controls struct {
	*app
	screen *ebiten.Image
}

func newControls(t *testing.T, bringing headless.Bringing) controls {
	t.Helper()
	a := newTestApp(t)
	s, err := session.New(a.dir, headless.RunSetup{
		Seed: 1, Bringing: bringing, Delve: headless.DelveSetup{ID: "crown", Row: []string{"rats[rat]"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	a.enter(s)
	t.Cleanup(func() {
		if err := a.close(); err != nil {
			t.Error(err)
		}
	})
	a.w, a.h = wide, high
	a.script = &script{manual: true}
	return controls{a, ebiten.NewImage(wide, high)}
}

// frame keeps press and release on separate updates so the screen can change between them.
func (c controls) frame(t *testing.T, in input) {
	t.Helper()
	c.script.queue = append(c.script.queue, in)
	if err := c.Update(); err != nil {
		t.Fatal(err)
	}
	c.Draw(c.screen)
	if c.trouble != "" {
		t.Fatal(c.trouble)
	}
}

// button finds the centre of a visible control and checks whether it accepts clicks.
func (c controls) button(t *testing.T, id string, enabled bool) (float64, float64) {
	t.Helper()
	z := c.ptr.named(id)
	if z == nil || (z.do != nil) != enabled {
		t.Fatalf("expected control %q with enabled=%t, got %+v", id, enabled, z)
	}
	return z.x + z.w/2, z.y + z.h/2
}

func (c controls) click(t *testing.T, id string) {
	t.Helper()
	x, y := c.button(t, id, true)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.frame(t, input{x: x, y: y, released: true})
}

// Opening another tree must turn its previews into choices without replacing
// the first keystone or spending a second currency.
func TestSecondTreeKeystone(t *testing.T) {
	c := newControls(t, headless.Bringing{Trees: []sim.TreeID{"brawler"}, Keepsakes: 1, Memories: 2})
	c.frame(t, input{})
	c.click(t, "keystone0")
	c.click(t, "go")
	c.finish(t)
	c.frame(t, input{})
	c.click(t, "talents")
	c.click(t, "tabshaman")
	c.button(t, "couldtotem", false)
	c.click(t, "open")
	c.finish(t)
	c.frame(t, input{})
	r := c.session.Run
	if r.Keepsakes != 0 || !slices.Contains(r.Trees, "shaman") {
		t.Fatal("opening Shaman should spend the keepsake")
	}
	c.click(t, "couldtotem")
	c.finish(t)
	c.frame(t, input{})
	if r.Keystone() != "striker" || !slices.Contains(r.Talents, "totem") || r.Memories != 2 {
		t.Fatalf("got talents %v and %d memories", r.Talents, r.Memories)
	}
	c.button(t, "keystone", false)
}

// endingTurn leaves an enemy animation playing over a disabled End Turn button.
func endingTurn(t *testing.T) controls {
	t.Helper()
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"punch"}})
	c.do(sim.Command{Kind: sim.WalkOn})
	c.finish(t)
	c.frame(t, input{})
	c.click(t, "end")
	c.button(t, "end", false)
	return c
}

// The release lands on the same zone ID, but now it belongs to the next turn.
func TestSkipDoesNotEndNextTurn(t *testing.T) {
	c := endingTurn(t)
	round := c.session.Run.Fight.Round
	x, y := c.button(t, "end", false)
	c.frame(t, input{x: x, y: y, pressed: true})
	c.button(t, "end", true)
	c.frame(t, input{x: x, y: y, released: true})
	if got := c.session.Run.Fight.Round; got != round {
		t.Fatalf("releasing the skip advanced round %d to %d", round, got)
	}
	c.click(t, "end")
	if c.session.Run.Fight.Round != round+1 {
		t.Fatal("a fresh click should end the turn")
	}
}

// Moving after a skip over a card must not pick up its replacement for a drop.
func TestSkipDoesNotDragNextHand(t *testing.T) {
	c := endingTurn(t)
	x, y := c.button(t, cardZone(0), true)
	c.frame(t, input{x: x, y: y, pressed: true})
	x, y = c.button(t, rankID(0), true)
	c.frame(t, input{x: x, y: y})
	if c.ptr.dragging || c.holding() {
		t.Fatal("moving the skip gesture picked up a card from the next turn")
	}
	c.frame(t, input{x: x, y: y, released: true})
	if c.next != nil {
		t.Fatal("dropping the skip gesture played a card")
	}
}

// A gameplay shortcut during playback must not act on the unseen turn.
func TestKeyboardDuringPlayback(t *testing.T) {
	c := endingTurn(t)
	round := c.session.Run.Fight.Round
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	if c.session.Run.Fight.Round != round || c.next == nil {
		t.Fatal("E should leave playback and the next turn alone")
	}
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeySpace}})
	c.button(t, "end", true)
	c.frame(t, input{keys: []ebiten.Key{ebiten.KeyE}})
	if c.session.Run.Fight.Round != round+1 {
		t.Fatal("E should end the turn after skipping")
	}
}

// Resetting puts back a card you've moved, whether you click or press R. Then there's nothing
// left to reset.
func TestResettingTheBoard(t *testing.T) {
	c := newControls(t, headless.Bringing{Talents: []sim.TalentID{"striker"}})
	c.frame(t, input{})
	c.button(t, "reset", false)
	for _, reset := range []func(){
		func() { c.click(t, "reset") },
		func() { c.frame(t, input{keys: []ebiten.Key{ebiten.KeyR}}) },
	} {
		c.click(t, "place0")
		c.click(t, "place4")
		c.finish(t)
		c.frame(t, input{})
		if row := c.view.Row.Places; row[0].Card != nil || row[4].Card == nil {
			t.Fatal("the rats should have moved")
		}
		reset()
		c.finish(t)
		c.frame(t, input{})
		if row := c.view.Row.Places; row[0].Card == nil || row[4].Card != nil {
			t.Fatal("the rats should be back where they started")
		}
		c.button(t, "reset", false)
	}
}

// Opening, choosing and cancelling a replacement must not spend a memory.
// Only confirmation commits the named copy to the new talent.
func TestTalentExchange(t *testing.T) {
	c := newControls(t, headless.Bringing{Talents: []sim.TalentID{sim.BareHands, "striker", "monk"}, Memories: 3})
	c.frame(t, input{})
	c.click(t, "talents")
	c.click(t, "talenttoe_to_toe")
	c.click(t, "trade1")
	c.click(t, "cancelTrade")
	r := c.session.Run
	if r.Memories != 3 || r.Cards[0].ID != "flurry_of_blows" {
		t.Fatal("cancel changed the run")
	}
	c.click(t, "talenttoe_to_toe")
	c.click(t, "trade1")
	c.click(t, "confirmTrade")
	c.finish(t)
	if r.Memories != 0 || r.Cards[0].ID != "dazing_headbutt" || r.Cards[1].ID != "flurry_of_blows" {
		t.Fatalf("wrong exchange: %v, %d memories", r.Cards, r.Memories)
	}
}
