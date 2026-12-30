package main

import (
	"fmt"

	"knifedrop/player"
	"knifedrop/sim"
)

// The strip along the top is every grid on this level, in order, and what each one ends with. So you
// know what you're getting ready for, even though you can't see the cards.
const stripLeft, stripWide, stripTop, stripTall = 290.0, 1156.0, 82.0, 62.0

func whichGrid(r *player.Row) string { return fmt.Sprintf("Grid %d of %d", r.Round, len(r.Grids)) }

// gridEnd is one thing at the end of a grid.
type gridEnd struct{ sign, name, text string }

// gridEnds is what's at the end of a grid. The last one also has the way out of the level.
func gridEnds(g player.Grid) []gridEnd {
	var all []gridEnd
	for _, c := range g.Ends {
		all = append(all, gridEnd{cardSign(c.ID, c.Kind), c.Name, c.Text})
	}
	switch g.Out {
	case "Keeper":
		all = append(all, gridEnd{sim.SignThreat, g.Out, "You fight the Keeper. Win to get out"})
	case "Stairs":
		all = append(all, gridEnd{sim.SignGoingDown, g.Out, "The way down to the next level"})
	}
	return all
}

func (a *stairScene) level(p pen) {
	r := a.view.Row
	w := stripWide / float64(len(r.Grids))
	for i := range r.Grids {
		a.gridCell(p, r, i, stripLeft+w*float64(i), w)
	}
}

func (a *stairScene) gridCell(p pen, r *player.Row, i int, x, w float64) {
	y, ends := stripTop-a.spare(), gridEnds(r.Grids[i])
	here := i+1 == r.Round
	q := p.faded(pick(i+1 < r.Round, .4, 1))
	q.notched(x+3, y, w-6, stripTall, 12, pick(here, lamp, slate))
	q.notched(x+6, y+3, w-12, stripTall-6, 10, ink)
	q.write(bold, 30, x+32, y+stripTall/2, pick(here, lamp, bone), middle, fmt.Sprint(i+1))
	room := (w - 64) / float64(max(1, len(ends)))
	for j, end := range ends {
		at := x + 54 + room*float64(j)
		if room < 110 { // only the symbols fit
			q.symbol(end.sign, at+room/2, y+stripTall/2, 34, bone)
			continue
		}
		q.symbol(end.sign, at+20, y+stripTall/2, 34, bone)
		q.fitted(label, 24, at+46, y+stripTall/2, room-50, bone, left, end.name)
	}
	a.zone(zone{id: fmt.Sprintf("grid%d", i+1), x: x, y: y, w: w, h: stripTall, tip: func() *tip { return aboutGrid(i, ends) }})
}

func aboutGrid(i int, ends []gridEnd) *tip {
	t := says(fmt.Sprintf("Grid %d", i+1))
	t.line(len(ends) == 0, "Nothing extra at the end of this one")
	for _, end := range ends {
		t.line(true, end.name+". "+sentence(end.text))
	}
	return t
}
