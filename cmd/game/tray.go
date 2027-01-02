package main

import (
	"math"
	"slices"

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
	return slices.Contains([]string{"borrow", "roll", "split"}, a.current.Kind) && a.current.Target == id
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

func (a *screens) tray(p pen, lethal bool) {
	a.rowPlate(p)
	for i, d := range a.view.Combat.Rolls {
		a.die(p, i, d)
	}
	a.focusing(p, func() { a.holdTabs(p) })
	// The returning die must fly over the tray, including the other rolls.
	a.abilityPlate(p)
	a.combatButtons(p)
	a.endButton(p, lethal)
}

// Centre the warning and label as one unit. Keep the hit area unchanged
// so a change in the forecast never moves the button under the pointer.
func (a *screens) endButton(p pen, lethal bool) {
	const caption = "End turn"
	p = p.to(0, a.buttonDrop())
	a.area("end", 0, 1564, 878+a.buttonDrop(), 322, 116)
	p.box(1580, 885, 278, 3, red)
	p.diamond(1720, 887, 7, red)
	x := 1720.
	if lethal {
		x += 26
		p.symbol("death", 1720-p.kit.width(bold, 47, caption)/2, 931, 42, red)
	}
	p.write(bold, 47, x, 931, pick(a.under().kind == "end", candle, bone), middle, caption)
	p.box(1580, 976, 278, 3, red)
}

// DiePitch is the space for each die, next to how big it is.
const diePitch = 1.29

// Borrow occupies the next roll's exact slot. When the engine appends
// that roll the count stays unchanged, so the existing dice stay put.
// A spent die still appears in the chooser, but takes no space here.
func (a *screens) dieSlot(i int) (float64, float64) { return slotIn(a.view.Combat, i) }

func slotIn(b *engine.Combat, i int) (float64, float64) {
	count := len(b.Rolls)
	if b.LoanOpen {
		count++
	}
	size := min(64., 324/float64(max(1, count)))
	return abilityX + (float64(i)-float64(count-1)/2)*size*diePitch, size
}

func (a *screens) die(p pen, i int, d engine.Roll) {
	x, y, size, rot := a.diePose(i, d)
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
	p.roll(x, y, size, d, rot, pick(d.Held, aqua, ink))
}

// DiePose is where a die in the tray is now, and which way it's turned.
func (a *screens) diePose(i int, d engine.Roll) (x, y, size float64, rot attitude) {
	x, size = a.dieSlot(i)
	y, rot = a.diceY(), atRest(d.Face)
	switch {
	case a.landing(d.ID):
		return a.borrowRoll(x, y, size, rot)
	case a.current.Kind == "grow" && a.current.Target == d.ID:
		size *= 1 + .25*math.Sin(math.Pi*min(1, (a.now-a.since)/growTime))
	case a.current.Kind != "turn":
	case a.kept(d.ID) >= 0:
		x, size = a.shift(a.kept(d.ID), x, size)
	default:
		return a.tumble(i, x, y, size, rot)
	}
	return x, y, size, rot
}

// Shift a die that you held from its old place, without turning it.
func (a *screens) shift(from int, x, size float64) (float64, float64) {
	wasX, was := slotIn(a.before, from)
	by := smoothFlight((a.now - a.since) / 400)
	return wasX + (x-wasX)*by, was + (size-was)*by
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

// The side that's up has the real number, which can be more than what's cut
// into it. The other sides can't have grown.
func (k *kit) material(d engine.Roll) dieBody {
	body := dieBody{numbers: d.Faces, bound: d.Binding != ""}
	body.numbers[d.Face-1] = d.Value
	if d.MarkID != "" {
		body.framed = true
		_, body.tone = k.looks.mark(d.MarkID)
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

// A small hour hand curling back over a die means borrowing a roll
// from next turn. Keep a text label so the symbol needn't be learned first.
func (p pen) borrowSign(x, y float64) {
	q := p.to(x, y)
	q.notched(-12, -11, 25, 25, 5, cream)
	q.notched(-9, -8, 19, 19, 3, ink)
	q.pips(1, 1, 16, 3, cream)
	for i := range 19 {
		q.turned(float64(i)*11-39).box(-2.8, -20, 5.8, 3.4, candle)
	}
	q.shape(candle, -18, -10, -7, -8, -11, -20)
}

// The outlined slot after your dice is a choice, not a roll.
func (a *screens) loanControl(p pen) {
	rolls := a.view.Combat.Rolls
	if a.covering() {
		p.fitted(label, 20, abilityX, a.diceY()-65, 340, candle, middle, "Choose a die to cover")
	}
	if !a.view.Combat.LoanOpen {
		return
	}
	x, s := a.dieSlot(len(rolls))
	if a.available("borrow") {
		a.area("loan", 0, x-.59*s, a.diceY()-.59*s, 1.18*s, 1.18*s)
	}
	hot := a.under().kind == "loan"
	b := p.to(x, a.diceY()).sized(s / 64)
	if hot {
		b.glow(0, 0, 78, 78, candle, .38)
	}
	b.notched(-36, -36, 72, 72, 11, pick(hot, cream, hex("#be9359")))
	b.notched(-33, -33, 66, 66, 9, pick(hot, hex("#543921"), hex("#271e17")))
	b.borrowSign(0, -10)
	b.fitted(label, 17, 0, 20, 62, pick(hot, cream, candle), middle, "Borrow")
}
