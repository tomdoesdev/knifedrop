package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// picking is what you're in the middle of choosing in a fight. None of it has happened yet.
type picking struct {
	gearChoice player.Card
	gearPage   int
	from       string // "hand", "gear", or "placed", or nothing
	which      int
	giving     []int // cards in your hand you'd give up
	way        *player.Way
	found      []sim.CardID // so far, if you're finding some
	aiming     int          // which target you're on, while you're aiming with the keyboard
	keyed      bool         // you are, so it doesn't matter where the mouse was left

	lifted   int // the card that's being played
	struck   sim.Rank
	struckAt float64
}

// letGo puts down whatever you're holding.
func (a *app) letGo() {
	a.lifted = -1
	if a.from == "hand" {
		a.lifted = a.which
	}
	a.from, a.which, a.giving, a.way, a.found, a.aiming, a.keyed = "", 0, nil, nil, nil, 0, false
	a.carrying = 0
}

func (a *app) holding() bool { return a.from != "" || a.carrying != 0 || len(a.giving) > 0 }

// held is the card you've picked up, or nothing. Something you've put in the line is aimed
// like a card too.
func (a *app) held() *player.Card {
	switch {
	case a.from == "ability":
		return &player.Card{Name: a.view.Adventurer.AbilityName, Text: a.view.Adventurer.Ability, Targets: a.view.AbilityTargets, Targeted: true, Quick: true, Playable: true, Item: true}
	case a.from == "hand" && a.which < len(a.view.Hand):
		return &a.view.Hand[a.which]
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

func (a *app) targetAt(at sim.Rank) *player.Target {
	c := a.held()
	if c == nil {
		return nil
	}
	return first(c.Targets, func(t player.Target) bool { return t.At == at })
}

// pickUp takes hold of something, to aim it or drop it.
func (a *app) pickUp(from string, i int) {
	a.letGo()
	a.from, a.which = from, i
}

// use does whatever you're holding.
func (a *app) use(at sim.Rank, way sim.Way, find []sim.CardID) {
	c := sim.Command{Kind: sim.PlayCard, Index: a.which, Target: at, Way: way, Find: find}
	switch a.from {
	case "ability":
		c.Kind = sim.UseAbility
	case "gear":
		c.Kind = sim.Activate
	case "placed":
		c = sim.Command{Kind: sim.Shift, Index: a.view.Placed[a.which].Num, Target: at}
	}
	if held := a.held(); held != nil && held.Playable && held.Quick && held.Grant != nil {
		a.gearChoice = *held
		a.over = "grant"
		a.opened = a.now
		return
	}
	a.do(c)
}

// choose is clicking a card.
func (a *app) choose(from string, i int) {
	if from == "hand" && a.gives(i) {
		return
	}
	if a.from == from && a.which == i {
		a.letGo()
		return
	}
	a.pickUp(from, i)
	c := a.held()
	switch {
	case c == nil:
		a.letGo()
	case c.Targeted || c.Clears || len(c.Ways) > 0: // there's something else to choose first
	case c.Negative:
		a.do(sim.Command{Kind: sim.ClearCard, Index: i})
	default:
		a.use(0, "", nil)
	}
}

// gives is choosing a card to give up, if that's what you're doing.
func (a *app) gives(i int) bool {
	c := a.held()
	if c == nil || !c.Clears || a.from == "hand" && a.which == i {
		return false
	}
	if a.view.Hand[i].Spare {
		a.giving = toggled(a.giving, i)
	}
	return true
}

func (a *app) clearIt() {
	a.do(sim.Command{Kind: sim.ClearCard, Index: a.which, Discard: a.giving})
}

// dropped is letting go of a card in the middle of the screen.
func (a *app) dropped() {
	c := a.held()
	if c == nil || c.Targeted || c.Clears || len(c.Ways) > 0 || !c.Playable {
		return
	}
	a.use(0, "", nil)
}

// choosesWay is one of the things a card can do. Finding cards asks which ones.
func (a *app) choosesWay(w player.Way) {
	if w.Finds > 0 {
		a.way, a.found = &w, nil
		return
	}
	a.use(0, w.Way, nil)
}

func (a *app) finds(id sim.CardID) {
	a.found = append(a.found, id)
	if len(a.found) >= a.way.Finds {
		a.use(0, a.way.Way, a.found)
	}
}

func (a *app) endTurn() { a.do(sim.Command{Kind: sim.EndTurn}) }

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9}
var gearKeys = []ebiten.Key{ebiten.KeyZ, ebiten.KeyX, ebiten.KeyC, ebiten.KeyV, ebiten.KeyB}

// fightKeys is playing without a mouse.
func (a *app) fightKeys() {
	if a.chooseKey("hand", numberKeys, len(a.view.Hand)) || a.chooseKey("gear", gearKeys, len(a.view.Equipped)) {
		return
	}
	a.shortcut(map[ebiten.Key]func(){
		ebiten.KeyE: a.endTurn, ebiten.KeyA: a.ability, ebiten.KeyL: a.openLog, ebiten.KeyEnter: a.confirm,
		ebiten.KeyArrowRight: func() { a.aimByKeys(1) }, ebiten.KeyArrowLeft: func() { a.aimByKeys(-1) },
	})
}

// Both hands and equipment start keyboard aiming after selection.
func (a *app) chooseKey(from string, keys []ebiten.Key, count int) bool {
	if i := slices.IndexFunc(keys, a.pressed); i >= 0 && i < count {
		a.choose(from, i)
		a.aimByKeys(0)
		return true
	}
	return false
}

func (a *app) ability() {
	switch {
	case !a.view.CanAbility:
	case len(a.view.AbilityTargets) > 0:
		a.choose("ability", 0)
	default:
		a.do(sim.Command{Kind: sim.UseAbility})
	}
}

// aimByKeys moves along from whoever you're aiming at. If that's nobody, it starts with the first.
func (a *app) aimByKeys(by int) {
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
func (a *app) aimByMouse() {
	if at := a.pointedTarget(a.held()); at >= 0 {
		a.aiming = at
	}
}

func (a *app) pointedTarget(c *player.Card) int {
	if c == nil {
		return -1
	}
	return slices.IndexFunc(c.Targets, func(t player.Target) bool { return a.hot(rankID(t.At)) })
}

func (a *app) aimedIndex(c *player.Card) int {
	if a.keyed {
		return a.aiming
	}
	return a.pointedTarget(c)
}

// The card, rank, enemy and Enter key all follow the same selection.
func (a *app) selectedTarget() *player.Target {
	c := a.held()
	if i := a.aimedIndex(c); c != nil && i >= 0 && i < len(c.Targets) {
		return &c.Targets[i]
	}
	return nil
}

func (a *app) confirm() {
	c := a.held()
	t := a.selectedTarget()
	switch {
	case c == nil:
	case c.Clears && (len(a.giving) > 0 || len(c.Targets) == 0):
		a.clearIt()
	case t != nil:
		a.use(t.At, "", nil)
	default:
		a.aimByKeys(0) // you should see what it'd do first
	}
}
