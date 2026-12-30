package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// Combat input is disposable. A new fight cannot inherit a selection
// or pending target from its predecessor.
type combatScene struct {
	*playfield
	sprites []*sprite
	combatInput
	diceInput
	paidWith func(num int, dice []int) (player.Card, bool)
}

// redrawing is while you choose which cards in your hand to swap. You can't do anything else until you have, or you've
// changed your mind.
func (a *combatScene) redrawing() bool { return a.swapping && a.view.CanRedraw }

// startRedraw is pressing the button by your draw pile. Pressing it again puts you back where you were.
func (a *combatScene) startRedraw() {
	if a.busy() || !a.view.CanRedraw {
		return
	}
	was := a.redrawing()
	a.letGo()
	a.ptr.retire()
	a.swapping = !was
}

// redraw swaps the cards you've marked. If there aren't any, you keep your hand, and can still redraw later.
func (a *combatScene) redraw() {
	if len(a.giving) == 0 {
		a.startRedraw()
		return
	}
	a.do(sim.Command{Kind: sim.Redraw, Discard: a.giving})
}

// marks is choosing a card to swap, if that's what you're doing. Clicking anything else does nothing until then.
func (a *combatScene) marks(from string, i int) bool {
	if a.redrawing() && from == "hand" && !a.view.Hand[i].BonusCard {
		a.giving = toggled(a.giving, a.view.Hand[i].Num)
	}
	return a.redrawing()
}

type combatInput struct {
	from     string   // "hand", "gear", "placed", "ability", "die", "bend", "enchant" or "borrow", or nothing
	which    int      // the number of the die, if that's what it is
	bent     []int    // the dice you've chosen for your ability
	giving   []int    // cards in your hand you'd give up
	putting  *putting // what you're choosing a die for
	swapping bool     // you're choosing which to redraw
	way      *player.Way
	findPage int
	found    []int // so far, if you're finding some
	aiming   int   // which target you're on, while you're aiming with the keyboard
	keyed    bool  // you are, so it doesn't matter where the mouse was left
}

func (a *combatScene) clearSelection() {
	if a.way != nil {
		a.ptr.retire()
	} // Escape can precede a pending release without an intervening draw.
	a.combatInput = combatInput{}
}

func (a *combatScene) selected() bool { return a.from != "" || len(a.giving) > 0 || a.swapping }

// held is the card you've picked up, or nothing. Something you've put in the line is aimed
// like a card too.
func (a *combatScene) held() *player.Card {
	switch {
	case a.from == "ability":
		return &player.Card{Name: a.view.Adventurer.AbilityName, Text: a.view.Adventurer.Ability, Targets: a.view.AbilityTargets, Targeted: true, Quick: true, Playable: true, Item: true, Enchants: a.abilityEnchants()}
	case a.from == "hand" && a.which < len(a.view.Hand):
		c, _ := a.paid(a.which)
		return c.Inspect()
	case a.from == "gear" && a.which < len(a.view.Equipped):
		return &a.view.Equipped[a.which]
	case a.from == "placed" && a.which < len(a.view.Placed):
		p := a.view.Placed[a.which]
		c := &player.Card{ID: p.ID, Num: p.Num, Name: p.Name, Text: p.Text, Face: p.Face, Item: true, Targeted: true}
		for _, at := range p.Moves {
			c.Targets = append(c.Targets, player.Target{At: at, Sets: true})
		}
		return c
	}
	return nil
}

func (a *combatScene) targetAt(at sim.Rank) *player.Target {
	c := a.held()
	if c == nil {
		return nil
	}
	return first(c.Targets, func(t player.Target) bool { return t.At == at })
}

// pickUp takes hold of something, to aim it or drop it.
func (a *combatScene) pickUp(from string, i int) {
	if a.redrawing() {
		return
	}
	a.letGo()
	a.from, a.which = from, i
}

// use does whatever you're holding.
func (a *combatScene) use(at sim.Rank, way sim.Way, find []int) {
	held := a.held()
	if held == nil {
		return
	}
	c := sim.Command{Kind: sim.PlayCard, Num: held.Num, Target: at, Way: way, Find: find}
	switch a.from {
	case "hand":
		if way != sim.Absorb {
			c.Dice = a.paying(held.Aimed(a.targetAt(at)))
		}
	case "ability":
		c.Kind = sim.UseAbility
	case "gear":
		c.Kind = sim.Activate
	case "placed":
		c.Kind = sim.Shift
	}
	if held.Playable && held.Quick && held.Grant != nil {
		a.push(&grantPanel{&a.runUI, *held, c})
		return
	}
	a.carryOut(c, held.Enchants)
}

// choose is clicking a card.
func (a *combatScene) choose(from string, i int) {
	if a.marks(from, i) || a.gives(from, i) || a.seats(from, i) {
		return
	}
	if a.from == from && a.which == i {
		a.letGo()
		return
	}
	a.pickUp(from, i)
	a.chosen(from, a.held())
}

// chosen plays what you've picked up, unless there's something to choose first.
func (a *combatScene) chosen(from string, c *player.Card) {
	switch {
	case c == nil:
		a.letGo()
	case from == "hand" && !a.affords(*c):
		a.letGo()
		a.refuse(pick(a.chargeable(*c), "Put dice on it to charge it. It keeps them until you play it.", "You don't have the dice for that card."))
	case c.Targeted || c.Clears || len(c.Ways) > 0: // there's something else to choose first
	case c.Negative && !c.Playable:
		a.do(sim.Command{Kind: sim.ClearCard, Num: c.Num})
	default:
		a.use(0, "", nil)
	}
}

// gives is choosing a card to give up, if that's what you're doing.
func (a *combatScene) gives(from string, i int) bool {
	c := a.held()
	if from != "hand" || c == nil || !c.Clears || a.from == "hand" && a.which == i {
		return false
	}
	if a.view.Hand[i].Spare {
		a.giving = toggled(a.giving, a.view.Hand[i].Num)
	}
	return true
}

func (a *combatScene) clearIt() {
	a.do(sim.Command{Kind: sim.ClearCard, Num: a.view.Hand[a.which].Num, Discard: a.giving})
}

// droppedOn is letting go of something over one of your cards.
func (a *combatScene) droppedOn(i int) {
	if a.from == "die" {
		a.seat(a.which, i)
		return
	}
	a.letGo()
}

// dropped is letting go of a card in the middle of the screen.
func (a *combatScene) dropped() {
	if a.from == "die" {
		a.letGo()
	}
	c := a.held()
	if c == nil || c.Targeted || len(a.giving) > 0 || len(c.Ways) > 0 || !c.Playable {
		return
	}
	a.use(0, "", nil)
}

// choosesWay is one of the things a card can do. Finding cards asks which ones.
func (a *combatScene) choosesWay(w player.Way) {
	if w.Finds > 0 {
		a.ptr.retire()
		a.way, a.found, a.findPage = &w, nil, 0
		return
	}
	a.use(0, w.Way, nil)
}

func (a *combatScene) finds(num int) {
	if a.way == nil || slices.Contains(a.found, num) {
		return
	}
	a.ptr.retire()
	a.found = append(a.found, num)
	if len(a.found) >= a.way.Finds {
		a.use(0, a.way.Way, a.found)
	}
}

func (a *combatScene) endTurn() {
	if !a.redrawing() {
		a.do(sim.Command{Kind: sim.EndTurn})
	}
}

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9}
var gearKeys = []ebiten.Key{ebiten.KeyZ, ebiten.KeyX, ebiten.KeyC, ebiten.KeyV, ebiten.KeyB}

// Try cards and equipment before handling movement and turn shortcuts.
func (a *combatScene) keys() {
	if a.sideKey() || a.chooseKey("hand", numberKeys, len(a.view.Hand)) || a.chooseKey("gear", gearKeys, len(a.view.Equipped)) {
		return
	}
	a.shortcut([]shortcut{
		{ebiten.KeyE, a.endTurn}, {ebiten.KeyA, a.ability}, {ebiten.KeyR, a.borrow}, {ebiten.KeyQ, a.startRedraw}, {ebiten.KeyTab, a.nextDie}, {ebiten.KeyL, a.openLog}, {ebiten.KeyEnter, a.confirm},
		{ebiten.KeyArrowRight, func() { a.aimByKeys(1) }}, {ebiten.KeyArrowLeft, func() { a.aimByKeys(-1) }},
	})
}

// sideKey chooses a side of the die you're enchanting.
func (a *combatScene) sideKey() bool {
	if a.putting == nil || a.putting.use.Die == 0 {
		return false
	}
	i := slices.IndexFunc(numberKeys[:6], a.pressed)
	if i >= 0 {
		a.putOnSide(i + 1)
	}
	return i >= 0
}

// Both hands and equipment start keyboard aiming after selection.
func (a *combatScene) chooseKey(from string, keys []ebiten.Key, count int) bool {
	if i := slices.IndexFunc(keys, a.pressed); i >= 0 && i < count {
		a.choose(from, i)
		a.aimByKeys(0)
		return true
	}
	return false
}

func (a *combatScene) ability() {
	switch {
	case !a.view.CanAbility || a.redrawing():
	case a.startBending():
	case len(a.view.AbilityTargets) > 0:
		a.choose("ability", 0)
	default:
		a.carryOut(sim.Command{Kind: sim.UseAbility}, a.abilityEnchants())
	}
}

func (a *combatScene) abilityEnchants() *sim.Enchanting {
	if !a.usesDice() {
		return nil
	}
	return a.view.Dice.Enchants
}

// aimByKeys moves along from whoever you're aiming at. If that's nobody, it starts with the first.
func (a *combatScene) aimByKeys(by int) {
	c := a.held()
	if c == nil || len(c.Targets) == 0 {
		return
	}
	if at := a.aimedIndex(c); at >= 0 {
		a.aiming = max(0, min(len(c.Targets)-1, at+by))
	}
	a.keyed = true
}

// Mouse movement updates the starting point for the next arrow key.
func (a *combatScene) aimByMouse() {
	if at := a.pointedTarget(a.held()); at >= 0 {
		a.aiming = at
	}
}

func (a *combatScene) pointedTarget(c *player.Card) int {
	if c == nil {
		return -1
	}
	return slices.IndexFunc(c.Targets, func(t player.Target) bool { return a.hot(rankID(t.At)) })
}

func (a *combatScene) aimedIndex(c *player.Card) int {
	if a.keyed {
		return a.aiming
	}
	return a.pointedTarget(c)
}

// The card, rank, enemy and Enter key all follow the same selection.
func (a *combatScene) selectedTarget() *player.Target {
	c := a.held()
	if i := a.aimedIndex(c); c != nil && i >= 0 && i < len(c.Targets) {
		return &c.Targets[i]
	}
	return nil
}

func (a *combatScene) confirm() {
	c := a.held()
	t := a.selectedTarget()
	switch {
	case a.redrawing():
		a.redraw()
	case a.from == "bend":
		a.bendDie(a.which)
	case a.from == "enchant":
		a.putOn(a.which)
	case c == nil:
	case canPlayOrClear(c) && len(a.giving) == 0:
		a.use(0, "", nil)
	case c.Clears && (len(a.giving) > 0 || len(c.Targets) == 0):
		a.clearIt()
	case t != nil:
		a.use(t.At, "", nil)
	default:
		a.aimByKeys(0) // you should see what it'd do first
	}
}

// A negative card can borrow an ordinary play while retaining the option
// to pay its discard cost. Enter follows an explicit discard selection.
func canPlayOrClear(c *player.Card) bool {
	return c.Clears && c.Playable && !c.Targeted && len(c.Ways) == 0
}

const findPageSize = 24

func (a *combatScene) turnFind(by int) {
	next := a.findPage + by
	if a.way != nil && next >= 0 && next*findPageSize < len(a.view.Search) {
		a.findPage = next
		a.ptr.retire()
	}
}
