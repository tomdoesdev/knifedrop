package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

// However much there is to say, all of it has to be on the screen.
func TestTipsFitOnTheScreen(t *testing.T) {
	a := newTestApp(t)
	for _, n := range []int{0, 1, 5, 14, 30, 90} {
		l := a.kit.layTip(longTip(n), zone{})
		shown := 0
		for _, column := range l.columns {
			shown += len(column)
		}
		check.ErrorIf(t, shown != n, "%d rows: %d are shown", n, shown)
		l.checkRoom(t, n)
	}
}

func longTip(rows int) *tip {
	about := says("Someone")
	for i := range rows {
		about.rows = append(about.rows, tipRow{signs: sim.Signs{{Means: "debug", Coin: true, N: i}}, name: fmt.Sprint("Status ", i),
			lasts: strings.Repeat("until something happens ", i%3), text: strings.Repeat("something it does ", 1+i%7)})
	}
	return about
}

// checkRoom tries it beside things at each side of the screen, and in the middle.
func (l laidTip) checkRoom(t *testing.T, rows int) {
	t.Helper()
	for _, z := range []zone{{x: 120, y: 500, w: 220, h: 300}, {x: 900, y: 130, w: 210, h: 660}, {x: 1700, y: 1000, w: 200, h: 60}} {
		x, y := l.beside(z)
		if x < 0 || y < 0 || x+l.wide*l.size > wide || y+l.tall*l.size > high {
			t.Errorf("%d rows: it's %.0f by %.0f at %.0f, %.0f", rows, l.wide*l.size, l.tall*l.size, x, y)
		}
	}
}

// The coins under someone are no use if they're too small to make out. They also have to keep off
// the dot that marks a rank, because that shows where a card gets its bonus.
func TestCoinsStayBigEnough(t *testing.T) {
	a := newTestApp(t)
	for n := range 15 {
		a.kit.checkCoins(t, n, 0)
		a.kit.checkCoins(t, n, dotRoom)
	}
}

func (k *kit) checkCoins(t *testing.T, n int, gap float64) {
	t.Helper()
	const room, smallest = 206.0, 17
	line := make(sim.Signs, n)
	for i := range line {
		line[i] = sim.Sign{Means: "debug", Coin: true, N: i + 1}
	}
	groups, size := k.layCoins(line, 27, room, gap)
	var shown sim.Signs
	for _, g := range groups {
		shown = append(shown, g.line...)
		g.checkPlace(t, k.signsWidth(g.line, size), room, gap)
	}
	check.ErrorIf(t, size < smallest || !slices.Equal(shown, line), "%d coins are %.0f big, and %d are shown", n, size, len(shown))
}

func (g coinGroup) checkPlace(t *testing.T, w, room, gap float64) {
	t.Helper()
	from := g.x - w*float64(g.from)/2
	to := from + w
	covers := gap > 0 && g.y < coinsAt && from < gap/2-.01 && to > .01-gap/2
	check.ErrorIf(t, max(-from, to) > room/2+.01 || covers, "%d coins, with a gap of %.0f, go from %.0f to %.0f", len(g.line), gap, from, to)
}

// What everyone's about to do matters most, so a tip about one of them can't cover any of it. It keeps off
// their health too, unless there's far too much to say.
func TestTipsKeepOffPlans(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	for _, size := range [][2]int{{1920, 1080}, {1920, 1200}, {1440, 1080}, {2560, 1080}} {
		c = c.onScreen(t, size[0], size[1])
		for _, e := range c.view.Enemies {
			c.keepsOffPlans(t, *c.ptr.named(rankID(e.At)), 3)
		}
		c.keepsOffPlans(t, *c.ptr.named("you"), 5) // there's more to say about you, because of your items
	}
}

// keepsOffPlans tries longer and longer tips. Up to that many rows, they have to keep off health as well.
func (c controls) keepsOffPlans(t *testing.T, z zone, most int) {
	t.Helper()
	for _, rows := range []int{0, 1, 3, 5, 9, 30} {
		l := c.kit.layTip(longTip(rows), z)
		x, y := l.beside(z)
		check.ErrorIf(t, x < 0 || x+l.wide*l.size > wide, "a tip with %d rows is %.0f wide", rows, l.wide*l.size)
		end := y + l.tall*l.size
		check.ErrorIf(t, y < c.lowest(t)+c.lowered(), "at %v by %v, a tip with %d rows starts at %.0f, over a plan", c.w, c.h, rows, y)
		check.ErrorIf(t, end > tipEnd+.01 || rows <= most && end > floor+c.lowered(), "at %v by %v, a tip with %d rows ends at %.0f", c.w, c.h, rows, end)
	}
}

// You can have a lot of equipment, and a few conditions as well. Your tip still has to keep off everyone's
// health, and your cards.
func TestYourTipHasRoomForEquipment(t *testing.T) {
	c := newBoard(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}}, twoRats)
	c.commitFight(t)
	c.settle(t)
	about := says("You", "What you're always good at", "What you'd lose")
	for i := range 8 {
		about.rows = append(about.rows, tipRow{signs: sim.Signs{{Means: "debug", Coin: true}}, name: fmt.Sprint("Item ", i), text: "When something happens, it does something else to someone else"})
		z := *c.ptr.named("you")
		l := c.kit.layTip(about, z)
		_, y := l.beside(z)
		_, end := z.space()
		check.ErrorIf(t, y+l.tall*l.size > end+.01, "with %d things on you, your tip ends at %.0f, not %.0f", i+1, y+l.tall*l.size, end)
	}
}

// lowest is the bottom of the lowest plan, wherever it's drawn now.
func (c controls) lowest(t *testing.T) float64 {
	t.Helper()
	low := 0.0
	for _, e := range c.view.Enemies {
		check.FatalIf(t, len(e.Signs) == 0, "%s isn't doing anything", e.ID)
		low = max(low, c.signsAt[e.Num]+c.combat().planEnds(e)-c.rungY(e.Lands))
	}
	return low
}
