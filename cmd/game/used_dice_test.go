package main

import (
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A used die only tells you about itself. It can't be picked up or spent.
func TestPointAtUsedDie(t *testing.T) {
	a := openingHand(t)
	b := a.view.Combat
	b.Pool[0].Spent, b.Pool[2].Resting = true, true
	b.Pool[2].Explains = []engine.Condition{{Name: "One"}}
	for i, want := range map[int]string{0: " · Spent this turn", 2: " · Sits out this turn"} {
		a.aim = selection{loose: b.Rolls[1].ID}
		z := zone{kind: "used", id: b.Pool[i].ID}
		check.ErrorIf(t, a.detail(z) != b.Pool[i].Name+want, "hint: %q", a.detail(z))
		a.in, a.zones = input{x: usedDice(b.Pool)[i/2].x, y: a.diceY()}, nil
		a.paymentAreas() // all that's there when the panels are drawn
		check.ErrorIf(t, a.under().kind != "used" || a.under().id != z.id, "missed it: %+v", a.under())
		check.ErrorIf(t, (a.pointedDie().ID == z.id) != (i == 2), "only a die with effects has a panel: %+v", a.pointedDie())
		before := a.view.Number
		a.click(z)
		check.ErrorIf(t, a.aim != (selection{}) || a.view.Number != before, "a click did something: %+v", a.aim)
	}
}

// However many dice there are, used ones stay clear of the tray, of each other
// and of the panel that explains them.
func TestUsedDiceFit(t *testing.T) {
	var a screens
	a.view.Combat = &engine.Combat{LoanOpen: true}
	a.fitScreen(1280, 720)
	for n := range 11 {
		a.view.Combat.Rolls = make([]engine.Roll, n)
		x, size := a.dieSlot(n)
		check.ErrorIf(t, x+size*.61 > usedLeft-usedName, "%d rolls reach %g", n, x+size*.61)
		pool := make([]engine.Die, n)
		for i := range pool {
			pool[i].Resting = i == 1
			pool[i].Spent = i != 1
		}
		a.view.Combat.Pool = pool
		a.checkRow(t, n)
	}
}

func (a *screens) checkRow(t *testing.T, n int) {
	t.Helper()
	row := usedDice(a.view.Combat.Pool)
	check.ErrorIf(t, len(row) != n, "%d of %d dice", len(row), n)
	for i := 1; i < len(row); i++ {
		check.ErrorIf(t, row[i].x < row[i-1].x+usedPitch+pick(row[i].name != "", usedName, 0), "%d dice: %g after %g", n, row[i].x, row[i-1].x)
	}
	check.ErrorIf(t, n > 1 && !row[n-1].Resting, "the one that sits out goes last: %+v", row)
	check.ErrorIf(t, n > 0 && a.trayHintX() < row[n-1].x+usedPitch/2, "%d dice: a hint at %g covers them", n, a.trayHintX())
	check.ErrorIf(t, a.trayHintX()+615 > wide-14, "%d dice: a hint at %g leaves the screen", n, a.trayHintX())
}

// A die with different marks has no single one to show.
func TestBlankDie(t *testing.T) {
	d := engine.Die{Binding: "Warm"}
	for i := range d.Faces {
		d.Faces[i] = engine.Roll{Value: i + 1, Faces: [6]int{1, 2, 3, 4, 5, 6}, MarkID: "ember", Mark: "Ember"}
	}
	got := blankDie(d)
	check.ErrorIf(t, got.Value != 0 || got.Faces != [6]int{} || got.MarkID != "ember" || got.Binding != "Warm", "%+v", got)
	d.Faces[2].MarkID = ""
	check.ErrorIf(t, blankDie(d) != engine.Roll{Face: 1, Binding: "Warm"}, "%+v", blankDie(d))
}

// A raised card reaches up to the row. Its socket still takes the die.
func TestUsedDiceUnderARaisedCard(t *testing.T) {
	a := openingHand(t)
	for i := range a.view.Combat.Pool {
		a.view.Combat.Pool[i].Spent = true
	}
	c := a.view.Combat.Hand[0]
	a.fan.prepare(a.view.Combat.Hand, a.extra)
	a.in = input{x: a.fan.at[c.ID].x, y: a.bottom() - 100}
	for range 90 {
		a.now += 16
		a.zones = nil
		a.paymentAreas()
	}
	check.ErrorIf(t, a.fan.top != c.ID, "card %d isn't raised: %d", c.ID, a.fan.top)
	a.in.x, a.in.y = a.fan.at[c.ID].x, a.abilityY()-77
	check.ErrorIf(t, a.under().id != c.ID, "the row covers the socket: %+v", a.under())
}
