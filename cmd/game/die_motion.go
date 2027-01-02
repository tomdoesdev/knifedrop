package main

import (
	"image/color"
	"math"

	"knifedrop/engine"
)

// Playback follows the roll chosen by the engine. The roll ID is
// authoritative, even when several dice have the same face and mark.
const flightTime = 795.
const growTime = 340. // for a die that you held to swell

type trayFlight struct {
	before       engine.Roll
	fromX, fromY float64
	size         float64
}

// Reserve the old pose before playback replaces it with the resulting
// roll. A drop is already in the socket. Click-to-use starts in the tray.
func (a *app) beginFlight(id engine.ID) {
	a.flight = trayFlight{before: a.combat().rollByID(id), fromX: abilityX, fromY: a.abilityY(), size: 53}
	if a.arrival.at != 0 {
		a.flight.fromX, a.flight.fromY, a.flight.size = a.arrival.position(a.now, a.abilityY())
	} else {
		a.flight.fromX, a.flight.size = a.slotFor(id)
		a.flight.fromY = a.diceY()
	}
}

func (a *screens) slotFor(id engine.ID) (float64, float64) {
	for i, r := range a.view.Combat.Rolls {
		if r.ID == id {
			return a.dieSlot(i)
		}
	}
	return 0, 0
}

func (a *screens) flying() bool {
	return a.current.Kind == "ability" && a.current.Source == a.flight.before.ID && a.until > a.now
}

// Ease from the actual drop point, so releasing on the name works
// just as well as placing the die directly on the socket.
type dieApproach struct{ at, x, y float64 }

func (w dieApproach) position(now, y float64) (float64, float64, float64) {
	t := smoothFlight((now - w.at) / 125)
	return w.x + (abilityX-w.x)*t, w.y + (y-w.y)*t, 80 - 27*t
}

func smoothFlight(t float64) float64 {
	t = min(1., max(0., t))
	return t * t * (3 - 2*t)
}

// Turn the existing 3D die about the physical axis that joins the two
// poses. Opposite faces use a half turn so their cross product vanishes.
func turnDie(from, to int, by float64) attitude {
	start, end := atRest(from), atRest(to)
	if by <= 0 {
		return start
	}
	if by >= 1 {
		return end
	}
	r := end.after(start.flipped())
	angle := math.Acos(max(-1., min(1., (r[0][0]+r[1][1]+r[2][2]-1)*.5)))
	if angle < .00001 {
		return end
	}
	axis := rotationAxis(r, angle)
	return rotation(axis.unit(), angle*by).after(start)
}

// A half turn has no skew component. Use the longest row of R+I to
// recover a nonzero axis instead of normalizing a zero cross product.
func rotationAxis(r attitude, angle float64) point3 {
	if math.Pi-angle >= .0001 {
		return point3{r[2][1] - r[1][2], r[0][2] - r[2][0], r[1][0] - r[0][1]}
	}
	at := 0
	for i := 1; i < 3; i++ {
		if r[i][i] > r[at][at] {
			at = i
		}
	}
	axis := r[at]
	axis[at]++
	return axis
}

// The ability receives the die, turns it in place, then returns that exact
// roll to its own space on a short arc. Commit and replay remain instant.
func (a *screens) animateFlight(p pen, tone color.RGBA) {
	f := a.flight
	end := a.combat().rollByID(f.before.ID)
	target, size := a.slotFor(end.ID)
	time := a.now - a.since
	land := smoothFlight(time / 140)
	spin := smoothFlight((time - 112) / 260)
	back := smoothFlight((time - 430) / 322)
	lift := math.Sin(math.Pi * back)
	x := f.fromX + (abilityX-f.fromX)*land + (target-abilityX)*back
	y := f.fromY + (a.abilityY()-f.fromY)*land + (a.diceY()-a.abilityY())*back - 66*lift
	scale := f.size + (53-f.size)*land + (size-53)*back + 12*lift
	d := pick(spin < .5, f.before, end)
	p.glow(target, a.diceY(), 51, 56, tone, .36+.48*lift)
	p.glow(x, y, 83, 80, tone, .49+.32*math.Sin(spin*math.Pi))
	p.roll(x, y, scale, d, turnDie(f.before.Face, end.Face, spin), blend(lamp, ink, back))
}

// Tumble in place above the former button. Leave the other rolls still.
func (a *screens) borrowRoll(x, y, size float64, rot attitude) (float64, float64, float64, attitude) {
	t := smoothFlight((a.now - a.since) / 498)
	arc := math.Sin(math.Pi * t)
	r := rotation(point3{1, 2, 1}.unit(), (1-t)*2*math.Pi).after(rot)
	return x, y - 33*arc, size + 7*arc, r
}
