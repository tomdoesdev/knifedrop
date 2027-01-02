package main

import (
	"math"
	"slices"

	"knifedrop/engine"
)

// Collect the explanation and its subjects together. The light goes
// behind the actors, but the same inspection draws on top of the field.
type fieldHover struct {
	title   string
	lines   []detail
	related []engine.ID
	aimed   engine.ID
}

// Keep the whole column available for aiming. Only inspecting the move
// itself reveals its targets, so a card preview never lights both sides.
func (a *screens) inspectField(foes []engine.Enemy, turn *turnPreview) fieldHover {
	if a.until != 0 || a.panel != "" {
		return fieldHover{}
	}
	z := a.under()
	switch z.kind {
	case "guarded":
		return guardsFor(foes, z.id).explain(turn.after)
	case "foe":
		i := slices.IndexFunc(foes, func(e engine.Enemy) bool { return e.ID == z.id })
		if i >= 0 {
			return a.inspectFoe(foes[i], turn)
		}
	}
	return fieldHover{}
}

// The pointer takes precedence over a selected card's background help.
// At most one explanation can occupy the right edge.
func (a *screens) showInspection(p pen, h fieldHover) {
	switch {
	case a.until != 0 || a.panel != "":
		a.pages = detailPages{}
		return
	case h.title != "":
		a.details(p, textDetail, h.title, h.lines)
	default:
		a.inspectControl(p)
	}
}

// The marker always offers the full move rules. On the actor, a legal
// play replaces the reference material with just its consequences.
func (a *screens) inspectFoe(e engine.Enemy, turn *turnPreview) fieldHover {
	marker := math.Abs(a.in.y-a.timeline(e)) <= 38
	h := fieldHover{title: e.Name, aimed: e.ID, lines: playDetails(turn.after.Foe(e.ID), turn.after.UnknownTarget)}
	if turn.playing && !marker && len(h.lines) > 0 {
		return h
	}
	// Keep the timing text in step with the icon while aiming.
	e.Stopped = turn.fadedMove(e)
	h.lines = append(h.lines, moveDetails(e)...)
	if !marker {
		h.lines = append(h.lines, traits(e)...)
	} else if a.aim.card == 0 && a.held.kind == "" {
		h.aimed, h.related = 0, e.MoveTargets
	}
	return h
}

// Blue follows an effect in either direction. Violet is reserved for
// the enemy under the pointer when inspecting a body or aiming a card.
func (a *screens) lightActors(p pen, h fieldHover) {
	y, half := 380+a.fieldDrop()-a.artHeight()*.5, 157+a.artHeight()*.5
	if who := a.people[h.aimed]; h.aimed != 0 && who != nil {
		p.glow(who.x, y, 196, half, violet, .35)
	}
	for _, id := range h.related {
		if who := a.people[id]; who != nil {
			p.glow(who.x, y, 171, half+32, prizeGlow, .98)
			p.glow(who.x, 488+a.fieldDrop(), 112, 26, blue, .88)
		}
	}
}
