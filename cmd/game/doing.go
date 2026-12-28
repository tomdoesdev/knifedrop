package main

import (
	"slices"

	"knifedrop/look"
	"knifedrop/sim"
)

// Anyone who does something has a movement for it, and the effects that go with it. A card or an enemy
// only names them, in assets/look/moves. This works out what that means for whoever's doing it.

// playing is how a card or an item is used.
func (a *app) playing(id sim.CardID) look.Acting {
	usual, kind := a.kit.look.Usual(), id.Kind(a.catalog)
	switch {
	case kind.Item():
		return a.kit.look.Acting(look.Items, string(id), usual.Other)
	case kind.Shape() == sim.Attack:
		return a.kit.look.Acting(look.Cards, string(id), usual.Attack)
	case kind.Shape() == sim.Defend:
		return a.kit.look.Acting(look.Cards, string(id), usual.Defend)
	}
	return a.kit.look.Acting(look.Cards, string(id), usual.Other)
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

// reached is every enemy that something you've just used does anything to. If it hurts them, that has
// its own moment.
func (p *planner) reached(e sim.Event) (all []sim.Subject) {
	a := p.app
	for _, next := range p.rest {
		if next.Kind == sim.CardPlayed || next.Kind == sim.ItemUsed {
			break
		}
		if a.reaches(e.Card, next) && !slices.Contains(all, next.Who) {
			all = append(all, next.Who)
		}
	}
	return all
}

// reaches is whether that's a card doing something to an enemy, apart from hurting it.
func (a *app) reaches(card sim.Card, e sim.Event) bool {
	theirs := e.Who != sim.You && a.people[e.Who] != nil
	return theirs && e.Kind != sim.EnemyHurt && e.Cause.ID == string(card.ID)
}

// attacks is an enemy doing what it'd planned, up to the moment it reaches you. It comes over to do it,
// unless it can do that from where it is. It returns what that looks like on you.
func (p *planner) attacks(who sim.Subject) (target string) {
	a := p.app
	do := a.kit.look.Attacks("", false, false)
	if foe := a.foe(who); foe != nil {
		shoots := len(foe.Signs) > 0 && hasSign(foe.Signs[0], sim.SignShooting)
		do = a.kit.look.Attacks(string(foe.ID), foe.Breaks > 0, shoots)
	}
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
	a.flareBetween(grown(effect), on.chest(a.tallOf(from)), at.chest(a.tallOf(to)))
}

// flareOn starts an effect on someone, wherever they are now.
func (a *app) flareOn(id string, who sim.Subject) {
	effect, ok := a.kit.look.Effect(id)
	on := a.people[who]
	if !ok || on == nil {
		return
	}
	a.hearEffect(effect)
	effect = grown(effect)
	at := on.spot(effect, a.tallOf(who))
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
	case a.where() == "fight":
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
