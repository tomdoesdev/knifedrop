package main

import (
	"fmt"
	"knifedrop/engine"
	"strings"
)

func (a *screens) planMarker(p pen, x, y float64, e engine.Enemy) {
	if e.Damage > 0 {
		a.intent(p, x, y, e.Damage, "damage")
		return
	}
	p.notched(x-82, y-31, 164, 62, 11, slate)
	p.fitted(label, 25, x, y, 150, cream, middle, e.Intent)
	if e.GuardRank > 0 {
		p.fitted(label, 20, x, y+51, 180, aqua, middle, fmt.Sprintf("Rank %d · %d%%", e.GuardRank, e.PlannedProtection))
	}
}

// Match an active protector to the actor it really guards. If its target
// died this round there is no line to draw, even if its rank is reused.
func (a *screens) links(p pen, foes []engine.Enemy, projected engine.Forecast) {
	for i, e := range foes {
		target, source := a.people[e.Guarding], a.people[e.ID]
		if e.Guarding == 0 || target == nil || source == nil {
			continue
		}
		x, to := source.x, target.x
		y := 382. + float64(i%2)*38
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

func planLabel(e engine.Enemy) string {
	effect := engine.Intent(e)
	if e.Damage > 0 {
		effect += fmt.Sprintf(" · %d damage", e.Damage)
	}
	return effect + pick(e.Due == 1, " · this turn", fmt.Sprintf(" · in %d turns", e.Due))
}
func permissions(e engine.Enemy) string {
	var lines []string
	if e.Preventable {
		lines = append(lines, "Interruptible")
	}
	if e.Removable {
		lines = append(lines, "Guard can be dispelled")
	}
	if e.Releases {
		lines = append(lines, "Break ends guard")
	}
	return strings.Join(lines, " · ")
}
