package main

import (
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// Only the active scene receives ticks and shortcuts. Drawing never
// changes the animation clock, even if a frame takes multiple ticks.
type scene interface {
	draw(pen)
	tick()
	keys()
}

// Most scenes have no movement and share the primary button.
func (*ui) tick()   {}
func (a *ui) keys() { a.onEnter("go") }

func (a *ui) showScene(next scene) {
	if a.scene != nil && a.scene != next {
		a.leaveSounds("scene")
	}
	a.ptr.retire()
	a.panels = slices.DeleteFunc(a.panels, func(p panel) bool { return p.sceneBound() })
	a.scene = next
}

// The focused panel gets first claim on a selection, such as spare
// equipment for a trade. A fight and a draft keep their own selections.
type selection interface {
	selected() bool
	clearSelection()
}

func (a *ui) selectedBy() selection {
	if p, ok := a.top().(selection); ok {
		return p
	}
	s, _ := a.scene.(selection)
	return s
}

func (a *ui) holding() bool {
	s := a.selectedBy()
	return s != nil && s.selected()
}

func (a *ui) letGo() {
	if s := a.selectedBy(); s != nil {
		s.clearSelection()
	}
}

// The clock starts when the new room is visible, after the fade.
type roomScene struct {
	*runUI
	since float64
}

func (a *roomScene) arrivedHere() { a.since = a.now }

// Where you stand when it isn't a fight.
const walkAt, visitorAt = 480.0, 596.0

// walkIn is you coming in from the left.
func (a *roomScene) walkIn(x float64) {
	you := a.you()
	since := a.now - a.since
	you.goal = x
	if since < 60 {
		you.x = x - 260
	}
	usual := a.mood()
	if since < 420 {
		you.x = x - 260*(1-since/420)
		usual = "walk"
	}
	you.settle(usual, a.now)
}

// standAt is you, somewhere that isn't a fight.
func (a *runUI) standAt(p pen, x float64) {
	you := a.you()
	p.actor(you, floor, strolling, a.now)
	v := a.view
	p.health(you.x, floor+8, 250, v.Health, v.MaxHealth, 0, green)
	a.coins(p, v.Auras, you.x, 30, 250, 0)
	a.zone(zone{id: "you", x: x - 110, y: floor - strolling, w: 220, h: strolling + coinsEnd - floor, tip: func() *tip { return a.aboutYou() }})
}

// destination only runs after accepted commands. Retain controls while
// staying in the same room.
func (a *app) destination(v player.View, from scene) scene {
	r := roomScene{runUI: &a.runUI}
	switch {
	case v.Ending != "":
		return keep(from, &endingScene{roomScene: r, retry: a.toCell, flying: func() bool { return len(a.fliers) > 0 }})
	case !v.Between || v.Row == nil:
		return keep(from, &combatScene{playfield: &a.playfield, paidWith: a.session.PaidWith})
	case v.Row.Phase == sim.Browsing:
		return keep(from, &stackScene{runUI: &a.runUI, health: v.Health})
	case v.Row.Phase == sim.Approaching:
		return keep(from, &keeperScene{roomScene: r})
	case v.Row.Phase == sim.Choosing:
		return keep(from, &rewardScene{r})
	default:
		return keep(from, &stopScene{r})
	}
}

func keep[S scene](from scene, next S) S {
	if current, ok := from.(S); ok {
		return current
	}
	return next
}

// where labels screenshots and diagnostic output. Nothing else parses
// this text or depends on display names.
func (a *app) where() string {
	switch a.scene.(type) {
	case *titleScene:
		return "title"
	case *cellScene:
		return "who"
	case *doorScene:
		return "doors"
	case *endingScene:
		return "end"
	case *combatScene:
		return "fight"
	case *stopScene:
		return "stop"
	}
	return string(a.view.Row.Phase)
}

func (a *ui) fighting() bool {
	_, ok := a.scene.(*combatScene)
	return ok
}
