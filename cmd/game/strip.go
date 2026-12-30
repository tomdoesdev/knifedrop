package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// Everything of yours is in one strip along the bottom: your exertion and what you're carrying on the left, your
// hand in the middle, and your piles and the end of your turn on the right.
const (
	panelX, panelY = 34.0, 790.0
	panelTall      = 264.0
	inPanel        = 20.0  // from its edge to anything in it
	gearFrom       = 158.0 // the left of the first of your equipment
	gearY          = 966.0 // the top of your equipment
	gearSize       = 68.0
	endAt          = 1725.0 // the middle of the right of it
)

// yours is a panel with your exertion or your dice, and what you're carrying.
func (a *combatScene) yours(p pen) {
	p.studded(panelX, panelY, a.panelEnd()-panelX, panelTall)
	if a.usesDice() {
		a.tray(p)
		return
	}
	a.lamp(p)
	a.whatsLeft(p)
	a.gear(p)
}

// panelEnd is its right edge. It grows if you're carrying a lot, and your hand makes room.
func (a *combatScene) panelEnd() float64 { return a.abilityX() + gearSize + inPanel }

// studded is two thin lines round something, with a stud on each corner.
func (p pen) studded(x, y, w, h float64) {
	p.box(x-1.5, y-1.5, w+3, h+3, ridge)
	p.box(x+1.5, y+1.5, w-3, h-3, ink)
	p.box(x+7, y+7, w-14, h-14, panelLine)
	p.box(x+9, y+9, w-18, h-18, ink)
	for _, at := range [][2]float64{{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h}} {
		p.diamond(at[0], at[1], 11, ridge)
		p.diamond(at[0], at[1], 5, ink)
	}
}

// said writes something from its left edge, and says how wide it was.
func (p pen) said(h hand, size, x, y float64, c color.RGBA, s string) float64 {
	p.write(h, size, x, y, c, left, s)
	return p.kit.width(h, size, s)
}

func (a *combatScene) wouldOverexert() bool {
	c := a.considering()
	return c != nil && c.Aimed(a.selectedTarget()).Overexerts && c.Playable
}

// gearStep is how far apart your equipment is. More than five pieces have to squeeze up.
func gearStep(n int) float64 { return min(gearSize+4, 370/float64(max(1, n))) }

func gearX(i, n int) float64 { return gearFrom + gearStep(n)*float64(i) }

// abilityX is where your ability is. It's always the last thing in the panel.
func (a *combatScene) abilityX() float64 {
	n := len(a.view.Equipped)
	return max(panelX+inPanel+264, gearX(n, n)+8)
}

// gear is what you're carrying, and what you can do yourself.
func (a *combatScene) gear(p pen) {
	v := a.view
	for i := len(v.Equipped); i < v.Slots && gearX(i+1, i+1) < a.abilityX(); i++ {
		p.slot(gearX(i, i+1), gearY, gearSize, panelLine)
		p.slot(gearX(i, i+1)+2, gearY+2, gearSize-4, ink)
	}
	for i := range v.Equipped {
		a.item(p, i)
	}
	a.abilityButton(p, a.abilityX())
}

// hasItems is whether you're wearing anything you could use.
func (a *combatScene) hasItems() bool {
	return slices.ContainsFunc(a.view.Equipped, func(c player.Card) bool { return c.Quick })
}

func (a *combatScene) item(p pen, i int) {
	it, id := a.view.Equipped[i], fmt.Sprintf("gear%d", i)
	n := len(a.view.Equipped)
	x, size := gearX(i, n), gearStep(n)-4
	y := gearY + (gearSize-size)/2
	p.slot(x, y, size, pick(a.from == "gear" && a.which == i || a.hot(id) && it.Playable, lamp, ridge))
	p.slot(x+2, y+2, size-4, ink)
	p.worn(it, x+size/2, y+size/2, size)
	z := zone{id: id, x: x, y: y, w: size, h: size, tip: func() *tip { return describing(it.Name, it.Text, it.Words, it.Notes, it.Super) }}
	if it.Playable {
		z.do, z.lift = func() { a.choose("gear", i) }, func() { a.pickUp("gear", i) }
	}
	a.zone(z)
}

// worn is dimmed while you can't use it. If it's never something you use, it's always working.
func (p pen) worn(it player.Card, x, y, size float64) {
	k := size / 88
	p.faded(pick(!it.Quick || it.Playable, 1, .45)).itemPicture(string(it.ID), x, y, 60*k)
	if it.Quick {
		p.tag(x+29*k, y+31*k, max(15, 19*k), bone, fmt.Sprint(it.Uses))
	}
}

func (p pen) slot(x, y, size float64, c color.RGBA) { p.notched(x, y, size, size, size*3/22, c) }

func (p pen) itemPicture(id string, x, y, size float64) {
	img := p.kit.picture("items/" + id)
	if img == nil {
		p.symbol(sim.SignItems, x, y, size, bone)
		return
	}
	s := size * 76 / 64
	p.picture(img, x-s/2, y-s/2, s, s)
}

// abilityButton says what it does when you point at it.
func (a *combatScene) abilityButton(p pen, x float64) {
	who, q := a.view.Adventurer, p.faded(pick(a.view.CanAbility, 1, .35))
	q.slot(x, gearY, gearSize, pick(a.hot("ability") || a.from == "ability" || a.from == "bend" || a.putting != nil && a.putting.use.Kind == sim.UseAbility, pale, lamp))
	means := sim.SignResting
	if len(who.Signs) > 0 && len(who.Signs[0]) > 0 {
		means = who.Signs[0][len(who.Signs[0])-1].Means
	}
	if a.usesDice() {
		p.shaded(pick(a.view.CanAbility, 0, .65)).die(x+gearSize/2, gearY+gearSize/2, 46, plainBody, atRest(6), ink)
	} else {
		q.symbol(means, x+gearSize/2, gearY+gearSize/2, 46, ink)
	}
	a.zone(zone{id: "ability", x: x, y: gearY, w: gearSize, h: gearSize, do: a.ability, tip: a.aboutAbility})
}

func (a *combatScene) aboutAbility() *tip {
	who := a.view.Adventurer
	if a.usesDice() {
		return says(who.AbilityName, who.Ability, fmt.Sprintf("Uses left this fight: %d. You can use it more than once in a turn", a.view.AbilityLeft), "Click it and then a die, or press A")
	}
	return describing(who.AbilityName, who.Ability, who.Description, a.catalog.Notes(who.Signs), fmt.Sprintf("Uses left this fight: %d. You can also use an item this turn.", a.view.AbilityLeft))
}

// endButton ends your turn. What that would cost is under it, as well as over your head and on your health bar.
func (a *combatScene) endButton(p pen) {
	const half, top, low = 165.0, 886.0, 978.0
	if a.view.Over {
		return
	}
	lit := !a.busy() && !a.redrawing()
	c, words := pick(lit, red, slate), pick(lit, cream, fog)
	p.glow(endAt, (top+low)/2, half, (low-top)*.62, blood, pick(lit, pick(a.hot("end"), 1, .62), .15))
	for _, y := range []float64{top, low} {
		p.shape(c, endAt-half, y, endAt, y-3, endAt+half, y, endAt, y+3)
		p.diamond(endAt, y, 11, ink)
		p.diamond(endAt, y, 8, c)
	}
	p.write(bold, 44, endAt, (top+low)/2, words, middle, "End turn")
	// This button submits EndTurn directly, even when a card is aimed.
	lose := a.view.Loses
	if a.view.Unknown {
		p.write(label, 30, endAt, 1012, words, middle, "Unknown")
	} else if lose > 0 {
		p.signs(sim.Signs{{Means: sim.SignHurting, N: lose}}, endAt, 1012, 32, middle, onlyIn(losing))
	}
	loss := pick(lose > 0, fmt.Sprintf("You'd lose %d health", lose), "You wouldn't lose any health")
	if a.view.Unknown {
		loss = "Health loss is unknown"
	}
	t := saying("End your turn", loss, "You discard the rest of your hand", "Or press E")
	a.zone(zone{id: "end", x: endAt - half, y: top - 8, w: 2 * half, h: low - top + 16, tip: t, do: pick(lit, a.endTurn, nil)})
}
