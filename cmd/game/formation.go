package main

import (
	"cmp"
	"fmt"
	"math"

	"knifedrop/engine"
)

// Spot is the middle of a place in the line of enemies, counting from 0. People
// stand there between attacks, and everything about them goes where they are.
func spot(i int) float64 { return 700 + 210*float64(i) }

// Route shows by an enemy's feet which rank it goes to: because of the play, and
// then by your next turn. It has the same signs as a move that pushes or pulls.
func (p pen) route(rank int, o engine.Outcome) {
	x := -20.
	if o.Ends > 0 {
		x = p.heads(x, cmp.Or(o.Moves, rank), o.Ends)
		p.symbol("end_turn", x-8, 0, 20, candle)
		x -= 26
	}
	if o.Moves > 0 {
		p.heads(x, rank, o.Moves)
	}
}

// Heads writes a rank and which way that is, and says where it starts.
func (p pen) heads(x float64, from, to int) float64 {
	p.write(bold, 21, x, 0, candle, right, fmt.Sprint(to))
	p.symbol(pick(to > from, "push", "drag"), x-25, 0, 20, candle)
	return x - 37
}

// Match an active protector to the actor it really guards. If its target
// died this round there is no line to draw, even if its rank is reused.
func (a *screens) links(p pen, foes []engine.Enemy, projected engine.Forecast) {
	for _, e := range foes {
		target, source := a.people[e.Guarding], a.people[e.ID]
		if e.Guarding == 0 || target == nil || source == nil {
			continue
		}
		x, to := source.x, target.x
		// Offset long links to keep neighbouring captions apart.
		y := 259 + a.clockDrop() + pick(math.Abs(x-to) > 215, 36., 0.)
		tone, caption := aqua, fmt.Sprintf("Guard %d%% %s", e.Protection, pick(x < to, "→", "←"))
		if projected.Foe(e.ID).Releases {
			tone, caption = candle, "Guard ends"
		}
		p.box(min(x, to), y, max(x, to)-min(x, to), 3, tone)
		p.diamond(to, y, 8, tone)
		p.notched((x+to)/2-72, y-17, 144, 34, 8, ink)
		p.fitted(label, 21, (x+to)/2, y, 134, tone, middle, caption)
	}
}
