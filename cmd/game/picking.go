package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// picking is what you're in the middle of choosing in a fight. None of it has happened yet.
type picking struct {
	from   string // "hand", "belt", or "placed", or nothing
	which  int
	giving []int // cards in your hand you'd give up
	way    *player.Way
	found  []sim.CardID // so far, if you're finding some
	aiming int          // which target the keyboard's on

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
	a.from, a.which, a.giving, a.way, a.found, a.aiming = "", 0, nil, nil, nil, 0
	a.carrying = 0
}

func (a *app) holding() bool { return a.from != "" || a.carrying != 0 || len(a.giving) > 0 }

// held is the card you've picked up, or nothing. Something you've put in the line is aimed
// like a card too.
func (a *app) held() *player.Card {
	switch {
	case a.from == "hand" && a.which < len(a.view.Hand):
		return &a.view.Hand[a.which]
	case a.from == "belt" && a.which < len(a.view.Belt):
		return &a.view.Belt[a.which]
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
	for i := range c.Targets {
		if c.Targets[i].At == at {
			return &c.Targets[i]
		}
	}
	return nil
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
	case "belt":
		c.Kind = sim.UseBelt
	case "placed":
		c = sim.Command{Kind: sim.Shift, Index: a.view.Placed[a.which].Num, Target: at}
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
	most := a.view.Drop
	if most == 0 {
		c := a.held()
		if c == nil || !c.Clears || a.from == "hand" && a.which == i {
			return false
		}
		most = len(a.view.Hand)
	}
	if !a.view.Hand[i].Spare {
		return true
	}
	if at := slices.Index(a.giving, i); at >= 0 {
		a.giving = slices.Delete(a.giving, at, at+1)
		return true
	}
	a.giving = append(a.giving, i)
	a.giving = a.giving[max(0, len(a.giving)-most):] // the first goes back if it's one too many
	return true
}

func (a *app) clearIt() {
	a.do(sim.Command{Kind: sim.ClearCard, Index: a.which, Discard: a.giving})
}

func (a *app) dropThem() {
	if len(a.giving) == a.view.Drop {
		a.do(sim.Command{Kind: sim.DropCards, Discard: a.giving})
	}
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

// endTurn doesn't do anything while you've still got to drop some cards.
func (a *app) endTurn() {
	if a.view.Drop > 0 {
		a.dropThem()
		return
	}
	a.do(sim.Command{Kind: sim.EndTurn})
}

var numberKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9}
var beltKeys = []ebiten.Key{ebiten.KeyZ, ebiten.KeyX, ebiten.KeyC, ebiten.KeyV, ebiten.KeyB}

// fightKeys is playing without a mouse.
func (a *app) fightKeys() {
	if i := a.anyOf(numberKeys); i >= 0 && i < len(a.view.Hand) {
		a.choose("hand", i)
		return
	}
	if i := a.anyOf(beltKeys); i >= 0 && i < len(a.view.Belt) {
		a.choose("belt", i)
		return
	}
	for key, do := range map[ebiten.Key]func(){
		ebiten.KeyE: a.endTurn, ebiten.KeyA: a.ability, ebiten.KeyL: a.openLog, ebiten.KeyEnter: a.confirm,
		ebiten.KeyArrowRight: func() { a.steer(1) }, ebiten.KeyArrowLeft: func() { a.steer(-1) },
	} {
		if a.pressed(key) {
			do()
			return
		}
	}
}

func (a *app) anyOf(keys []ebiten.Key) int { return slices.IndexFunc(keys, a.pressed) }

func (a *app) ability() {
	if a.view.CanAbility {
		a.do(sim.Command{Kind: sim.UseAbility})
	}
}

// steer aims at the next one along.
func (a *app) steer(by int) {
	if c := a.held(); c != nil && len(c.Targets) > 0 {
		a.aiming = max(0, min(len(c.Targets)-1, a.aiming+by))
	}
}

func (a *app) confirm() {
	c := a.held()
	switch {
	case a.view.Drop > 0:
		a.dropThem()
	case c == nil:
	case c.Clears && (len(a.giving) > 0 || len(c.Targets) == 0):
		a.clearIt()
	case len(c.Targets) > 0:
		a.use(c.Targets[a.aiming].At, "", nil)
	}
}
