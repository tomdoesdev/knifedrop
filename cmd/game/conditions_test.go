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

// Exercise the narrowest side column and a full formation. The maximum
// stack includes a guard, both condition rows and the overflow count.
func TestCombatDetailBounds(t *testing.T) {
	a := openingHand(t)
	for _, height := range []int{720, 800, 960} {
		a.fitScreen(1280, height)
		for n := 1; n <= 6; n++ {
			foes := make([]engine.Enemy, n)
			for i := range foes {
				foes[i] = engine.Enemy{ID: engine.ID(i + 1), HP: 10, Auras: make([]engine.Condition, 3)}
			}
			foes[0].Guarding = foes[n-1].ID
			a.view.Combat.Foes = foes
			a.fan.top = 1
			verifyPanelBounds(t, a, textDetail)
			verifyPanelBounds(t, a, dieDetail)
		}
	}
}

func verifyPanelBounds(t *testing.T, a *app, kind detailKind) {
	t.Helper()
	text := strings.Repeat("The defender protects its ally until the next turn. ", 20)
	b, lines := a.detailLayout(kind, []detail{{text, bone}})
	check.FatalIf(t, b.rows < 1 || len(lines) < 2, "no readable page: %+v", b)
	check.ErrorIf(t, b.y < 62 || b.y+b.h > raisedY+a.extra-12 || b.x+b.w != panelRight, "control overlap: %+v", b)
	if kind == dieDetail {
		check.ErrorIf(t, b.w < panelWidth, "too narrow: %+v", b)
		check.ErrorIf(t, b.first < 176, "die header: %+v", b)
	}
	for i, e := range a.view.Combat.Foes {
		if b.x > spot(i)+100 {
			continue
		}
		check.ErrorIf(t, b.y < a.countdownRows()[0]+42, "covered timeline: %+v", b)
		check.ErrorIf(t, b.y < a.statusBottom(e) && b.y+b.h > foeBarY+a.fieldDrop()-42, "covered health or a status: %+v", b)
	}
}

// A mouse wheel gesture acts once, even if a frame is painted twice.
// Changing subjects must bring the immediate outcome back to the top.
func TestDetailPages(t *testing.T) {
	var a screens
	z := zone{kind: "foe", id: 1}
	lines := []detail{{"hit", bone}, {"move", bone}, {"effect", bone}, {"rule", bone}, {"last", bone}}
	read := func(want string) {
		t.Helper()
		page, hint := a.pages.show(z, "Shield", lines, 2)
		check.ErrorIf(t, hint == "" || page[0].text != want, "page %v, hint %q", page, hint)
	}
	read("hit")
	a.receive(input{scroll: -1})
	read("effect")
	read("effect")
	a.receive(input{scroll: -1})
	a.receive(input{scroll: -1})
	read("last")
	a.receive(input{scroll: 1})
	read("effect")
	z.id++
	read("hit")
	a.receive(input{scroll: -1})
	lines[0].text = "break"
	read("break")
}
