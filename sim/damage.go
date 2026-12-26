package sim

import "slices"

// All damage has a type. Only true damage does anything by itself: the others are there so
// that something else can care about them, such as water and fire. Nobody's weak to any of
// them, or resists them.

// DamageType is what kind of damage something does.
type DamageType string

const (
	Physical   DamageType = "physical" // unless it says it's something else
	Fire       DamageType = "fire"
	Poison     DamageType = "poison"
	TrueDamage DamageType = "true" // nothing can reduce it
)

var damageTypes = []DamageType{Physical, Fire, Poison, TrueDamage}

// Known is whether it means anything.
func (t DamageType) Known() bool { return slices.Contains(damageTypes, t) }

// softened is damage to someone, after whatever protects them. It never stops all of it.
func (f *Fight) softened(who Subject, n Sum, t DamageType) Sum {
	hit, less := n.total(), f.adding(who, DamageStopped, 1).whose(theirs(who))
	if hit <= 0 || t == TrueDamage {
		return n
	}
	return n.with(Part{max(1, hit-less.total()) - hit, less.names()})
}

// theirs is whose something is, for whoever's being hit.
func theirs(who Subject) string {
	if who == You {
		return "your"
	}
	return "their"
}

// exposure is what makes someone easier to hurt.
func (f *Fight) exposure(who Subject) Sum { return f.adding(who, DamageTaken, 1).whose(theirs(who)) }

// stops is whether something of someone's stops a whole attack, which uses it up.
func (f *Fight) stops(who Subject) bool {
	if !f.useOne(who, aegis) {
		return false
	}
	f.tell(who, Event{Kind: HitStopped})
	return true
}

// useOne uses up a stack of an aura with an effect, if someone has one.
func (f *Fight) useOne(who Subject, id EffectID) bool {
	for _, a := range f.Auras(who) {
		if a.has(id) {
			return f.spend(who, a.ID, 1, true) > 0
		}
	}
	return false
}

// prick is what it costs someone to hit whoever has thorns. It isn't a hit itself.
func (f *Fight) prick(who Subject, n int) {
	was := f.cause
	f.cause = "Thorns"
	f.hurt(who, n, Physical)
	f.cause = was
}

// healing is how much of some healing someone gets.
func (f *Fight) healing(who Subject, n int) int {
	if f.Has(who, sickly) {
		return (n + 1) / 2
	}
	return n
}

// stands is whether someone can't be moved against their will.
func (f *Fight) stands(who Subject) bool {
	if !f.Has(who, unshaken) {
		return false
	}
	f.tell(who, Event{Kind: EnemyStood})
	return true
}

// stuck is whether an enemy can't move itself.
func (f *Fight) stuck(e Enemy) bool { return f.Has(e.num, pinned) && !e.At.Waiting() }

// staysPut says so, if that's stopped it from moving.
func (f *Fight) staysPut(e Enemy) bool {
	if !f.stuck(e) {
		return false
	}
	f.tell(e.num, Event{Kind: EnemyStuck})
	return true
}

// stuckFor is how many more turns that'll last.
func (f *Fight) stuckFor(e Enemy) int {
	n := 0
	for _, a := range f.Auras(e.num) {
		if a.has(pinned) {
			n = max(n, a.Left)
		}
	}
	return n
}
