package main

import (
	"slices"

	"knifedrop/engine"
	"knifedrop/look"
)

// Playback only consumes engine steps. A hit lands on the frame carrying
// its new health. Clearing this queue simply reveals the committed view.
func (a *app) advance() {
	if len(a.steps) == 0 {
		a.current = engine.Event{}
		a.until = 0
		a.blow = blow{}
		a.refresh()
		return
	}
	if a.blow.ready && a.steps[0].Kind == "hit" {
		a.current, a.since = engine.Event{}, a.now
		a.swing()
		return
	}
	a.present()
}

// A card can do other things before it hits, such as drawing. The punch
// waits for them, so that it always comes right before the hit. Every hit has
// its own, and what answers a hit has none.
type blow struct {
	card  engine.ID
	ready bool
	art   string
}

// A card from an item or a reveal isn't in the deck, so look at the hand that
// it was played from.
func (a *stage) raise(hand []engine.Card) {
	a.blow = blow{card: a.current.Source, ready: true}
	for _, card := range hand {
		if card.ID == a.current.Source {
			a.blow.art = card.Art
		}
	}
	if len(a.steps) > 0 && a.steps[0].Kind == "hit" {
		a.swing()
	}
}

func (a *stage) present() {
	step := a.steps[0]
	a.steps = a.steps[1:]
	was := a.view
	a.current, a.view = step.Event, step.Then
	a.hear(pick(blocked(step.Event), cues["block"], cues[step.Kind]))
	a.since = a.now
	a.until = a.now + 220
	switch step.Kind {
	case "borrow", "roll":
		a.until = a.now + 540
	case "ability":
		a.until = a.now + flightTime
	case "summon":
		a.join()
	case "turn":
		a.stay(was.Combat)
		a.deal()
	case "act", "aura", "cleanse", "later":
		a.until = a.now + 480 // long enough to read the name
	case "redraw", "draw":
		a.until = a.now + 510
	case "strike":
		a.strike()
	case "paid":
		a.raise(was.Combat.Hand)
	case "hit":
		a.impact(step.Target)
		a.blow.ready = a.another()
	case "hurt", "lose":
		a.impact(step.Target)
	}
}

// Another says if the next hit is one by the card itself. An item, an aura or
// an effect of the card can answer the last one first.
func (a *stage) another() bool {
	i := slices.IndexFunc(a.steps, func(s engine.Step) bool { return s.Kind == "hit" })
	if i < 0 || a.blow.card == 0 || a.steps[i].Source != a.blow.card {
		return false
	}
	return !slices.ContainsFunc(a.steps[i].Parts, func(p engine.Part) bool { return p.Reason == "reaction" })
}

// A hit that block takes all of hurts nobody, so it shouldn’t sound as if it did.
func blocked(e engine.Event) bool {
	return painful[e.Kind] && e.Amount == 0 && slices.ContainsFunc(e.Parts, func(p engine.Part) bool {
		return p.Amount < 0 && (p.Reason == "block" || p.Reason == "lasting block")
	})
}

// Painful steps show a number over whoever lost the health.
var painful = map[string]bool{"hit": true, "hurt": true, "lose": true}

func (a *app) animate() {
	if a.until != 0 && a.now >= a.until {
		a.advance()
	}
	for _, person := range a.people {
		person.move(a.now, frame)
	}
}

// A card that you discarded can come straight back, and that one is new.
func (a *stage) stay(b *engine.Combat) {
	a.stayed = map[engine.ID]bool{}
	if b == nil {
		return
	}
	for _, c := range b.Hand {
		a.stayed[c.ID] = c.Stays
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
	a.join()
}

// Join adds whoever isn't here yet. Everyone else carries on with what
// they're doing.
func (a *stage) join() {
	for i, e := range a.view.Combat.Foes {
		if a.people[e.ID] == nil && e.HP > 0 {
			a.people[e.ID] = a.person(e.Art, 700+float64(i)*210)
		}
	}
}

func (a *stage) person(art string, x float64) *actor {
	return &actor{puppet: a.kit.puppet(art), x: x, came: a.now, pose: a.breathing(art, int(x))}
}

func (a *stage) swing() {
	hero, art := a.people[0], a.blow.art
	a.blow.ready = false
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
