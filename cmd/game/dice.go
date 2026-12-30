package main

import (
	"fmt"
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Some adventurers pay with dice. They roll across the floor as your turn starts, and wait in a tray where
// the lamp would be. You put them on your cards. The rules have already decided what each one shows, so the
// tumbling only has to end on it.

// How a roll looks, in milliseconds. Change these to make it slower or faster.
const (
	rollFor   = 820.0 // until it stops
	rollStays = 260.0 // and then you can read it, before it goes to the tray
	rollApart = 55.0  // from one die to the next
	turnFor   = 420.0 // to change what one shows
	spentFor  = 260.0
	rollSpins = 2.1 // whole turns
)

const (
	trayX, trayY       = panelX + inPanel, 842.0
	trayWide, trayTall = 332.0, 108.0
	trayDie            = 64.0
	rolledDie          = 104.0
	rolledY            = 610.0 // where they land
	borrowX            = trayX
)

// dieSprite is one die, wherever it's got to.
type dieSprite struct {
	num, shows int
	up         int // which side
	x, y, size float64
	slot, of   int // which it is of the ones that were rolled together
	rolled     float64
	landed     bool // you've heard it
	seated     bool // it's got to its socket, so you only see its spots
	from       attitude
	turnedAt   float64
	net        sim.DieNet
	enchanted  float64 // when something was last put on it
	spent      float64 // when you used it, or 0
}

// diceInput is which of your dice are on which cards. It lasts until you use them, whatever else you do.
type diceInput struct {
	dice      []*dieSprite
	seated    map[int][]int     // by the number of the card
	paidCards map[int]*paidCard // the same
}

func (a *combatScene) usesDice() bool { return a.view.Dice != nil }

// changeDice edits what's shown, without touching what the session says.
func (a *app) changeDice(change func(*player.Dice)) {
	if a.view.Dice == nil {
		return
	}
	d := *a.view.Dice
	d.Now, d.Kept = slices.Clone(d.Now), slices.Clone(d.Kept)
	change(&d)
	a.view.Dice = &d
}

func without(dice []player.Die, gone []sim.Die) []player.Die {
	return slices.DeleteFunc(dice, func(d player.Die) bool {
		return slices.ContainsFunc(gone, func(g sim.Die) bool { return g.Num == d.Num })
	})
}

func (a *app) spendDice(e sim.Event) {
	a.changeDice(func(d *player.Dice) { d.Now = without(d.Now, e.Dice) })
}

// showRolled is after everything else that happens to your dice, so it can show how they'll be.
func (a *app) showRolled(sim.Event) {
	if a.next != nil && a.next.Dice != nil && a.view.Dice != nil {
		a.view.Dice = a.next.Dice
	}
}

func (a *app) showTurnedDie(e sim.Event) {
	a.changeDice(func(d *player.Dice) {
		for i := range d.Now {
			if d.Now[i].Num == e.Dice[0].Num {
				d.Now[i] = turned(d.Now[i], e.Dice[0])
			}
		}
	})
}

// turned is a die with another side up.
func turned(was player.Die, now sim.Die) player.Die {
	was.Like, was.Face, was.Net.Up = now.Num, now.Face(), now.Up()
	return was
}

func (a *app) showKeptDie(e sim.Event) {
	a.changeDice(func(d *player.Dice) {
		if kept := first(d.Now, func(each player.Die) bool { return each.Num == e.Dice[0].Num }); kept != nil {
			d.Kept = append(d.Kept, *kept)
		}
		d.Now = without(d.Now, e.Dice)
	})
}

func (a *app) showCharged(e sim.Event) {
	a.spendDice(e)
	a.view.Hand = slices.Clone(a.view.Hand)
	for i := range a.view.Hand {
		if a.view.Hand[i].Num == e.Card.Num {
			a.view.Hand[i].Dice.Held = e.Amount
		}
	}
}

// loseDice is the end of your turn. You keep the ones you set aside.
func (a *app) loseDice() { a.changeDice(func(d *player.Dice) { d.Now = nil }) }

// allDice is every die you can see, with the ones for next turn last.
func (a *combatScene) allDice() []player.Die {
	if !a.usesDice() {
		return nil
	}
	return slices.Concat(a.view.Dice.Now, a.view.Dice.Kept)
}

// syncDice matches the dice on the screen to the ones you have. New ones roll in.
func (a *combatScene) syncDice() {
	all := a.allDice()
	var fresh []player.Die
	for _, d := range all {
		s := a.sprite(d.Num)
		switch {
		case s == nil:
			fresh = append(fresh, d)
		case s.up != d.Net.Up:
			s.from, s.turnedAt, s.up = a.attitude(s), a.now, d.Net.Up
		}
		if s != nil {
			s.shows, s.net = d.Shows, d.Net
		}
	}
	a.roll(fresh)
	a.fadeSpent(all)
	a.unseatOld()
}

// roll throws some dice, all together.
func (a *combatScene) roll(fresh []player.Die) {
	for i, d := range fresh {
		s := &dieSprite{num: d.Num, shows: d.Shows, up: d.Net.Up, net: d.Net, slot: i, of: len(fresh), rolled: a.now, x: -80, y: rolledY, size: rolledDie}
		if a.prefs.Still {
			s.land(a.now)
		}
		a.dice = append(a.dice, s)
	}
}

// fadeSpent is for any die that you don't have now.
func (a *combatScene) fadeSpent(all []player.Die) {
	for _, s := range a.dice {
		if s.spent == 0 && !slices.ContainsFunc(all, func(d player.Die) bool { return d.Num == s.num }) {
			s.spent = a.now
		}
	}
	a.dice = slices.DeleteFunc(a.dice, func(s *dieSprite) bool { return s.spent > 0 && a.now-s.spent >= spentFor })
}

// unseatOld forgets any card or die that's gone.
func (a *combatScene) unseatOld() {
	for card, nums := range a.seated {
		here := slices.ContainsFunc(a.view.Hand, func(c player.Card) bool { return c.Num == card })
		if !here || slices.ContainsFunc(nums, func(num int) bool { return a.dieNow(num) == nil }) {
			delete(a.seated, card)
		}
	}
}

func (a *combatScene) sprite(num int) *dieSprite {
	if i := slices.IndexFunc(a.dice, func(s *dieSprite) bool { return s.num == num && s.spent == 0 }); i >= 0 {
		return a.dice[i]
	}
	return nil
}

func (a *combatScene) dieNow(num int) *player.Die {
	if !a.usesDice() {
		return nil
	}
	return first(a.view.Dice.Now, func(d player.Die) bool { return d.Num == num })
}

func (s *dieSprite) land(now float64) { s.rolled, s.landed = now-s.settles(), true }

// settles is how long it takes, and then it's off to the tray.
func (s *dieSprite) settles() float64 { return rollFor + rollStays + rollApart*float64(s.of) }

func (s *dieSprite) rolling(now float64) bool { return now-s.rolled < s.settles() }

// landDice is for when you don't want to wait.
func (a *combatScene) landDice() {
	a.syncDice()
	for _, s := range a.dice {
		if s.rolling(a.now) {
			s.land(a.now)
		}
	}
}

// moveDice takes each one towards where it should be.
func (a *combatScene) moveDice() {
	a.syncDice()
	for _, s := range a.dice {
		if s.rolling(a.now) {
			a.tumble(s)
			continue
		}
		if s.spent > 0 {
			continue
		}
		x, y, size := a.dieHome(s.num)
		card, _ := a.seatOf(s.num)
		s.seated = card >= 0 && !a.draggingDie(s.num) && (s.seated || math.Hypot(s.x-x, s.y-y) < 5)
		by := pick(s.seated, 1, min(1, a.dt/pick(a.draggingDie(s.num), 25.0, 70)))
		s.x, s.y, s.size = s.x+(x-s.x)*by, s.y+(y-s.y)*by, s.size+(size-s.size)*by
	}
}

// progress is how far it's got across the floor, from 0 to 1.
func (s *dieSprite) progress(now float64) float64 {
	return min(1, max(0, (now-s.rolled-rollApart*float64(s.slot))/rollFor))
}

// tumble throws one in from the left. It bounces lower each time.
func (a *combatScene) tumble(s *dieSprite) {
	t := s.progress(a.now)
	along := 1 - (1-t)*(1-t)
	lands := 960 + (float64(s.slot)-float64(s.of-1)/2)*min(150, 900/float64(s.of))
	s.x = -120 + (lands+120)*along
	s.y = rolledY + a.lowered() - s.height(t)
	s.size = rolledDie
	if t == 1 && !s.landed {
		s.landed = true
		a.hear("placed")
	}
}

// height is how far it's off the floor.
func (*dieSprite) height(t float64) float64 {
	const falls = 3.0
	return 210 * (1 - t) * (1 - t) * math.Abs(math.Cos(falls*math.Pi*t-math.Pi/3))
}

// attitude is which way it's turned now.
func (a *combatScene) attitude(s *dieSprite) attitude {
	rest := atRest(s.up)
	if t := s.progress(a.now); t < 1 {
		lean := .3 * float64(s.num%3)
		return rotation(point3{.5 - lean, .3 + lean, .85}.unit(), 2*math.Pi*rollSpins*(1-t)*(1-t)).after(rest)
	}
	if t := (a.now - s.turnedAt) / turnFor; s.turnedAt > 0 && t < 1 && !a.prefs.Still {
		axis, angle := turning(rest, s.from)
		return rotation(axis, angle*(1-look.Ease(t))).after(rest)
	}
	if a.hot(dieZone(s.num)) || a.draggingDie(s.num) {
		return rotation(point3{0, 1, 0}, a.dawdle(.22, 260)).after(rest)
	}
	return rest
}

func dieZone(num int) string { return fmt.Sprintf("die%d", num) }

func (a *combatScene) draggingDie(num int) bool {
	return a.ptr.dragging && a.from == "die" && a.which == num
}

// dieHome is where one goes when it isn't rolling: with the mouse, on a card, or in the tray.
func (a *combatScene) dieHome(num int) (x, y, size float64) {
	if a.draggingDie(num) {
		return a.in.x, a.in.y, trayDie * 1.15
	}
	if card, at := a.seatOf(num); card >= 0 && card < len(a.sprites) {
		s := a.sprites[card]
		x, y, size := socketAt(at)
		return s.x + (x-cardWide/2)*s.k, s.y + (y-cardHigh)*s.k, size * s.k
	}
	return a.trayPlace(num)
}

// trayPlace is its place in the tray. More than 5 go in 2 rows.
func (a *combatScene) trayPlace(num int) (x, y, size float64) {
	all := a.allDice()
	i := max(0, slices.IndexFunc(all, func(d player.Die) bool { return d.Num == num }))
	n, across := len(all), max(4, len(all))
	y, size = trayY+trayTall/2+a.spare(), trayDie
	if n > 5 {
		across, size = (n+1)/2, 44
		y += (float64(i/across) - .5) * 50
	}
	step := trayWide / float64(across)
	return trayX + step*(float64(i%across)+.5), y, min(size, step-6)
}

// seatOf is which card a die's on, and which of its sockets. The card's -1 if it's in the tray.
func (a *combatScene) seatOf(num int) (card, socket int) {
	for i, c := range a.view.Hand {
		nums := a.diceFor(i)
		at := slices.Index(nums, num)
		if at < 0 {
			continue
		}
		if seats, ok := c.Dice.Seats(a.view.Dice.Show(nums)); ok {
			return i, seats[at]
		}
		return i, at
	}
	return -1, 0
}

// diceFor is what's on a card. While you're holding it, it's also got the rest of what it would use.
func (a *combatScene) diceFor(i int) []int {
	c := a.view.Hand[i]
	if a.putting != nil && a.putting.use.Kind == sim.PlayCard && a.putting.use.Num == c.Num {
		return a.putting.use.Dice
	}
	if a.from == "hand" && a.which == i && !a.busy() {
		return a.paying(c.Aimed(a.handTarget(i)))
	}
	return a.seated[c.Num]
}

// paying is the dice that would pay for a card: any you've put on it, and then the lowest that make up the rest. It's
// nothing if you can't.
func (a *combatScene) paying(c player.Card) []int {
	if !a.usesDice() || c.Item {
		return nil
	}
	if nums := a.cheapest(c, func(num int) bool { return !a.onAnotherCard(c.Num, num) }); nums != nil {
		return nums
	}
	return a.cheapest(c, func(int) bool { return true }) // take some off your other cards
}

// cheapest only chooses from the dice you say it can, along with any that are on the card already.
func (a *combatScene) cheapest(c player.Card, can func(int) bool) []int {
	mine := a.seated[c.Num]
	from := slices.Clone(mine)
	for _, d := range a.view.Dice.Now {
		if !slices.Contains(mine, d.Num) && can(d.Num) {
			from = append(from, d.Num)
		}
	}
	at, _ := c.Dice.Cheapest(a.view.Dice.Show(from), len(mine))
	var nums []int
	for _, i := range at {
		nums = append(nums, from[i])
	}
	return nums
}

func (a *combatScene) onAnotherCard(card, die int) bool {
	for on, nums := range a.seated {
		if on != card && slices.Contains(nums, die) {
			return true
		}
	}
	return false
}

// affords is whether you could pay for a card now. It's always true if you don't use dice.
func (a *combatScene) affords(c player.Card) bool {
	return !a.usesDice() || c.Item || c.Negative || len(c.Ways) > 0 || c.Dice.Pays(a.view.Dice.Show(a.paying(c)))
}

// chargeable is whether you could put a die towards a card, even if you can't fill it yet.
func (a *combatScene) chargeable(c player.Card) bool {
	return a.usesDice() && c.Dice.Left() > 0 && len(a.view.Dice.Now) > 0
}

// refuse says why something didn't work, without asking the rules.
func (a *combatScene) refuse(why string) {
	a.trouble, a.troubled = why, a.now
	a.hear("no")
}

// chooseDie is clicking one. It goes on the card you're holding, or your ability changes it, or you pick it up.
func (a *combatScene) chooseDie(num int) {
	switch {
	case a.redrawing():
	case a.from == "bend":
		a.bendDie(num)
	case a.from == "enchant":
		a.putOn(num)
	case a.from == "hand":
		a.seat(num, a.which)
	case a.from == "die" && a.which == num:
		a.letGo()
	default:
		a.letGo()
		a.from, a.which = "die", num
	}
}

// liftDie takes one off its card, if it's on one.
func (a *combatScene) liftDie(num int) {
	if a.redrawing() {
		return
	}
	a.unseat(num)
	a.pickUp("die", num)
}

func (a *combatScene) unseat(num int) {
	for card, nums := range a.seated {
		if slices.Contains(nums, num) {
			a.seated[card] = slices.DeleteFunc(slices.Clone(nums), func(each int) bool { return each == num })
		}
	}
}

// seats is choosing a card for the die you're holding.
func (a *combatScene) seats(from string, i int) bool {
	if a.from != "die" || from != "hand" {
		return false
	}
	a.seat(a.which, i)
	return true
}

// seat puts a die on a card. The last socket plays it, or lets you aim it. A charge card waits for you.
func (a *combatScene) seat(num, i int) {
	c := a.view.Hand[i]
	a.letGo()
	d := a.dieNow(num)
	switch {
	case d == nil:
	case c.Item || c.Dice.Charge == 0 && len(c.Dice.Sockets) == 0:
		a.refuse("That card doesn't need any dice.")
	case c.Dice.Charge > 0 && c.Dice.Left() == 0:
		a.refuse("That card's full. Click it when you want to play it.")
	case c.Dice.Charge > 0:
		a.unseat(num)
		a.do(sim.Command{Kind: sim.Charge, Num: c.Num, Dice: []int{num}})
	default:
		a.fillSocket(c, i, num)
	}
}

func (a *combatScene) fillSocket(c player.Card, i, num int) {
	nums := a.joined(c, num)
	if nums == nil {
		a.refuse(fmt.Sprintf("That die doesn't fit. This card needs %s.", c.Dice))
		return
	}
	a.unseat(num)
	if a.seated == nil {
		a.seated = map[int][]int{}
	}
	a.seated[c.Num] = nums
	if c.Dice.Pays(a.view.Dice.Show(nums)) {
		a.choose("hand", i)
	}
}

// joined is the dice on a card once another's there. If it needs the room, it takes the place of one that's there
// already. It's nothing if it doesn't fit.
func (a *combatScene) joined(c player.Card, num int) []int {
	mine := slices.DeleteFunc(slices.Clone(a.seated[c.Num]), func(each int) bool { return each == num })
	fits := func(nums []int) bool {
		_, ok := c.Dice.Seats(a.view.Dice.Show(nums))
		return ok
	}
	if all := append(slices.Clone(mine), num); fits(all) {
		return all
	}
	for i := range mine {
		if all := slices.Replace(slices.Clone(mine), i, i+1, num); fits(all) {
			return all
		}
	}
	return nil
}

// takesDie is whether the die you're holding could go on a card.
func (a *combatScene) takesDie(c player.Card) bool {
	d := a.dieNow(a.which)
	if a.from != "die" || d == nil || c.Item {
		return false
	}
	return c.Dice.Left() > 0 || len(c.Dice.Sockets) > 0 && a.joined(c, d.Num) != nil
}

func (a *combatScene) borrow() {
	switch {
	case !a.usesDice() || !a.view.Dice.CanBorrow || a.redrawing():
	case len(a.view.Dice.Lendables) == 0:
		a.do(sim.Command{Kind: sim.Borrow})
	default:
		was := a.from
		a.letGo()
		a.from = pick(was == "borrow", "", "borrow")
	}
}

// nextDie picks up the next die in the tray, for the keyboard.
func (a *combatScene) nextDie() {
	if !a.usesDice() || a.redrawing() || len(a.view.Dice.Now) == 0 {
		return
	}
	now := a.view.Dice.Now
	i := slices.IndexFunc(now, func(d player.Die) bool { return d.Num == a.which })
	if a.from == "bend" || a.from == "enchant" {
		a.which = now[(i+1)%len(now)].Num
		return
	}
	next := 0
	if a.from == "die" {
		next = (i + 1) % len(now)
	}
	a.letGo()
	a.from, a.which = "die", now[next].Num
}
