package main

import (
	"math"

	"knifedrop/engine"
)

// A roll has one visual owner at a time: its socket, pointer, flight or tray.
func (a *screens) inTray(id engine.ID) bool {
	if a.flying() && a.current.Source == id {
		return false
	}
	return !a.aim.holds(id) && !a.dragging(id)
}

func (a *screens) arriving(id engine.ID) bool {
	return a.current.Kind == "turn" || a.landing(id)
}

// Landing is for one die that rolls by itself, in its own place in the tray.
func (a *screens) landing(id engine.ID) bool {
	return (a.current.Kind == "borrow" || a.current.Kind == "roll") && a.current.Target == id
}

// Only settled dice cast contact shadows. Keep them behind every roll.
func (a *screens) rowPlate(p pen) {
	for i, d := range a.view.Combat.Rolls {
		if !a.inTray(d.ID) || a.arriving(d.ID) {
			continue
		}
		x, s := a.dieSlot(i)
		p.glow(x, a.diceY()+4, 1.48*s, 1.08*s, hex("#bb9462"), .25)
		p.glow(x, a.diceY()+.49*s, .92*s, .35*s, hex("#020102"), .92)
	}
	a.loanControl(p)
	a.usedRow(p)
}

func (a *screens) tray(p pen) {
	a.rowPlate(p)
	for i, d := range a.view.Combat.Rolls {
		a.die(p, i, d)
	}
	// The returning die must fly over the tray, including the other rolls.
	a.abilityPlate(p)
	a.combatButtons(p)
	p = p.to(0, a.buttonDrop())
	a.area("end", 0, 1564, 878+a.buttonDrop(), 322, 116)
	p.box(1580, 885, 278, 3, red)
	p.diamond(1720, 887, 7, red)
	p.write(bold, 47, 1720, 931, pick(a.under().kind == "end", candle, bone), middle, "End turn")
	p.box(1580, 976, 278, 3, red)
}

// Borrow occupies the next roll's exact slot. When the engine appends
// that roll the count stays unchanged, so the existing dice stay put.
// A spent die still appears in the chooser, but takes no space here.
func (a *screens) dieSlot(i int) (float64, float64) {
	b := a.view.Combat
	count := len(b.Rolls)
	if b.LoanOpen {
		count++
	}
	size := min(64., 324/float64(max(1, count)))
	return abilityX + (float64(i)-float64(count-1)/2)*size*1.29, size
}

func (a *screens) die(p pen, i int, d engine.Roll) {
	x, size := a.dieSlot(i)
	y := a.diceY()
	rot := atRest(d.Face)
	if a.landing(d.ID) {
		x, y, size, rot = a.borrowRoll(x, y, size, rot)
	}
	if a.current.Kind == "turn" {
		x, y, size, rot = a.tumble(i, x, y, size, rot)
	}
	if !a.inTray(d.ID) {
		return
	}
	if a.pickedRoll() == d.ID {
		p.pickedDie(x, y, size, d)
		return
	}
	if a.under().id == d.ID {
		p.glow(x, y, 83, 83, lamp, .57)
	}
	p.roll(x, y, size, d, rot, ink)
}

// Use the same roll for the gold rim and the payment hints. Picking up
// another die takes priority over a previous click, even for equal rolls.
func (a *screens) pickedRoll() engine.ID {
	if a.held.kind == "die" {
		return a.held.id
	}
	return pick(a.aim.modify != 0, a.aim.modify, a.aim.loose)
}

// The same gold rim and halo as in the tray, scaled for the drag sprite.
func (p pen) pickedDie(x, y, size float64, d engine.Roll) {
	p.glow(x, y, size*1.15, size*1.15, lamp, .85)
	p.roll(x, y, size, d, atRest(d.Face), lamp)
}

func (k *kit) material(d engine.Roll) dieBody {
	body := dieBody{numbers: d.Faces}
	if d.MarkID != "" {
		body.framed = true
		_, body.tone = k.badge(d.MarkID)
	}
	return body
}

// Follow a fixed arc and settle on the face the engine already rolled.
func (a *screens) tumble(i int, x, y, size float64, rot attitude) (float64, float64, float64, attitude) {
	// Share the time and the room, so that the last die lands with the turn.
	others := float64(max(1, len(a.view.Combat.Rolls)-1))
	t := max(0, a.now-a.since-min(55, 165/others)*float64(i))
	by := min(1, t/820)
	rot = rotation(point3{1, 2, 1}.unit(), (1-by)*math.Pi*4.2).after(rot)
	away := min(1, max(0, (1170-t)/160))
	x += (700 + float64(i)*min(155, 1085/others) - x) * away
	y -= (284 + math.Sin(by*math.Pi)*116) * away
	return x, y, size + 40*away, rot
}
