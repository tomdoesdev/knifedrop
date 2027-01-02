package fight

import (
	"fmt"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
)

// You is the player's side. Enemies use their own ID.
const you ID = 0

// A trigger is one moment. Values travel down a call chain, so a response
// never becomes a second attack simply because its effect deals damage.
// Hold an enemy by ID here, because any effect can summon or end the fight.
type trigger struct {
	when           string
	self           ID // whose moment it is, when it isn't everyone's
	foe            ID // the enemy it's about, if there is one
	passed         ID // the one that it changed places with, for crossed
	amount, parent int
	card           copyID
	dice           []result
	as             standing
}

// A standing is what the dice behind a moment have done.
type standing int

const (
	havePaid   standing = iota // for the card
	haveLanded                 // and nothing else yet
	wereHeld                   // since your last turn, and not spent
)

// A listener is one effect, what it belongs to, and whose side that is on.
// Players see the source, which for a hidden aura is whoever has it.
type listener struct {
	effectKey
	from               origin
	owner, source      ID
	by                 ID // the side behind it, which for an aura is who gave it
	effect             core.Effect
	stacks             int
	requiresActiveAura bool    // lifecycle hooks can still answer after removal
	roll               *result // read-only snapshot of this listener's roll, if any
}

// Some moments belong to one side. Everyone hears the others.
func (at trigger) heard(side ID) bool { return core.HookOf(at.when).Everyone || at.self == side }

// Freeze the audience before applying the first effect. Card and payment
// order come first, then owned gear and your auras. Then each enemy, with its
// own effects before its auras. An aura can be waiting for the next attack.
func (t *Resolver) listeners(at trigger) []listener {
	list := audience{when: at.when}
	if at.heard(you) {
		t.yours(&list, at)
	}
	for _, e := range t.Combat.Foes {
		if at.heard(e.ID) && (e.HP > 0 || at.when == "died") {
			list.owner = e.ID
			list.collect(origin{"enemies", e.Key}, effectKey{ID: e.ID}, t.Pack.Enemies[e.Key].Effects)
			list.auras(t.Pack, e.Auras)
		}
	}
	return slices.DeleteFunc(list.listeners, func(l listener) bool { return t.currentAttack.waiting[l.ID] })
}

func (t *Resolver) yours(list *audience, at trigger) {
	list.collect(origin{"cards", t.Hero.Face(at.card, t.Pack)}, effectKey{ID: at.card.ID}, t.Hero.Card(at.card, t.Pack).Effects)
	for i := range at.dice {
		list.die(t.Pack, &at.dice[i], at.as)
	}
	for _, g := range t.Hero.Working(t.Pack.Classes[t.Class]) {
		list.collect(origin{"gear", g.Key}, effectKey{ID: g.ID}, t.Pack.Gear[g.Key].Effects)
	}
	list.auras(t.Pack, t.Combat.Auras)
}

type audience struct {
	when      string
	lifecycle bool // the aura hears its own lifecycle even after removal
	owner     ID
	listeners []listener
}

func (a *audience) collect(from origin, of effectKey, defs []core.Effect) {
	for i, e := range defs {
		if e.When == a.when {
			of.Index = i
			a.listeners = append(a.listeners, listener{effectKey: of, from: from, owner: a.owner, by: a.owner, source: of.ID, effect: e, stacks: 1})
		}
	}
}

// A die brings its binding, and then the enchant on the face that's up. An
// enchant only works on a die that you spend, apart from what it does because
// you held the die.
func (a *audience) die(p *core.Pack, r *result, as standing) {
	first := len(a.listeners)
	a.collect(origin{"bindings", r.Die.Binding}, effectKey{ID: r.Die.ID}, p.Bindings[r.Die.Binding].Effects)
	if as == havePaid || as == wereHeld && a.when == "held" {
		a.collect(origin{"enchants", r.Enchant()}, effectKey{ID: r.Die.ID, Face: r.Face}, p.Enchants[r.Enchant()].Effects)
	}
	for i := range a.listeners[first:] {
		a.listeners[first+i].roll = r // a die you borrowed can pay twice
	}
}

// Auras have their own start of the turn, before anything else.
func (a *audience) auras(p *core.Pack, list []state.Aura) {
	if a.when == "turn" {
		return
	}
	for _, x := range list {
		a.aura(p, x)
	}
}

func (a *audience) aura(p *core.Pack, x state.Aura) {
	def, first := p.Auras[x.Key], len(a.listeners)
	a.collect(origin{"auras", x.Key}, effectKey{ID: x.ID}, def.Effects)
	for i := range a.listeners[first:] {
		l := &a.listeners[first+i]
		l.stacks, l.by = x.Stacks, x.From
		l.requiresActiveAura = !a.lifecycle
		if def.Hidden {
			l.source = a.owner
		}
	}
}

// Refresh and removal may change the next audience, but never insert a
// response into this one. Everything stops as soon as the fight is over.
func (t *Resolver) react(at trigger) error {
	if t.over() {
		return nil
	}
	return t.dispatch(at, t.listeners(at))
}

// All responses to a moment share one budget, including nested moments.
// An enemy response makes the chain compulsory even if the player began it.
type reactionChain struct {
	answers  int
	provoked bool
}

func (c *reactionChain) admit(by ID) bool {
	c.answers++
	c.provoked = c.provoked || by != you
	return c.answers <= 256
}

// Only the outermost dispatch owns the chain. Discard it on errors too, so
// the next independent trigger starts with its full budget.
func (t *Resolver) dispatch(at trigger, list []listener) error {
	if t.chain == nil {
		t.chain = &reactionChain{}
		defer func() { t.chain = nil }()
	}
	for _, l := range list {
		if !t.ready(at, l) || !t.countMoment(l) || t.limitReached(l) {
			continue
		}
		if err := t.respondTo(at, l); err != nil {
			// Preserve each nested trigger in a failing reaction chain.
			return fmt.Errorf("%s on %s: %w", l.name(), at.when, err)
		}
	}
	return nil
}

// An earlier response can end the fight, remove an aura, change a check or
// kill the enemy that was about to answer.
func (t *Resolver) ready(at trigger, l listener) bool {
	if t.over() || l.requiresActiveAura && !t.active(l.ID) || l.effect.Often() == 1 && t.limitReached(l) {
		return false
	}
	return (l.owner == you || at.when == "died" || t.alive(l.owner)) && t.allowed(at, l)
}

func (t *Resolver) over() bool { return t.Combat == nil }
func (t *Resolver) alive(id ID) bool {
	return id == you && !t.over() || t.Combat.Health(id) > 0
}

// Everyone's first answer and all that follows from it share one limit. A
// card that never ends is refused, and the player can choose another. That's
// no help if an enemy is part of it, or at the end of a turn. There, the rest
// is left out instead.
func (t *Resolver) respondTo(at trigger, l listener) error {
	if !t.chain.admit(l.by) {
		return t.endless(l)
	}
	at, l = t.latest(at, l)
	req, err := t.request(at, l, at.amount)
	if err != nil || req.Empty() {
		return err
	}
	who := t.reached(at, l, req)
	if !slices.ContainsFunc(who, func(id ID) bool { return t.works(l, req, id) }) {
		t.stay(at, l, req.Op, who)
		return nil // it didn't happen, so it doesn't count against a limit
	}
	t.markUsed(l)
	if err := t.carry(at, l, req, who); err != nil {
		return err
	}
	return t.fadeAfterUse(l, req.Amount, at.parent)
}

// Latest looks again at what an earlier answer to the same moment can change.
// That's the stacks of an aura, and the number on a die you held.
func (t *Resolver) latest(at trigger, l listener) (trigger, listener) {
	if _, now := t.find(l.ID); now != nil {
		l.stacks = now.Stacks
	}
	if at.when == "held" {
		at = t.stillHeld(l.roll.ID, at.parent)
	}
	return at, l
}

// Leave out a failed operation if the player has no other choice.
// A fight must never get stuck on it.
func (t *Resolver) request(at trigger, l listener, amount int) (core.Request, error) {
	// Only Lua can inspect the hand, dice and enemies. A shared effect
	// can select a script even when the listener names none directly.
	scripted := t.Pack.Meaning(l.effect).Script != ""
	var see core.Sight
	if scripted {
		see = t.sight(at, l)
	}
	req, err := t.Pack.Operation(l.effect, amount, see)
	if err != nil && (t.forced || l.by != you) {
		t.leaveOut(l, err)
		return core.Request{}, nil
	}
	req.Amount = t.strength(l, req, scripted)
	return req, err
}

// Each stack repeats the base amount. A script has already seen the
// stacks, so scaling its answer again would count them twice.
func (t *Resolver) strength(l listener, req core.Request, scripted bool) int {
	if req.Op == "aura" {
		req.Amount = max(1, req.Amount)
	}
	if near := l.effect.Near; near.Add > 0 {
		req.Amount = l.effect.With(req.Amount, t.Pack.Near(l.effect, t.Hero.Beside(l.ID, t.Pack)))
	}
	if !l.effect.Flat && !scripted {
		req.Amount *= l.stacks
	}
	return req.Amount
}

// Reached leaves out the dead, and anyone this can't happen to.
func (t *Resolver) reached(at trigger, l listener, req core.Request) []ID {
	var hidden []ID
	who := slices.DeleteFunc(t.reach(at, l, req), func(id ID) bool {
		if !t.alive(id) || req.Op == "drain" && id == l.by {
			return true
		}
		if t.Preview.hidden(id) {
			hidden = append(hidden, id)
		}
		return !t.suits(id, req.Op)
	})
	if len(hidden) != 0 {
		t.previewUse(at, l, req, hidden, who)
	}
	return who
}

// Suits says if an operation can happen to someone. Only the player has cards
// and dice, whoever a script names. Some things need its move or its guard to allow them.
func (t *Resolver) suits(id ID, op string) bool {
	switch core.ActionOf(op).Side {
	case "player":
		return id == you
	case "enemy":
		e := t.Combat.Foe(id)
		return e != nil && t.allows(e, op)
	}
	return true
}

// Works says if an operation would change anything for someone.
func (t *Resolver) works(l listener, req core.Request, id ID) bool {
	switch req.Op {
	case "heal":
		hp, full := t.health(id)
		return *hp < full
	case "cleanse":
		return len(t.curable(id, req.Aura)) > 0
	case "aura":
		return t.welcome(id, l.by, req.Aura)
	case "draw":
		return t.canDraw(l, req.Amount)
	case "roll":
		return t.diceLeft() > 0
	case "push":
		return t.free(id, t.rank(id)+1)
	case "pull":
		return t.free(id, t.rank(id)-1)
	case "swap":
		return t.free(id, req.Place)
	}
	return true
}

// A forecast doesn't know how many cards a hidden draw has left you. That
// only matters for something that can be used up.
func (t *Resolver) canDraw(l listener, amount int) bool {
	b := t.Combat
	if p := t.Preview; p != nil && p.changed {
		t.maySpend(l, amount)
		return true
	}
	return b.Ended || len(b.Hand) < t.Pack.Rules.MaxHand && len(b.Draw)+len(b.Discard) > 0
}

func (t *Resolver) carry(at trigger, l listener, req core.Request, who []ID) error {
	for _, to := range who {
		if !t.alive(to) {
			continue
		}
		if err := req.Apply(reaction{t, at, l, to}); err != nil {
			return err
		}
	}
	return nil
}

func (t *Resolver) endless(l listener) error {
	if !t.forced && !t.chain.provoked {
		return errEndless
	}
	t.leaveOut(l, errEndless)
	return nil
}

// Reach turns the owner's choice into identities, the player first and then
// the enemies from front to back.
func (t *Resolver) reach(at trigger, l listener, req core.Request) []ID {
	e := l.effect
	e.Op = req.Op // a script only now says what it does
	switch e.Reaches() {
	case "rank":
		return t.at(e.Rank)
	case "self":
		return []ID{l.owner}
	case "passed":
		return []ID{at.passed}
	case "player":
		return []ID{you}
	case "target":
		return t.opposite(at, l.owner)
	case "others":
		except := []ID{l.owner, t.aimed(at, l.owner)}
		return slices.DeleteFunc(t.line(), func(id ID) bool { return slices.Contains(except, id) })
	case "all":
		return append([]ID{you}, t.line()...)
	}
	return t.line()
}

// Everything an enemy has is aimed at the player.
func (t *Resolver) aimed(at trigger, owner ID) ID {
	if owner != you {
		return you
	}
	return at.foe
}

// A card without a target still sets off equipment that wants one.
func (t *Resolver) opposite(at trigger, owner ID) []ID {
	if owner == you && at.foe == 0 {
		return nil
	}
	return []ID{t.aimed(at, owner)}
}

func (t *Resolver) active(id ID) bool {
	_, now := t.find(id)
	return now != nil
}
