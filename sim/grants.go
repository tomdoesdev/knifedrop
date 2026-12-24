package sim

import (
	"slices"
)

// Subject is someone who can have auras: You, or an enemy, counting from 1.
type Subject int

const You Subject = 0

// source is what gave someone an aura. It's empty for the rules themselves.
type source struct {
	name  string // a card, an item, an adventurer, or another aura
	enemy Subject
}

// grant is one source's part in an aura. They're all kept apart, so using up
// one source's part can leave another's.
type grant struct {
	on     Subject
	aura   AuraID
	from   source
	stacks int
	left   int // turns, 0 if time doesn't end it, or expired
}

const expired = -1

// endsBefore is whether time would end one grant before another.
func (g grant) endsBefore(o grant) bool { return g.left > 0 && (o.left == 0 || g.left < o.left) }

// countDown takes away a turn, unless time doesn't end it.
func (g *grant) countDown() {
	if g.left <= 0 {
		return
	}
	if g.left--; g.left == 0 {
		g.left = expired
	}
}

// heldAura is one aura that someone has, whichever grants are keeping it up.
type heldAura struct {
	who Subject
	id  AuraID
}

func (h heldAura) keptBy(g grant) bool { return g.on == h.who && g.aura == h.id }

// Stacks is how many of an aura someone has, up to its limit.
func (f *Fight) Stacks(who Subject, id AuraID) int {
	n := 0
	for _, g := range f.grants {
		if g.on == who && g.aura == id {
			n += g.stacks
		}
	}
	return min(n, id.Kind().MaxStacks)
}

// AuraOn is an aura as someone sees it, with every source added together.
type AuraOn struct {
	Aura
	Stacks int
	Left   int // turns until the last of it ends, or 0 for the rest of the fight
}

// Adds is how much an aura adds to a number, with every stack counted.
func (a AuraOn) Adds(s Stat) int { return a.Stacks * a.adds(s) }

// Explain is what it's doing to whoever has it, with every stack counted if they add up.
func (a AuraOn) Explain() string { return a.scaledText(a.Stacks) }

// Auras lists what someone has, oldest first.
func (f *Fight) Auras(who Subject) []AuraOn {
	var on []AuraOn
	for _, g := range f.grants {
		if g.on != who {
			continue
		}
		if i := slices.IndexFunc(on, func(a AuraOn) bool { return a.ID == g.aura }); i >= 0 {
			on[i].Left = max(on[i].Left, g.left)
			continue
		}
		on = append(on, AuraOn{g.aura.Kind(), f.Stacks(who, g.aura), g.left})
	}
	return on
}

// Has says whether any of someone's auras has an effect. The rest of the game
// should ask this, and not where the effect came from.
func (f *Fight) Has(who Subject, id EffectID) bool {
	return slices.ContainsFunc(f.grants, func(g grant) bool { return g.on == who && g.aura.Kind().has(id) })
}

// extra is what someone's auras add to a number.
func (f *Fight) extra(who Subject, s Stat) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Adds(s)
	}
	return n
}

// as does something in someone's name, so any auras it gives out know where they
// came from.
func (f *Fight) as(from source, do func()) {
	was := f.source
	f.source = from
	do()
	f.source = was
}

// SetAura gives someone an aura they start the fight with, so nothing reacts.
func (f *Fight) SetAura(who Subject, id AuraID, stacks int) {
	f.put(who, id, source{}, stacks)
	if who == You || id.Kind().adds(ExtraTurns) == 0 {
		return
	}
	// Fixed starts and scenario setups already have a clock. Adjust it
	// by the change in wind-up so multiple sources respect the stack cap.
	if i := f.enemyNumbered(who); i >= 0 {
		e := &f.Enemies[i]
		before := e.extraWindup(e.move())
		e.slowBy = f.extra(who, ExtraTurns)
		e.left += e.extraWindup(e.move()) - before
	}
}

func (f *Fight) put(who Subject, id AuraID, from source, stacks int) {
	if stacks <= 0 {
		return
	}
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.on == who && g.aura == id && g.from == from })
	if i < 0 {
		i = len(f.grants)
		f.grants = append(f.grants, grant{on: who, aura: id, from: from})
	}
	g, a := &f.grants[i], id.Kind()
	if g.left == expired {
		g.stacks = 0 // it was about to go, so this is a new one
	}
	g.stacks, g.left = min(g.stacks+stacks, a.MaxStacks), a.Lasts
}

// giveAura is for cards, items, abilities, enemies, and other auras.
func (f *Fight) giveAura(who Subject, id AuraID, stacks int) {
	f.gain(who, id, f.source, stacks, func() {
		amount := f.Stacks(who, id)
		if id.Kind().MaxStacks == 1 {
			amount = 0 // there's only ever one, so it isn't worth saying
		}
		f.tell(who, Event{Kind: AuraGained, Text: id.Kind().Name, Amount: amount})
	})
}

// gain asks whether someone can have an aura, gives it to them, and lets it
// react. say puts it in the log.
func (f *Fight) gain(who Subject, id AuraID, from source, stacks int, say func()) {
	if stacks <= 0 || !f.here(who) {
		return
	}
	a := id.Kind()
	if f.refuses(who, a, stacks) {
		f.tell(who, Event{Kind: AuraRefused, Text: a.Name})
		return
	}
	already := f.Stacks(who, id) > 0
	f.put(who, id, from, stacks)
	say()
	if !already {
		f.react(who, a, onApplied, moment{stacks: f.Stacks(who, id)})
	}
}

// spend uses up stacks, starting with whichever would have ended first. It
// returns how many there were.
func (f *Fight) spend(who Subject, id AuraID, stacks int, aloud bool) int {
	mine := heldAura{who, id}.keptBy
	total := 0
	for _, g := range f.grants {
		if mine(g) {
			total += g.stacks
		}
	}
	if stacks >= total {
		f.spendAll(mine, aloud)
		return total
	}
	for range stacks {
		i := f.firstToEnd(mine)
		if f.grants[i].stacks--; f.grants[i].stacks == 0 {
			f.grants = slices.Delete(f.grants, i, i+1)
		}
	}
	return stacks
}

// spendAll marks the grants before ending them, so that one given again on the
// way out is kept.
func (f *Fight) spendAll(mine func(grant) bool, aloud bool) {
	for i := range f.grants {
		if mine(f.grants[i]) {
			f.grants[i].left = expired
		}
	}
	f.endAuras(usedUp, aloud, func(g grant) bool { return mine(g) && g.left == expired })
}

// firstToEnd is which of the matching grants would run out first, or -1. Any that
// time doesn't end come last.
func (f *Fight) firstToEnd(mine func(grant) bool) int {
	first := -1
	for i, g := range f.grants {
		if mine(g) && (first < 0 || g.endsBefore(f.grants[first])) {
			first = i
		}
	}
	return first
}

// wasHit uses up anything that only lasts until a hit.
func (f *Fight) wasHit(who Subject) {
	for _, a := range f.Auras(who) {
		if a.spentBy == spentByHit {
			f.spend(who, a.ID, 1, true)
		}
	}
}

// cure ends every aura with an effect, whichever auras they are.
func (f *Fight) cure(who Subject, id EffectID) {
	f.endAuras(cured, true, func(g grant) bool { return g.on == who && g.aura.Kind().has(id) })
}

// endAuras takes away every grant that matches. An aura only ends once nothing
// else is keeping it up. Giving it again just before it goes keeps it.
func (f *Fight) endAuras(why ending, aloud bool, gone func(grant) bool) {
	last := f.beforeRemoved(why, gone)
	for _, h := range f.takeGrants(gone) {
		if f.Stacks(h.who, h.id) > 0 {
			continue
		}
		if aloud && f.here(h.who) {
			f.tell(h.who, Event{Kind: AuraEnded, Text: h.id.Kind().Name})
		}
		f.hasGone(h, last[h])
	}
}

// beforeRemoved lets each aura react to losing the last of its grants. It returns
// how each one stood just before that.
func (f *Fight) beforeRemoved(why ending, gone func(grant) bool) map[heldAura]moment {
	last := map[heldAura]moment{}
	for _, g := range slices.Clone(f.grants) { // a reaction can change the real list
		h := heldAura{g.on, g.aura}
		if _, asked := last[h]; asked || !gone(g) || !slices.ContainsFunc(f.grants, h.keptBy) {
			continue
		}
		last[h] = moment{stacks: f.Stacks(h.who, h.id), why: why}
		if !slices.ContainsFunc(f.grants, func(o grant) bool { return h.keptBy(o) && !gone(o) }) {
			f.aboutToGo(h, last[h])
		}
	}
	return last
}

func (f *Fight) aboutToGo(h heldAura, m moment) {
	f.react(h.who, h.id.Kind(), beforeRemoved, m)
	if m.why == ranOut {
		f.react(h.who, h.id.Kind(), onTimeUp, m)
	}
}

func (f *Fight) hasGone(h heldAura, m moment) {
	f.react(h.who, h.id.Kind(), afterRemoved, m)
	if m.why == giverDied {
		f.react(h.who, h.id.Kind(), onGiverDied, m)
	}
}

// takeGrants removes every grant that matches, and returns the auras they were
// part of.
func (f *Fight) takeGrants(gone func(grant) bool) []heldAura {
	var lost []heldAura
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool {
		if !gone(g) {
			return false
		}
		if h := (heldAura{g.on, g.aura}); !slices.Contains(lost, h) {
			lost = append(lost, h)
		}
		return true
	})
	return lost
}

// aurasPass happens as your turn starts. Everything that acts each turn does so,
// and then everything has one less turn to go. It can end the fight.
func (f *Fight) aurasPass() {
	var who []Subject // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		who = append(who, e.num)
	}
	for _, w := range append(who, You) {
		if f.aurasAct(w) {
			return
		}
	}
	for i := range f.grants {
		f.grants[i].countDown()
	}
	f.endAuras(ranOut, true, func(g grant) bool { return g.left == expired })
	f.settle()
}

// aurasAct does whatever someone's auras do each turn, and says whether that
// ended the fight.
func (f *Fight) aurasAct(who Subject) bool {
	for _, a := range f.Auras(who) {
		stacks := f.Stacks(who, a.ID)
		if stacks == 0 {
			continue // something else has ended it
		}
		f.react(who, a.Aura, onTurn, moment{stacks: stacks})
		if f.settle() {
			return true
		}
	}
	return false
}

// hurt is damage from an aura. It isn't a hit, so nothing blocks it or adds to
// it.
func (f *Fight) hurt(who Subject, n int) {
	i := f.enemyNumbered(who)
	if n == 0 || i < 0 && (who != You || f.Health <= 0) {
		return
	}
	f.tell(who, Event{Kind: AuraHurt, Text: f.cause, Amount: n})
	if who == You {
		f.Health -= n
	} else if f.Enemies[i].Health -= n; f.Enemies[i].Health <= 0 {
		f.kill(i)
	}
}

func (f *Fight) cryOut(who Subject, n int) {
	f.Threat += n
	f.tell(who, Event{Kind: NoiseMade, Text: f.cause, Amount: n})
}

// here is false for enemies that have died.
func (f *Fight) here(who Subject) bool { return who == You || f.enemyNumbered(who) >= 0 }

func (f *Fight) enemyNumbered(who Subject) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.num == who })
}

// nameOf is empty for you.
func (f *Fight) nameOf(who Subject) string {
	if i := f.enemyNumbered(who); i >= 0 {
		return f.Enemies[i].Name()
	}
	return ""
}
