package main

import (
	"math"

	"knifedrop/engine"
)

// Only the marker for the enemy whose clock ticked moves down one row.
func (a *screens) timeline(e engine.Enemy) float64 {
	rows := a.countdownRows()
	y := rows[min(max(e.Due, 1)-1, 3)] // a move that lands stays on the line until it's over
	if a.current.Kind == "countdown" && a.current.Source == e.ID {
		y += (rows[min(e.Due, 3)] - y) * max(0, 1-(a.now-a.since)/205)
	}
	return y
}

// Waiting is 1 if an enemy's move is on this line, and 0 if none is near it.
// It fades while a move goes from one line to the next.
func (a *screens) waiting(line float64) (near float64) {
	for _, e := range a.view.Combat.Foes {
		if e.HP > 0 && e.Intent != "" {
			near = max(near, 1-math.Abs(a.timeline(e)-line)/24)
		}
	}
	return near
}

// Sparks have a short ballistic arc. Their movement uses presentation
// time only, so skipping ahead has no bearing on the next roll.
func (p pen) sparks(x, y, t float64) {
	u := min(1, t/410)
	q := p.faded(1 - u*u)
	q.glow(x, y, 200, 200, ember, .44)
	for i := range 24 {
		theta := float64(i) * 2.4
		r := (90 + float64(i%7)*24) * u
		a := q.to(x+math.Cos(theta)*r, y+math.Sin(theta)*r-200*u+286*u*u)
		a.glow(0, 0, 19, 29, ember, .76)
		a.stretched(.65, 1.45).diamond(0, 0, 6, cream)
	}
}

func (a *screens) dragging(id engine.ID) bool {
	return a.held.kind == "die" && a.held.id == id && a.under().kind != "die"
}

// Draw above cards and callouts so a dragging die remains under the pointer.
func (a *screens) dragged(p pen) {
	if a.under().kind == "ability" {
		return
	}
	for _, d := range a.view.Combat.Rolls {
		if a.dragging(d.ID) {
			p.pickedDie(a.in.x, a.in.y, 80, d)
		}
	}
}

func matches(c engine.Command, id, roll engine.ID) bool {
	return (c.Action == "play" || c.Action == "charge") && c.Source == id && (roll == 0 || c.Pays(roll))
}
