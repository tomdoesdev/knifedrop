package main

import (
	"slices"

	"knifedrop/engine"
)

// The row fits between the enemies' conditions and the top of a raised card.
// Names go beside the dice, because there's no room above or below them.
const (
	usedSize  = 34.
	usedPitch = 46.
	usedLeft  = 550. // leaves room for a name after the fullest tray
	usedName  = 95.
)

// A usedDie is one that you have no roll of. The first of a group has its name.
type usedDie struct {
	engine.Die
	x    float64
	name string
}

// Keep each group together, because they're gone for different reasons. Only
// one die can ever sit out, so it goes last.
func usedDice(pool []engine.Die) (row []usedDie) {
	x := usedLeft
	for _, d := range pool {
		if d.Spent {
			row = append(row, usedDie{d, x, pick(len(row) == 0, "Spent", "")})
			x += usedPitch
		}
	}
	for _, d := range pool {
		if d.Resting {
			row = append(row, usedDie{d, x + pick(len(row) > 0, usedName, 0), "Sits out"})
		}
	}
	return row
}

func (a *screens) usedAreas() {
	for _, d := range usedDice(a.view.Combat.Pool) {
		a.area("used", d.ID, d.x-usedPitch/2, a.diceY()-usedPitch/2, usedPitch, usedPitch)
	}
}

// Hints go after the last used die, so that they never cover one.
func (a *screens) trayHintX() float64 {
	row := usedDice(a.view.Combat.Pool)
	if len(row) == 0 {
		return 452
	}
	return row[len(row)-1].x + usedPitch/2 + 12
}

// Dice stay beside the tray once you've spent them, so that you can still see
// what they do and how far along they are.
func (a *screens) usedRow(p pen) {
	y := a.diceY()
	for _, d := range usedDice(a.view.Combat.Pool) {
		p.write(label, 19, d.x-usedPitch/2-3, y, fog, right, d.name)
		hot := a.under().kind == "used" && a.under().id == d.ID
		if hot {
			p.glow(d.x, y, 50, 50, lamp, .5)
		}
		p.shaded(pick(hot, .2, .5)).roll(d.x, y, usedSize, blankDie(d.Die), atRest(1), ink)
	}
}

// A blank die can't be mistaken for a number that you could still spend. Show
// its mark only if that's the same on every face. Its binding always is.
func blankDie(d engine.Die) engine.Roll {
	blank := engine.Roll{Face: 1, Binding: d.Binding}
	if !mixedMarks(d) {
		blank.MarkID, blank.Mark = d.Faces[0].MarkID, d.Faces[0].Mark
	}
	return blank
}

func mixedMarks(d engine.Die) bool {
	return slices.ContainsFunc(d.Faces[:], func(s engine.Roll) bool { return s.MarkID != d.Faces[0].MarkID })
}

func (a *screens) usedHint(id engine.ID) string {
	for _, d := range a.view.Combat.Pool {
		if d.ID == id {
			return pick(d.Name == "", "Die", d.Name) + " · " + engine.DieOut(d)
		}
	}
	return ""
}
