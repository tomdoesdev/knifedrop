package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// onScreen is the same game in a window of another size.
func (c controls) onScreen(t *testing.T, w, h int) controls {
	t.Helper()
	c.w, c.h = float64(w), float64(h)
	c.screen = ebiten.NewImage(w, h)
	c.frame(t, input{})
	return c
}

// edges are the first and last places you can see.
func (c controls) edges() (top, bottom float64) { return -c.spare(), high + c.spare() }

func TestOnlyATallWindowHasSpareRoom(t *testing.T) {
	for _, tc := range []struct{ w, h, want float64 }{{1920, 1080, 0}, {2560, 1080, 0}, {1920, 1200, 60}, {960, 600, 60}, {1440, 1080, 180}} {
		a := ui{w: tc.w, h: tc.h}
		check.ErrorIf(t, a.spare() != tc.want, "%v by %v has %v spare, not %v", tc.w, tc.h, a.spare(), tc.want)
	}
}

// Everything's as far from the edge as it is on a screen with no spare room, and it still works there.
func TestATallScreenIsUsed(t *testing.T) {
	c := visiting(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}, Memories: 3}, "debug_market")
	menu, gear := *c.ptr.named("menu"), *c.ptr.named("gear")
	c = c.onScreen(t, 1920, 1200)
	top, bottom := c.edges()
	check.ErrorIf(t, c.ptr.named("menu").y-top != menu.y, "the menu isn't at the top: %+v", c.ptr.named("menu"))
	check.ErrorIf(t, bottom-c.ptr.named("gear").y != high-gear.y, "your equipment isn't at the bottom: %+v", c.ptr.named("gear"))
	c.click(t, "menu")
	_, settings := c.top().(*settingsPanel)
	check.FatalIf(t, !settings, "clicking the menu opened %T", c.top())
	c.now += panelFade
	c.frame(t, input{})
	c.frame(t, input{x: 20, y: top + 1, pressed: true})
	c.frame(t, input{x: 20, y: top + 1, released: true})
	check.ErrorIf(t, c.top() != nil, "clicking above the stage didn't close the menu")
	c.click(t, "go")
	c.finish(t)
	check.ErrorIf(t, c.where() != "map", "leaving went to %q", c.where())
}

// The cards in your hand are moved in a different way from everything else along the bottom.
func TestYourHandIsAtTheBottomOfATallScreen(t *testing.T) {
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_block", "debug_block"}})
	c.commitFight(t)
	c.settle(t)
	card, end := *c.ptr.named(cardZone(0)), *c.ptr.named("end")
	c = c.onScreen(t, 1920, 1200)
	_, bottom := c.edges()
	for _, was := range []zone{card, end} {
		now := c.ptr.named(was.id)
		check.ErrorIf(t, bottom-now.y != high-was.y, "%s was at %v, and it's at %v", was.id, was.y, now.y)
	}
	block := c.view.Block
	c.click(t, cardZone(0))
	c.settle(t)
	check.ErrorIf(t, c.view.Block <= block, "clicking the card gave you no block")
}

// The map spreads out to use the room, but nothing goes under the bar or behind the buttons.
func TestTheMapSpreadsOut(t *testing.T) {
	const under, over = 160.0, 850.0 // where the first and last can be with no spare room
	m := player.Map{Stops: []player.Stop{{Column: 0}, {Column: 1, Lane: 0}, {Column: 1, Lane: 1}, {Column: 1, Lane: 2}, {Column: 1, Lane: 3}}}
	for _, spare := range []float64{0, 60, 180} {
		g := layoutChart(m, spare)
		_, first := g.at(m, 1)
		_, last := g.at(m, 4)
		check.ErrorIf(t, first != under-spare || last != over+spare, "with %v spare, it goes from %v to %v", spare, first, last)
	}
}
