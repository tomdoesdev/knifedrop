package main

import (
	"fmt"
	"math"

	"knifedrop/engine"
)

// Match an active protector to the actor it really guards. If its target
// died this round there is no line to draw, even if its rank is reused.
func (a *screens) links(p pen, foes []engine.Enemy, projected engine.Forecast) {
	for i, e := range foes {
		target, source := a.people[e.Guarding], a.people[e.ID]
		if e.Guarding == 0 || target == nil || source == nil {
			continue
		}
		x, to := source.x, target.x
		// Offset long links to keep neighbouring captions apart.
		y := 259 + a.clockDrop() + pick(math.Abs(x-to) > 215, 36., 0.)
		tone, caption := aqua, fmt.Sprintf("Guard %d%% %s", e.Protection, pick(x < to, "→", "←"))
		if projected.Released[i] == e.ID {
			tone, caption = candle, "Guard ends"
		}
		p.box(min(x, to), y, max(x, to)-min(x, to), 3, tone)
		p.diamond(to, y, 8, tone)
		p.notched((x+to)/2-72, y-17, 144, 34, 8, ink)
		p.fitted(label, 21, (x+to)/2, y, 134, tone, middle, caption)
	}
}
