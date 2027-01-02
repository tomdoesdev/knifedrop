package main

import (
	"slices"

	"knifedrop/engine"
	"knifedrop/look"
)

// Playback only consumes engine steps. A hit lands on the frame carrying
// its new health. Clearing this queue simply reveals the committed view.
func (a *app) advance() {
	a.tally()
	if len(a.steps) == 0 {
		a.current = engine.Event{}
		a.until = 0
		a.blow = blow{}
		a.refresh()
		return
	}
	if a.punchDue() {
		a.current, a.since = engine.Event{}, a.now
		a.swing()
		return
	}
	a.present()
}

// Only a number or a sign changes in these, so there's nothing to wait for.
var instant = map[string]bool{"block": true, "lasting": true, "heal": true, "hold": true, "release": true, "stay": true}

// Tally shows those at once. Otherwise every piece of gear that
// gives a little block would hold up the punch, and then your next card.
func (a *stage) tally() {
	for len(a.steps) > 0 && instant[a.steps[0].Kind] {
		step := a.steps[0]
		a.steps, a.view = a.steps[1:], step.Then
		a.hear(cues[step.Kind])
	}
}

// A card can do other things before it hits, such as drawing. The punch
// waits for them, so that it always comes right before the hit. Every hit has
// its own, and what answers a hit has none.
type blow struct {
	swinging bool
	art      string
}

// A card from an item or a reveal isn't in the deck, so look at the hand that
// it was played from.
func (a *stage) raise(hand []engine.Card) {
	a.blow = blow{}
	for _, card := range hand {
		if card.ID == a.current.Source {
			a.blow.art = card.Art
		}
	}
	a.tally()
	if a.punchDue() {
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
	case "borrow", "roll", "split":
		a.until = a.now + 540
	case "grow":
		a.until = a.now + growTime
	case "ability":
		a.until = a.now + flightTime
	case "summon":
		a.join()
	case "shift":
		a.until = a.now + paceTime
		a.fallIn()
	case "turn":
		a.before = was.Combat
		a.deal()
	case "act", "plan", "aura", "cleanse", "later":
		a.until = a.now + 480 // long enough to read the name
	case "redraw", "draw":
		a.until = a.now + 510
	case "strike":
		a.strike()
	case "paid":
		a.raise(was.Combat.Hand)
	case "hit", "hurt", "lose":
		a.blow.swinging = false
		a.impact(step.Target)
	}
}

// A direct strike stays at the head of the queue during its windup.
// Its next advance presents the impact with the new health.
func (a *stage) punchDue() bool {
	return !a.blow.swinging && len(a.steps) > 0 && a.steps[0].CardStrike()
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
func (a *stage) cardStayed(id engine.ID) bool {
	return a.before != nil && slices.ContainsFunc(a.before.Hand, func(c engine.Card) bool { return c.ID == id && c.Stays })
}

// Kept is where a die that you held was in the tray, or less than 0.
func (a *stage) kept(id engine.ID) int {
	if a.before == nil {
		return -1
	}
	return slices.IndexFunc(a.before.Rolls, func(r engine.Roll) bool { return r.ID == id && r.Held })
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
			a.people[e.ID] = a.person(e.Art, spot(i))
		}
	}
}

// FallIn sends everyone to their place in the line. Whoever died stays where they
// fell.
func (a *stage) fallIn() {
	for i, e := range a.view.Combat.Foes {
		if who := a.people[e.ID]; who != nil && e.HP > 0 {
			who.walk(spot(i), a.now)
		}
	}
}

func (a *stage) person(art string, x float64) *actor {
	return &actor{puppet: a.kit.puppet(art), x: x, trip: trip{from: x, to: x}, came: a.now, pose: a.breathing(art, int(x)), calm: a.calm}
}

func (a *stage) swing() {
	hero, art := a.people[0], a.blow.art
	a.blow.swinging = true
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
