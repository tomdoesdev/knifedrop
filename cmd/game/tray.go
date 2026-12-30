package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// tray is where your dice wait, instead of the lamp.
func (a *combatScene) tray(p pen) {
	end := a.panelEnd() - inPanel
	p.fitted(bold, 28, trayX, panelY+34, end-trayX-a.comingDice(p, end, panelY+34)-14, bone, left, a.view.Adventurer.Name)
	p.notched(trayX-2, trayY-2, trayWide+4, trayTall+4, 12, ridge)
	p.notched(trayX, trayY, trayWide, trayTall, 11, trayFloor)
	// The tray is briefly empty between the deal and the roll, too.
	if !a.busy() && len(a.allDice()) == 0 {
		p.write(plain, 22, trayX+trayWide/2, trayY+trayTall/2, fog, middle, "No dice left this turn")
	}
	a.zone(zone{id: "tray", x: trayX, y: trayY, w: trayWide, h: trayTall, tip: a.aboutDice, clear: a.panelEdges(), between: underHealth})
	a.borrowButton(p)
	a.gear(p)
	if a.view.Adventurer.AbilityName != "" {
		p.tag(a.abilityX()+gearSize-4, gearY+gearSize-4, 20, bone, fmt.Sprint(a.view.AbilityLeft))
	}
}

func (a *combatScene) aboutDice() *tip {
	d := a.view.Dice
	t := says("Your dice", "Put them on your cards to play them. Drag a die onto a card, or click a die and then a card",
		"If you play a card without choosing, it uses the lowest dice that work", "You lose any you haven't used when your turn ends")
	t.line(len(d.Kept) > 0, "Dimmer dice are kept for next turn", sim.Sign{Means: sim.SignLater})
	return t
}

// borrowButton takes a die from your next turn.
func (a *combatScene) borrowButton(p pen) {
	can := a.view.Dice.CanBorrow
	q := p.faded(pick(can, 1, .35))
	q.slot(borrowX, gearY, gearSize, pick(a.hot("borrow") && can, pale, lamp))
	q.slot(borrowX+3, gearY+3, gearSize-6, ink)
	q.write(bold, 38, borrowX+gearSize/2, gearY+22, bone, middle, "+1")
	q.write(label, 17, borrowX+gearSize/2, gearY+51, bone, middle, "Borrow")
	why := "You can do this once a turn"
	if !can {
		why = "You can't now. You've borrowed one this turn, or last turn"
	}
	a.zone(zone{id: "borrow", x: borrowX, y: gearY, w: gearSize, h: gearSize, do: a.borrow, tip: saying("Borrow a die", "Roll 1 more die now, and 1 fewer next turn", why, "Or press R")})
}

// looseDice is every die that isn't on a card.
func (a *combatScene) looseDice(p pen) {
	var up *dieSprite
	for _, s := range a.dice {
		switch card, _ := a.seatOf(s.num); {
		case a.draggingDie(s.num):
			up = s // over everything
		case card < 0 || s.rolling(a.now):
			a.drawDie(p, s)
		}
	}
	a.dieZones()
	if up != nil {
		a.drawDie(p, up)
	}
}

// diceOn is the dice on one of your cards. Once they're there, you only see their spots. q has the top middle of the
// card at 0, 0.
func (a *combatScene) diceOn(p, q pen, i int) {
	cost := a.view.Hand[i].Dice
	for _, s := range a.dice {
		card, at := a.seatOf(s.num)
		switch {
		case card != i || a.draggingDie(s.num) || s.rolling(a.now):
		case s.seated:
			x, y, _ := socketAt(at)
			q.to(-cardWide/2, 0).filled(x, y, s.net, s.shows, a.hot(dieZone(s.num)))
		case at < len(cost.Sockets):
			a.drawDie(p, s)
		}
	}
}

func (a *combatScene) drawDie(p pen, s *dieSprite) {
	q, size := p, s.size
	if s.spent > 0 && s.seated {
		return // it went with the card
	}
	if s.spent > 0 {
		gone := min(1, (a.now-s.spent)/spentFor)
		p.glow(s.x, s.y, size*(.8+gone), size*(.8+gone), candle, .8*(1-gone))
		q, size = p.faded(1-gone), size*(1-.5*gone)
	}
	if a.keeping(s.num) {
		q = q.shaded(.5)
	}
	edge := a.around(p, s, size)
	q.die(s.x, s.y, size, p.kit.bodyOf(s.net), a.attitude(s), edge)
	if !s.rolling(a.now) {
		q.worked(s.net, s.x, s.y, size)
	}
}

func (a *combatScene) keeping(num int) bool {
	return a.view.Dice != nil && slices.ContainsFunc(a.view.Dice.Kept, func(d player.Die) bool { return d.Num == num })
}

// around is the shadow or light behind a die, and the colour of its edge.
func (a *combatScene) around(p pen, s *dieSprite, size float64) color.RGBA {
	if t := (a.now - s.enchanted) / enchantsFor; s.enchanted > 0 && t < 1 {
		p.glow(s.x, s.y, size*(1.1+t), size*(1.1+t), candle, .9*(1-t))
	}
	switch {
	case s.rolling(a.now):
		high := s.height(s.progress(a.now))
		p.to(s.x, s.y+high+size*.42).stretched(1, .3).dot(0, 0, size*.55*(1-high/600), faint(ink, .55*(1-high/320)))
	case a.lit(s.num):
		p.glow(s.x, s.y, size*1.15, size*1.15, lamp, .85)
		return lamp
	}
	return ink
}

// lit is whether a die stands out: you've picked it up, your ability could change it, or the card you're pointing at
// would use it.
func (a *combatScene) lit(num int) bool {
	switch a.from {
	case "die":
		return a.which == num
	case "bend":
		return slices.Contains(a.bent, num) || a.couldBend(num)
	case "enchant":
		return a.couldEnchant(num) && a.putting.use.Die == 0 || a.putting != nil && a.putting.use.Die == num
	case "hand", "borrow":
		return false
	}
	if a.hot(dieZone(num)) {
		return true
	}
	c := a.considering()
	return c != nil && slices.Contains(a.paying(*c), num)
}

// dieZones is where you can press them. Ones that a card would choose for itself aren't yours to take off.
func (a *combatScene) dieZones() {
	if !a.usesDice() || a.busy() {
		return
	}
	for _, d := range a.view.Dice.Now {
		if s := a.sprite(d.Num); s != nil && !s.rolling(a.now) && !a.draggingDie(d.Num) {
			a.dieZone(d, s)
		}
	}
}

func (a *combatScene) dieZone(d player.Die, s *dieSprite) {
	do, how := func() { a.chooseDie(d.Num) }, "Drag it onto a card, or click it and then a card"
	if a.putting != nil {
		how = "Click it to put " + a.putting.what.Name + " on it"
	}
	if card, _ := a.seatOf(d.Num); card >= 0 {
		if !slices.Contains(a.seated[a.view.Hand[card].Num], d.Num) {
			return
		}
		do, how = func() { a.unseat(d.Num); a.letGo() }, "Click to take it back"
	}
	half := s.size/2 + 3
	a.zone(zone{id: dieZone(d.Num), x: s.x - half, y: s.y - half, w: 2 * half, h: 2 * half, do: do, lift: func() { a.liftDie(d.Num) }, tip: func() *tip { return aboutDie(d.Net, dieTitle(d), how) }, clear: a.panelEdges(), between: underHealth})
}

// Where a card says what it costs in dice, from its top left.
const (
	socketX, socketY = 17.0, 19.0
	socketWide       = 50.0
	socketStep       = 57.0
	tankHigh         = 118.0
)

// socketAt is where a die goes on a card, and how big it is as it gets there.
func socketAt(at int) (x, y, size float64) {
	return socketX, socketY + float64(at)*socketStep, socketWide - 2
}

// diceCost is a socket for each die, or a tank that fills up.
func (p pen) diceCost(cost sim.DiceCost) {
	switch {
	case cost.Charge > 0:
		p.tank(cost)
	case len(cost.Sockets) == 0:
		p.notched(socketX-28, socketY-17, 62, 34, 8, ink)
		p.write(bold, 21, socketX+3, socketY-1, amber, middle, "Free")
	}
	for i, s := range cost.Sockets {
		x, y, _ := socketAt(i)
		p.socket(x, y, socketWide, socketWide)
		p.wants(s, x, y)
	}
}

// wants is what a die has to have on it, what it has to show, or both.
func (p pen) wants(s sim.Socket, x, y float64) {
	number := socketSays(s)
	if s.With == "" {
		p.fitted(bold, 25, x, y-1, socketWide-10, cream, middle, number)
		return
	}
	mark := sim.DieMark{ID: s.With, Name: s.Name, Symbol: s.Symbol, Bad: s.Bad}
	if number == "" {
		p.dieMark(mark, x, y, 32)
		return
	}
	p.dieMark(mark, x, y-9, 23)
	p.fitted(bold, 18, x, y+13, socketWide-10, cream, middle, number)
}

func (p pen) socket(x, y, w, h float64) {
	p.notched(x-w/2-4, y-h/2-4, w+8, h+8, 11, ink)
	p.notched(x-w/2, y-h/2, w, h, 9, amber)
	p.notched(x-w/2+3, y-h/2+3, w-6, h-6, 7, socketDark)
}

// filled is a socket with a die in it.
func (p pen) filled(x, y float64, n sim.DieNet, shows int, lit bool) {
	p.socket(x, y, socketWide, socketWide)
	p.notched(x-socketWide/2+3, y-socketWide/2+3, socketWide-6, socketWide-6, 7, p.kit.bodyOf(n).lit(pick(lit, .9, .7)))
	p.pips(x, y, socketWide-6, shows, pick(shows == 1, blood, ink))
	p.worked(n, x, y, socketWide)
}

// tank fills up as you charge a card. Once it's full, you can play it.
func (p pen) tank(cost sim.DiceCost) {
	mid := socketY + (tankHigh-socketWide)/2
	if cost.Left() == 0 {
		p.glow(socketX, mid, socketWide*1.3, tankHigh*.95, lamp, .9)
	}
	p.socket(socketX, mid, socketWide, tankHigh)
	if cost.Left() == 0 {
		p.notched(socketX-socketWide/2+3, mid-tankHigh/2+3, socketWide-6, tankHigh-6, 7, candle)
		p.fitted(bold, 25, socketX, mid-1, socketWide-8, ink, middle, "Full")
		return
	}
	const in = tankHigh - 10
	if full := in * min(1, float64(cost.Held)/float64(cost.Charge)); full > 0 {
		p.box(socketX-socketWide/2+5, mid+in/2-full, socketWide-10, full, oil)
	}
	p.carved(29, socketX, mid-14, 3, cream, ink, fmt.Sprint(cost.Held))
	p.box(socketX-13, mid+3, 26, 2, cream)
	p.carved(23, socketX, mid+20, 3, cream, ink, fmt.Sprint(cost.Charge))
}

// socketSays is short enough to go in one. 3+ is 3 or higher. It's nothing if it takes any number.
func socketSays(s sim.Socket) string {
	switch {
	case s.With != "" && s.AnyNumber():
		return ""
	case s.Parity == sim.Odd:
		return "Odd"
	case s.Parity == sim.Even:
		return "Even"
	case s.To == 0 && s.From < 6:
		return fmt.Sprintf("%d+", s.From)
	case s.To == 0 || s.To == s.From:
		return fmt.Sprint(s.From)
	}
	return fmt.Sprintf("%d–%d", s.From, s.To)
}

func costInDice(cost sim.DiceCost) string {
	switch {
	case cost.Charge > 0 && cost.Left() == 0:
		return "It's full, so you can play it without any dice. If you save it, it's still full when you next draw it"
	case cost.Charge > 0:
		return fmt.Sprintf("Any dice that add up to %d. It has %d so far, and keeps them until you play it or the fight ends", cost.Charge, cost.Held)
	case len(cost.Sockets) == 0:
		return "You don't need any dice for this"
	case len(cost.Sockets) == 1 && cost.Sockets[0].With != "":
		return "Takes a die with this up: " + cost.String()
	case len(cost.Sockets) == 1:
		return "Takes a die that shows: " + cost.String()
	}
	return "Takes a die for each of these: " + cost.String()
}
