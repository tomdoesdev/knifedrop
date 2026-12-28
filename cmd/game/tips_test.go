package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// However much there is to say, all of it has to be on the screen.
func TestTipsFitOnTheScreen(t *testing.T) {
	a := newTestApp(t)
	for _, n := range []int{0, 1, 5, 14, 30, 90} {
		l := a.kit.layTip(longTip(n))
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
