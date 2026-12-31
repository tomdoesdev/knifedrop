package main

import (
	"knifedrop/engine"
	"knifedrop/look"
)

// Playback only consumes engine steps. A hit lands on the frame carrying
// its new health. Clearing this queue simply reveals the committed view.
func (a *app) advance() {
	if len(a.steps) == 0 {
		a.current = engine.Event{}
		a.until = 0
		a.refresh()
		return
	}
	a.present()
}
func (a *stage) present() {
	step := a.steps[0]
	a.steps = a.steps[1:]
	a.current, a.view = step.Event, step.Then
	a.hear(cues[step.Kind])
	a.since = a.now
	a.until = a.now + 220
	switch step.Kind {
	case "borrow":
		a.until = a.now + 540
	case "ability":
		a.until = a.now + flightTime
	case "summon":
		a.actors()
	case "turn":
		a.deal()
	case "redraw":
		a.until = a.now + 510
	case "strike":
		a.strike()
	case "paid":
		a.swing()
	case "hit":
		a.impact(step.Target)
	case "hurt":
		a.impact(0)
	}
}

func (a *app) animate() {
	if a.until != 0 && a.now >= a.until {
		a.advance()
	}
	for _, person := range a.people {
		person.move(a.now, frame)
	}
}

func (a *stage) deal() {
	a.until = a.now + 1360
	if a.view.Combat.Turn == 1 {
		a.actors()
		a.changed = a.now
	}
}

// Match the windup of the authored enemy puppet to the subsequent hit.
func (a *stage) strike() {
	id := a.current.Source
	foe := a.people[id]
	l := a.kit.look
	heavy := false
	for _, e := range a.view.Combat.Foes {
		if e.ID == id {
			heavy = e.Break > 0
		}
	}
	clip := l.Clip(foe.puppet, l.Attacks(foe.puppet.ID, heavy, false).Move(0))
	foe.play(clip, a.now)
	lands := max(165., foe.lands(clip))
	foe.leap(a.people[0].x+196, a.now, lands)
	a.until = a.now + lands
}

// Rebuild only the actors on a fresh entrance, resume or skip.
func (a *stage) actors() {
	a.people = map[engine.ID]*actor{0: a.person(a.view.Art, 330)}
	for i, e := range a.view.Combat.Foes {
		person := a.person(e.Art, 700+float64(i)*210)
		if e.HP == 0 {
			continue
		}
		a.people[e.ID] = person
	}
}

func (a *stage) person(art string, x float64) *actor {
	return &actor{puppet: a.kit.puppet(art), x: x, came: a.now, pose: a.breathing(art, int(x))}
}

func (a *stage) swing() {
	if len(a.steps) == 0 || a.steps[0].Kind != "hit" {
		return
	}
	hero := a.people[0]
	art := ""
	for _, card := range a.view.Deck {
		if card.ID == a.current.Source {
			art = card.Art
		}
	}
	l := a.kit.look
	clip := l.Clip(hero.puppet, l.Acting(look.Cards, art, l.Usual().Attack).Move(0))
	hero.play(clip, a.now)
	lands := max(140., hero.lands(clip))
	hero.leap(a.people[a.steps[0].Target].x-208, a.now, lands)
	a.until = a.now + lands
}

func (a *stage) impact(target engine.ID) {
	victim := a.people[target]
	victim.hit = a.now
	victim.play("hurt", a.now)
	if target == 0 && a.view.HP == 0 {
		victim.died = a.now
		victim.play("die", a.now)
	}
	a.until = a.now + 470
	for _, e := range a.view.Combat.Foes {
		if e.ID == target && e.HP == 0 {
			victim.died = a.now
			victim.play("die", a.now)
			a.until = a.now + 720
		}
	}
}
