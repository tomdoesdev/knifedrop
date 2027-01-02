package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/engine"
)

// A tab under a die keeps it for your next turn. It fits between the die's mark
// and the socket of your ability. A miss there would spend the ability, so leave
// some space that does nothing.
const (
	tabTop    = 52.
	tabHeight = 24.
	tabReach  = 31. // how much of it you can click, from just above
	tabText   = 20.
)

func (a *screens) holdTabs(p pen) {
	for i, d := range a.view.Combat.Rolls {
		if d.CanHold && a.inTray(d.ID) && !a.arriving(d.ID) && !a.covering() {
			a.holdTab(p, i, d)
		}
	}
}

func (a *screens) holdTab(p pen, i int, d engine.Roll) {
	x, size := a.dieSlot(i)
	w, top := size*diePitch-6, a.diceY()+tabTop
	a.area("hold", d.ID, x-w/2, top+tabHeight+4-tabReach, w, tabReach)
	rim, back, words := boneDark, trayFloor, bone
	if d.Held {
		rim, back, words = ink, aqua, ink
	}
	p.notched(x-w/2, top, w, tabHeight, 6, pick(a.highlighted("hold", d.ID), candle, rim))
	p.notched(x-w/2+2, top+2, w-4, tabHeight-4, 5, back)
	p.to(x, top+tabHeight/2).tabFace(w-10, d.Held, a.nextText(d.ID), words)
}

// Words that don't fit become a sign, because small ones are hard to read.
func (p pen) tabFace(width float64, held bool, next string, c color.RGBA) {
	known := held && next != ""
	text := pick(held, "Held", "Hold")
	if known {
		text = "Next " + next
	}
	switch {
	case p.kit.width(label, tabText, text) <= width:
		p.write(label, tabText, 0, 0, c, middle, text)
	case known:
		p.shape(c, -13, -6, -3, 0, -13, 6)
		p.write(bold, tabText, 7, 0, c, middle, next)
	default:
		p.symbol("held", 0, 0, 18, c)
	}
}

// Ahead is what you know about your next turn. While a move plays back, it's what
// you knew before that move.
func (a *screens) ahead() engine.Forecast {
	if a.until == 0 {
		a.next, _ = a.endForecast()
	}
	return pick(a.next.Uncertain, engine.Forecast{}, a.next)
}

// NextValue is what a die that you hold will show next turn, or 0 if you can't
// know. That's so if this turn could end the fight, too.
func (a *screens) nextValue(id engine.ID) int {
	for _, d := range a.ahead().Kept() {
		if d.ID == id {
			return d.Value
		}
	}
	return 0
}

// NextText is that value as you see it. A question mark says that dice or cards
// nobody has seen could still change it.
func (a *screens) nextText(id engine.ID) string {
	n := a.nextValue(id)
	return pick(n == 0, "", fmt.Sprint(n)+a.doubt())
}

func (a *screens) doubt() string { return pick(a.ahead().Open, "?", "") }

// KeptDice is every die that you already have for your next turn. It's none if
// that doesn't match what you hold now, so that the count is never wrong. A die
// that will split off has no ID yet.
func (a *screens) keptDice() []engine.Roll {
	kept := a.ahead().Kept()
	for _, d := range kept {
		if d.ID != 0 && !a.combat().rollByID(d.ID).Held {
			return nil
		}
	}
	if slices.ContainsFunc(a.view.Combat.Rolls, func(d engine.Roll) bool { return d.Held && a.nextValue(d.ID) == 0 }) {
		return nil
	}
	return kept
}

// NextTurn shows those dice, and then how many more you roll.
func (a *screens) nextTurn(p pen) {
	const size, pitch = 33., 47.
	b, kept := a.view.Combat, a.keptDice()
	count := diceCount(b.NextDice)
	if len(kept) > 0 {
		count = a.doubt() + pick(b.ToRoll > 0, " + "+diceCount(b.ToRoll), "")
	}
	words, row := a.kit.width(label, 25, "Next turn")+18, pitch*float64(len(kept))
	x := (wide - words - row - a.kit.width(bold, 28, count)) / 2
	p.write(label, 25, x, 31, bone, left, "Next turn")
	for i, d := range kept {
		p.roll(x+words+pitch*(float64(i)+.4), 29, size, d, atRest(d.Face), ink)
	}
	p.write(bold, 28, x+words+row, 31, candle, left, count)
}

func diceCount(n int) string { return fmt.Sprintf("%d %s", n, pick(n == 1, "die", "dice")) }

func (a *app) hold(id engine.ID) {
	if c, ok := a.combat().about(id, "hold", "release"); ok {
		a.commit(c)
	}
}

func (a *screens) holdHint(id engine.ID) string {
	d := a.combat().rollByID(id)
	switch next := a.nextValue(id); {
	case !d.Held:
		return "Keep this die for your next turn, with the same side up."
	case next > 0 && a.ahead().Open:
		return fmt.Sprintf("You keep this die. Next turn it shows %d, unless hidden cards, dice or moves change it.", next)
	case next > 0:
		return fmt.Sprintf("You keep this die. Next turn it shows %d.", next)
	}
	return "You keep this die for your next turn."
}
