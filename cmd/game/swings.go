package main

import "knifedrop/sim"

// An attack follows one physical card. Each swing may hit several targets.
// The simulator already knows which swing defeated each enemy.
type attack struct {
	card, swing int
	to          sim.Subject
	landed      float64
	kills       map[int][]sim.Subject
}

func (p *planner) startAttack(played sim.Event) {
	card := played.Card
	aim := played.Play.Aim
	if p.app.people[aim] == nil {
		aim = sim.You
	}
	p.attack = attack{card: card.Num, to: aim, kills: played.Play.Defeated}
	p.swing(card, 1) // even a miss plays the opening clip
}

// swing uses the simulation's one-based impact number to pick a Lua move.
// Follow-up blows start while the previous target is still reeling.
func (p *planner) swing(card sim.Card, number int) {
	a, s := p.app, &p.attack
	do, n := a.playing(card), number-1
	clip, shows := a.clip(do, n), a.kit.look.Shown(do, n)
	if n > 0 {
		p.cursor = max(p.cursor-90, s.landed+60)
		sound := a.kit.look.Sound(clip)
		p.then(func() { a.hear(sound) })
	}
	if dead := s.kills[number]; len(dead) > 0 {
		clip = p.finisher(card.ID, dead, clip)
	}
	if s.to != sim.You && !a.kit.look.Movement(do.Move(n)).Stays {
		at, stay := a.people[s.to], a.you().lands(clip)+90
		p.then(func() { a.you().leap(at.goal-reach, a.now, stay) })
	}
	p.gesture(clip, shows.Self)
	if s.to != sim.You {
		p.sends(shows.Between, sim.You, s.to)
	}
	s.swing, s.landed = number, p.cursor
}
