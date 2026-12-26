package main

import (
	"slices"

	"knifedrop/look"
	"knifedrop/sim"
)

// A card that hits someone three times is three swings. Nothing has to say so, because each
// blow is something that happened. assets/look/moves says what each swing looks like.

// swing is one go at hitting people. It can reach several, but each of them only once.
type swing struct {
	card   sim.Card // nothing, if you aren't attacking
	n      int      // how many there were before it, with the same card
	at     *actor   // who you go over to, if it's anyone
	landed float64  // when it did, or will
	hit    []sim.Subject
}

// blow is whether something that happened is this card reaching an enemy, even if it did nothing.
func (s swing) blow(e sim.Event) bool {
	if s.card.ID == "" || e.Who == sim.You {
		return false
	}
	return e.Kind == sim.HitStopped || e.Kind == sim.EnemyHurt && e.Card.ID == s.card.ID && e.Card.Num == s.card.Num
}

// kills is everyone that a swing kills. Hitting anyone for a second time is the next swing.
func (s swing) kills(rest []sim.Event) (dead []sim.Subject) {
	var hit []sim.Subject
	for i, e := range rest {
		if !s.blow(e) {
			continue
		}
		if slices.Contains(hit, e.Who) {
			break
		}
		hit = append(hit, e.Who)
		if dies(e.Who, rest[i+1:]) {
			dead = append(dead, e.Who)
		}
	}
	return dead
}

// dies is whether that's the very next thing that happens to someone.
func dies(who sim.Subject, rest []sim.Event) bool {
	return len(rest) > 0 && rest[0].Kind == sim.EnemyDied && rest[0].Who == who
}

// moved is how you move for a card.
func (a *app) moved(id sim.CardID) look.Moved {
	if m, ok := a.kit.look.Moves(string(id)); ok {
		return m
	}
	switch id.Kind().Shape() {
	case sim.Attack:
		return look.Moved{Swings: []string{"punch"}}
	case sim.Defend:
		return look.Moved{Swings: []string{"block"}}
	}
	return look.Moved{Swings: []string{"reach"}}
}

// attack is the first swing with a card. rest is what comes of it.
func (a *app) attack(card sim.Card, at *actor, rest []sim.Event) {
	a.swing = swing{card: card, at: at}
	a.swingAt(rest)
}

// swingAt is you hitting someone, up to the moment it lands. If it's going to kill them, it's
// a finisher.
func (a *app) swingAt(rest []sim.Event) {
	s := &a.swing
	clip := a.moved(s.card.ID).Swing(s.n)
	if dead := s.kills(rest); len(dead) > 0 {
		clip = a.finisher(dead, clip)
	}
	if at := s.at; at != nil {
		stay := a.you().lands(clip) + 90
		a.then(func() { a.you().leap(at.goal-165, a.now, stay) })
	}
	a.gesture(clip)
	s.landed = a.cursor
}

// again swings again, if what happens next is another blow to someone you've just hit.
func (a *app) again(e sim.Event, rest []sim.Event) {
	const sooner, atLeast = 90, 60 // you're already moving while they're still reeling from the last
	s := &a.swing
	if !s.blow(e) {
		return
	}
	if slices.Contains(s.hit, e.Who) {
		s.n, s.hit = s.n+1, nil
		a.cursor = max(a.cursor-sooner, s.landed+atLeast)
		sound := a.kit.look.Sound(a.moved(s.card.ID).Swing(s.n))
		a.then(func() { a.hear(sound) })
		a.swingAt(append([]sim.Event{e}, rest...))
	}
	s.hit = append(s.hit, e.Who)
}
