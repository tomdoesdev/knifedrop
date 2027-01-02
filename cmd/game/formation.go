package main

import (
	"cmp"
	"fmt"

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

// An active guard follows an actor, even when a new enemy takes its
// old place. Several defenders share one badge on the protected actor.
type guards []*engine.Enemy

func guardsFor(foes []engine.Enemy, id engine.ID) (sources guards) {
	for i := range foes {
		if foes[i].HP > 0 && foes[i].Guarding == id {
			sources = append(sources, &foes[i])
		}
	}
	return sources
}

// The badge only crosses out when the play removes all protection.
func (g guards) ends(f engine.Forecast) bool {
	for _, source := range g {
		if !f.Foe(source.ID).Releases {
			return false
		}
	}
	return len(g) > 0
}

func (g guards) explain(f engine.Forecast) fieldHover {
	h := fieldHover{title: "Guarded"}
	for _, source := range g {
		h.related = append(h.related, source.ID)
		text := fmt.Sprintf("%s · %d%% · %s", source.Name, source.Protection, engine.Count(source.GuardTurns, "turn"))
		if f.Foe(source.ID).Releases {
			text += " · ends"
		}
		h.lines = append(h.lines, detail{text, aqua})
	}
	if len(g) > 1 {
		h.lines = append(h.lines, detail{"Only the strongest guard applies.", cream})
	}
	return h
}

// Status badges sit below the rank and movement preview. Keep their
// hit areas on the same baseline as the artwork when the window grows.
const (
	guardHalf  = 23.
	guardPitch = 39.
)

func (l screenLayout) statusY() float64 { return 571 + l.fieldDrop() }

// Measure the same rows the badge and conditions occupy, including the
// overflow count. The last row determines the space left below this actor.
func (a *screens) statusBottom(e engine.Enemy) float64 {
	y := a.statusY()
	bottom := 0.
	if len(guardsFor(a.view.Combat.Foes, e.ID)) > 0 {
		bottom = y + guardHalf
		y += guardPitch
	}
	if n := len(e.Auras); n > 0 {
		bottom = y + conditionPitch*float64(min(visibleConditions, n-1)) + conditionHalf
	}
	return bottom
}

func (a *screens) enemyStatuses(p pen, x float64, e engine.Enemy, f engine.Forecast) {
	y := a.statusY()
	if g := guardsFor(a.view.Combat.Foes, e.ID); len(g) > 0 {
		p.to(x, y).guardBadge(g.ends(f), a.highlighted("guarded", e.ID))
		y += guardPitch
	}
	p.conditions(x, y, e.Auras)
}

// Reuse the scheduled guard's silhouette. Its position below health
// distinguishes protection already in force from a move still counting down.
func (p pen) guardBadge(ends, hovered bool) {
	if hovered {
		p.glow(0, 0, 54, 41, prizeGlow, .9)
	}
	tint := pick(ends, candle, pick(hovered, white, blue))
	p.rimmed(3, func(q pen) {
		q.symbol("guard", 0, 0, 35, tint)
	})
	if ends {
		q := p.turned(-45)
		q.box(-23, -4, 46, 8, ink)
		q.box(-22, -2, 44, 4, candle)
	}
}
