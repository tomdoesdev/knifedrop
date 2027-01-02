package main

import (
	"os"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// However much someone has, all of it is on the screen and big enough to read.
func TestConditionPanel(t *testing.T) {
	kit, err := newKit(os.DirFS("../../assets/look"))
	check.NoError(t, err)
	p := pen{kit: kit}
	for _, line := range kit.wrapDetails([]detail{{strings.Repeat("At the start of your turn ", 8), bone}}, 490) {
		size := p.fitWidth(label, 22, 490, line.text)
		check.ErrorIf(t, size < smallDetail, "%q is drawn at %g", line.text, size)
	}
	for _, size := range [][2]int{{1280, 720}, {1280, 800}, {1024, 768}} {
		var a screens
		a.fitScreen(size[0], size[1])
		for _, h := range []float64{200, 800, 1000} {
			top := a.panelTop(h)
			check.ErrorIf(t, top < 0 || top+h > high+a.extra, "%v: from %g to %g of %g", size, top, top+h, high+a.extra)
			check.ErrorIf(t, top > 0 && top+h > a.abilityY(), "%v: the hand covers it from %g to %g", size, top, top+h)
		}
	}
}

// Pointing at a die with effects explains it, until you pick it up. An
// ordinary die has nothing to say.
func TestDiePanel(t *testing.T) {
	a := openingHand(t)
	x, _ := a.dieSlot(0)
	a.in = input{x: x, y: a.diceY()}
	a.zones = nil
	a.paymentAreas()
	die := a.pointedDie()
	check.ErrorIf(t, die.ID != 0, "an ordinary die has a panel: %+v", die)
	b := a.view.Combat
	for i := range b.Pool {
		b.Pool[i].Explains = []engine.Condition{{Name: "It", Effects: []string{"One"}}}
	}
	check.ErrorIf(t, a.pointedDie().ID != b.Rolls[0].Die, "the wrong die: %+v", a.pointedDie())
	a.held = zone{kind: "die", id: b.Rolls[0].ID}
	check.ErrorIf(t, a.pointedDie().ID != 0, "the panel stays while you drag")
	lines := conditionDetails(a.view.Combat.Pool[0].Explains)
	check.ErrorIf(t, len(lines) != 2 || lines[0].text != "It" || lines[1].text != "One", "%+v", lines)
}
