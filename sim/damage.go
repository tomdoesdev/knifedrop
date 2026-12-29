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

// Both sides apply exposure first, then Protection. Track the reduction
// separately because on_guarded counts Protection alongside block.
func (f *Fight) incoming(who Subject, outgoing Sum, t DamageType) (Sum, int) {
	if len(outgoing) == 0 {
		return nil, 0
	}
	raw := outgoing.with(f.exposure(who)...)
	hit := f.softened(who, raw, t)
	return hit, max(0, raw.total()-hit.total())
}

// softened is damage to someone, after whatever protects them. It never stops all of it.
func (f *Fight) softened(who Subject, n Sum, t DamageType) Sum {
	return n.lessened(f.adding(who, DamageStopped).whose(theirs(who)), t)
}

// weakened is damage someone's about to do, after whatever makes their hits smaller. It works the
// same way, but it belongs to whoever's hitting.
func (f *Fight) weakened(who Subject, n Sum, t DamageType) Sum {
	return n.lessened(f.adding(who, DamageLost), t)
}

// lessened always leaves at least 1, and does nothing to true damage.
func (n Sum) lessened(less Sum, t DamageType) Sum {
	hit := n.total()
	if hit <= 0 || t == TrueDamage {
		return n
	}
	return n.with(Part{max(1, hit-less.total()) - hit, less.names()})
}

// theirs is whose something is, for whoever's being hit.
func theirs(who Subject) string {
	return pick(who == You, "your", "their")
}

// exposure is what makes someone easier to hurt.
func (f *Fight) exposure(who Subject) Sum { return f.adding(who, DamageTaken).whose(theirs(who)) }

// stops is whether something of someone's stops a whole attack, which uses it up.
func (f *Fight) stops(who Subject) bool {
	if !f.stopped(who, beforeHurt) {
		return false
	}
	f.impact(who, Event{Kind: HitStopped})
	return true
}

// Return one combined amount so protection applies only once. The
// contributing Lua auras name the damage even if their holder died.
func (f *Fight) returnDamage(who Subject, why Sum) {
	if len(why) == 0 {
		return
	}
	defer f.leave(f.enterReaction(When(DamageReturned), ""))
	was := f.cause
	defer func() { f.cause = was }()
	f.cause = why.names()
	f.hurt(who, why.total(), Physical)
}

// healing is how much of some healing someone gets.
func (f *Fight) healing(who Subject, n int) int {
	return max(0, n-f.asks(who, beforeHeal, moment{size: n}).total())
}

// stuck is whether an enemy can't move itself.
func (f *Fight) stuck(e Enemy) bool { return f.wouldStop(e.num, beforeStep) && !e.At.Waiting() }

// staysPut says so, if that's stopped it from moving.
func (f *Fight) staysPut(e Enemy) bool {
	if e.At.Waiting() || !f.stopped(e.num, beforeStep) {
		return false
	}
	f.tell(e.num, Event{Kind: EnemyStuck})
	return true
}

// stuckFor is how many more turns that'll last.
func (f *Fight) stuckFor(e Enemy) int {
	n := 0
	for _, a := range f.Auras(e.num) {
		if a.listens(beforeStep) {
			n = max(n, a.Left)
		}
	}
	return n
}
