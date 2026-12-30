package main

import (
	"knifedrop/look"
	"knifedrop/sim"
)

// Anyone who does something has a movement for it, and the effects that go with it. A card or an enemy
// only names them, in assets/look/moves. This works out what that means for whoever's doing it.

// playing is how a card or an item is used.
func (a *app) playing(card sim.Card) look.Acting {
	usual, id := a.kit.look.Usual(), string(card.ID)
	switch card.Shape(a.catalog) {
	case sim.Carry:
		return a.kit.look.Acting(look.Items, id, usual.Other)
	case sim.Attack:
		return a.kit.look.Acting(look.Cards, id, usual.Attack)
	case sim.Defend:
		return a.kit.look.Acting(look.Cards, id, usual.Defend)
	}
	return a.kit.look.Acting(look.Cards, id, usual.Other)
}

// clip is your own version of one blow of something, counting from 0.
func (a *app) clip(do look.Acting, n int) string { return a.kit.look.Clip(a.you().puppet, do.Move(n)) }

// perform is you doing something that isn't an attack, and everyone it reaches.
func (p *planner) perform(do look.Acting, to []sim.Subject) {
	a := p.app
	shows := a.kit.look.Shown(do, 0)
	p.gesture(a.clip(do, 0), shows.Self)
	if len(to) == 0 {
		return
	}
	p.sends(shows.Between, sim.You, to...)
	p.then(func() {
		for _, who := range to {
			a.flareOn(shows.Target, who)
		}
	})
}

// attacks is an enemy doing what it'd planned, up to the moment it reaches you. It comes over to do it,
// unless it can do that from where it is. It returns what that looks like on you.
func (p *planner) attacks(e sim.Event) (target string) {
	a, who, move := p.app, e.Who, e.Incoming
	// A heavy clip follows the break indicator the player saw. Asking the
	// simulation again at impact could consume a once-per-turn modifier.
	foe := a.foe(who)
	do := a.kit.look.Attacks(string(move.Enemy), foe != nil && foe.Breaks > 0, move.Ranged)
	stays := a.kit.look.Movement(do.Move(0)).Stays
	shows := p.acts(who, do, func(on *actor, lands float64) {
		if !stays {
			on.leap(youAt+reach, a.now, lands+100)
		}
		if foe := a.foe(who); foe != nil {
			foe.Signs, foe.Breaks = nil, 0
		}
		delete(a.signsAt, who) // whatever's next comes down from the ceiling
	})
	p.sends(shows.Between, who, sim.You)
	return shows.Target
}

// acts is an enemy doing something, up to the moment it lands. also is whatever else happens as it
// starts.
func (p *planner) acts(who sim.Subject, do look.Acting, also func(on *actor, lands float64)) look.Shows {
	a := p.app
	shows, on := a.kit.look.Shown(do, 0), a.people[who]
	if on == nil {
		return shows
	}
	clip := a.kit.look.Clip(on.puppet, do.Move(0))
	lands := on.lands(clip)
	p.step(lands, func() {
		if on := a.people[who]; on != nil {
			on.play(clip, a.now)
			also(on, lands)
		}
	})
	p.then(func() { a.flareOn(shows.Self, who) })
	return shows
}

// planPrepared is an enemy doing something that isn't an attack.
func (p *planner) planPrepared(e sim.Event) {
	a := p.app
	do := a.kit.look.Prepares("")
	if foe := a.foe(e.Who); foe != nil {
		do = a.kit.look.Prepares(string(foe.ID))
	}
	p.acts(e.Who, do, func(*actor, float64) {})
	p.wait(120)
}

// moment is something that looks the same whatever caused it.
func (a *app) moment(id string, who sim.Subject) {
	if effect, ok := a.kit.look.Moment(id); ok {
		a.flareOn(effect.ID, who)
	}
}

// sends is something going from one person to others. Whatever's next waits for it to get there.
func (p *planner) sends(id string, from sim.Subject, to ...sim.Subject) {
	a := p.app
	effect, ok := a.kit.look.Effect(id)
	if !ok || a.people[from] == nil {
		return
	}
	p.step(effect.Lands, func() {
		for _, who := range to {
			a.flareTo(effect, from, who)
		}
	})
}

// flareTo starts an effect that goes from one person to another, if they're both still here.
func (a *app) flareTo(effect look.Effect, from, to sim.Subject) {
	on, at := a.people[from], a.people[to]
	if on == nil || at == nil {
		return
	}
	a.hearEffect(effect)
	// A joint needs the exact scale used to draw the enemy, including boss rigs.
	startHeight := a.tallOf(from)
	if foe := a.foe(from); effect.From != "" && foe != nil {
		startHeight = foeHeight(*foe)
	}
	a.sendBetween(grown(effect), on, at, startHeight, a.tallOf(to))
}

// sendBetween fixes a projectile's path at release. A tether keeps the actors too,
// so a hand drawing back and an enemy changing ranks can pull on opposite ends.
func (a *app) sendBetween(e look.Effect, from, to *actor, startHeight, endHeight float64) {
	path := spellPath{from, to, startHeight, endHeight}
	start, end := path.ends(e, a.kit.bones)
	a.flareBetween(e, start, end)
	if e.Tied && !a.prefs.Still {
		a.flares[len(a.flares)-1].path = &path
	}
}

type spellPath struct {
	from, to               *actor
	startHeight, endHeight float64
}

// ends uses the same bone transform as the drawing. A creature without the
// requested joint can still cast the spell from its usual spot.
func (s spellPath) ends(e look.Effect, bones map[string]look.Place) (start, end look.Point) {
	start, end = s.from.spot(e, s.startHeight), s.to.spot(e, s.endHeight)
	p := s.from.puppet
	if joint, ok := p.Bones[e.From]; ok {
		p.StandInto(bones, s.from.pose)
		at := bones[e.From].Move(joint.Pin(s.from.pose))
		k := s.startHeight / look.Tall
		start = look.Point{s.from.x + s.from.lunge + (at[0]-look.Feet[0])*k, floor + (at[1]-look.Feet[1])*k}
	}
	return start, end
}

// flareOn starts all layers on the same beat. Each has its own delay and
// lifetime, so a glint can follow a hit without holding up the next action.
func (a *app) flareOn(id string, who sim.Subject) {
	on := a.people[who]
	if on == nil {
		return
	}
	for id != "" && id != look.None {
		effect, ok := a.kit.look.Effect(id)
		if !ok {
			return
		}
		a.layerOn(effect, who, on)
		id = effect.With
	}
}

// layerOn places one layer from its own size and anchor. A skin follows the
// pose, while loose particles keep the spot where the blow landed.
func (a *app) layerOn(effect look.Effect, who sim.Subject, on *actor) {
	a.hearEffect(effect)
	var at look.Point
	if effect.Overhead {
		at = a.overheadFlare(on, who, effect.Size)
	} else {
		effect = grown(effect)
		at = on.spot(effect, a.tallOf(who))
	}
	if effect.Falls > 0 {
		a.flareBetween(effect, look.Point{at[0] + effect.Falls*.12, at[1] - effect.Falls}, at)
		return
	}
	a.flareAt(effect, at)
	last := &a.flares[len(a.flares)-1]
	last.on, last.stood, last.flip = who, on.x+on.lunge, (who != sim.You) != effect.Back // you hit them from the other side
}

func (a *app) hearEffect(e look.Effect) {
	if e.Sound != "" {
		a.hear(e.Sound)
	}
}

func (a *app) tallOf(who sim.Subject) float64 {
	switch {
	case who != sim.You:
		return foeTall
	case a.fighting():
		return youTall
	}
	return strolling
}

// grown is an effect at the size people are now.
func grown(e look.Effect) look.Effect {
	e.Size *= bigger
	e.Falls *= bigger
	e.Sparks.Size *= bigger
	e.Sparks.Speed *= bigger
	return e
}

// chest is about the middle of someone, wherever they are now.
func (a *actor) chest(tall float64) look.Point {
	return look.Point{a.x + a.lunge, floor - min(tall*.55, a.top(tall)*.6)}
}

// top is how high up someone's head is.
func (a *actor) top(tall float64) float64 { return a.puppet.Head() * tall / look.Tall }

// spot is the middle of an effect on someone.
func (a *actor) spot(e look.Effect, tall float64) look.Point {
	at := a.chest(tall)
	switch {
	case e.Low:
		at[1] = floor + 8
	case e.High:
		at[1] = floor - a.top(tall) + e.Size*aboveMiddle
	}
	return at
}

// aboveMiddle is where a head is in the box of an effect that goes round one.
const aboveMiddle = .28
