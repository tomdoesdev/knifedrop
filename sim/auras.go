package sim

import (
	"fmt"
	"slices"
)

// AuraID names a condition, such as "burning".
type AuraID string

// Overexertion is the one aura the rules give out themselves.
const Overexertion AuraID = "overexerted"

// Aura is a condition someone can have. docs/auras.md explains how they work.
// Every number is for each stack.
type Aura struct {
	ID   AuraID
	Name string
	Text string // what it does, but not for how long

	Max   int
	Lasts int // how many of your turns, or 0 for the rest of the fight

	DamageDealt int
	DamageTaken int
	Hurts       int // each turn, whatever block there is
	LosesTurn   bool

	spentWhenHit bool
	held         bool // ends when the enemy who gave it dies
}

// described is for whatever gives it out. Once someone has it, the time left
// matters more.
func (a Aura) described() string {
	if a.Lasts == 0 {
		return a.Text
	}
	return fmt.Sprintf("%s for %d turns", a.Text, a.Lasts)
}

var auras map[AuraID]Aura // from sim/content/auras.lua

func (id AuraID) Known() bool { _, ok := auras[id]; return ok }

func (id AuraID) Aura() Aura {
	a, ok := auras[id]
	if !ok {
		panic("no such aura: " + string(id))
	}
	return a
}

// Subject is someone who can have auras: You, or an enemy, counting from 1.
type Subject int

const You Subject = 0

// source is what gave someone an aura. It's empty for the rules themselves.
type source struct {
	name  string // a card, an item, or an adventurer
	enemy Subject
}

// grant is one source's part in an aura. They're all kept apart, so using up
// one source's part can leave another's.
type grant struct {
	on     Subject
	aura   AuraID
	from   source
	stacks int
	left   int // turns, or 0 for the rest of the fight
}

// Stacks is how many of an aura someone has, up to its limit.
func (f *Fight) Stacks(who Subject, id AuraID) int {
	n := 0
	for _, g := range f.grants {
		if g.on == who && g.aura == id {
			n += g.stacks
		}
	}
	return min(n, id.Aura().Max)
}

// AuraOn is an aura as someone sees it, with every source added together.
type AuraOn struct {
	Aura
	Stacks int
	Left   int // turns until the last of it ends, or 0 for the rest of the fight
}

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
		on = append(on, AuraOn{g.aura.Aura(), f.Stacks(who, g.aura), g.left})
	}
	return on
}

// total adds up what someone's auras do.
func (f *Fight) total(who Subject, does func(Aura) int) int {
	n := 0
	for _, a := range f.Auras(who) {
		n += a.Stacks * does(a.Aura)
	}
	return n
}

func (f *Fight) extraDealt(who Subject) int {
	return f.total(who, func(a Aura) int { return a.DamageDealt })
}

func (f *Fight) extraTaken(who Subject) int {
	return f.total(who, func(a Aura) int { return a.DamageTaken })
}

// losesTurn finds the aura that will cost an enemy its next action, if any.
func (f *Fight) losesTurn(e Enemy) (Aura, bool) {
	for _, a := range f.Auras(e.num) {
		if a.LosesTurn {
			return a.Aura, true
		}
	}
	return Aura{}, false
}

// SetAura gives someone an aura before a fight gets going.
func (f *Fight) SetAura(who Subject, id AuraID, stacks int) { f.put(who, id, source{}, stacks) }

func (f *Fight) put(who Subject, id AuraID, from source, stacks int) {
	if stacks <= 0 {
		return
	}
	i := slices.IndexFunc(f.grants, func(g grant) bool { return g.on == who && g.aura == id && g.from == from })
	if i < 0 {
		i = len(f.grants)
		f.grants = append(f.grants, grant{on: who, aura: id, from: from})
	}
	g, a := &f.grants[i], id.Aura()
	g.stacks, g.left = min(g.stacks+stacks, a.Max), a.Lasts
}

// giveAura is for cards, items, abilities, and enemies.
func (f *Fight) giveAura(who Subject, id AuraID, stacks int) {
	if stacks <= 0 {
		return
	}
	f.put(who, id, f.source, stacks)
	amount := f.Stacks(who, id)
	if id.Aura().Max == 1 {
		amount = 0 // there's only ever one, so it isn't worth saying
	}
	f.emit(Event{Kind: AuraGained, Name: f.nameOf(who), Text: id.Aura().Name, Amount: amount})
}

// spend uses up stacks, starting with whichever would have ended first.
func (f *Fight) spend(who Subject, id AuraID, stacks int) (spent int) {
	for ; spent < stacks; spent++ {
		first := -1
		for i, g := range f.grants {
			if g.on == who && g.aura == id && (first < 0 || g.left > 0 && (f.grants[first].left == 0 || g.left < f.grants[first].left)) {
				first = i
			}
		}
		if first < 0 {
			break
		}
		if f.grants[first].stacks--; f.grants[first].stacks == 0 {
			f.grants = slices.Delete(f.grants, first, first+1)
		}
	}
	return spent
}

// spendAloud also says so if that was the last of it.
func (f *Fight) spendAloud(who Subject, id AuraID, stacks int) int {
	spent := f.spend(who, id, stacks)
	if spent > 0 && f.Stacks(who, id) == 0 {
		f.auraEnded(who, id)
	}
	return spent
}

func (f *Fight) auraEnded(who Subject, id AuraID) {
	f.emit(Event{Kind: AuraEnded, Name: f.nameOf(who), Text: id.Aura().Name})
}

// wasHit uses up anything that only lasts until a hit.
func (f *Fight) wasHit(who Subject) {
	for _, a := range f.Auras(who) {
		if a.spentWhenHit {
			f.spendAloud(who, a.ID, 1)
		}
	}
}

// endAuras takes away every grant that matches, and says which auras have ended.
func (f *Fight) endAuras(gone func(grant) bool) {
	var lost []grant
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool {
		if gone(g) {
			lost = append(lost, g)
			return true
		}
		return false
	})
	for i, g := range lost {
		again := slices.ContainsFunc(lost[:i], func(o grant) bool { return o.on == g.on && o.aura == g.aura })
		if !again && f.Stacks(g.on, g.aura) == 0 {
			f.auraEnded(g.on, g.aura)
		}
	}
}

// aurasPass happens as your turn starts. Everything that hurts does so, and then
// everything has one less turn to go. It can end the fight.
func (f *Fight) aurasPass() {
	var who []Subject // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		who = append(who, e.num)
	}
	for _, w := range append(who, You) {
		for _, a := range f.Auras(w) {
			if n := a.Stacks * a.Hurts; n > 0 && !f.auraHurts(w, a.Aura, n) {
				break
			}
		}
		if f.Outcome != Ongoing {
			return
		}
	}
	for i := range f.grants {
		if g := &f.grants[i]; g.left > 0 {
			if g.left--; g.left == 0 {
				g.stacks = 0
			}
		}
	}
	f.endAuras(func(g grant) bool { return g.stacks == 0 })
}

// auraHurts says whether they're still alive afterwards.
func (f *Fight) auraHurts(who Subject, a Aura, n int) bool {
	f.emit(Event{Kind: AuraHurt, Name: f.nameOf(who), Text: a.Name, Amount: n})
	if who == You {
		if f.Health -= n; f.Health <= 0 {
			f.finish(Lost)
		}
		return f.Health > 0
	}
	i := f.enemyNumbered(who)
	if f.Enemies[i].Health -= n; f.Enemies[i].Health > 0 {
		return true
	}
	f.kill(i)
	if len(f.Enemies) == 0 {
		f.finish(Won)
	}
	return false
}

// kill takes an enemy out of the fight, with everything it was keeping up.
func (f *Fight) kill(i int) {
	e := f.Enemies[i]
	f.emit(Event{Kind: EnemyDied, Name: e.Name(), Target: e.At})
	f.Enemies = slices.Delete(f.Enemies, i, i+1)
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool { return g.on == e.num })
	f.endAuras(func(g grant) bool { return g.from.enemy == e.num && g.aura.Aura().held })
}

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

// Overexertion is how many stacks you have. They last until the fight ends.
func (f *Fight) Overexertion() int { return f.Stacks(You, Overexertion) }

// Forecast is how much health each enemy would lose to a card or item, before
// anyone else acts. It's worked out by really doing it, to a copy.
func (f *Fight) Forecast(id CardID, target Square) map[Square]int {
	g := f.Copy(0) // enemies' health never depends on what you'd draw
	g.carryOut(id, target)
	lost := map[Square]int{}
	for _, e := range f.Enemies {
		now := 0
		if i := g.enemyNumbered(e.num); i >= 0 {
			now = g.Enemies[i].Health
		}
		if now < e.Health {
			lost[e.At] = e.Health - now
		}
	}
	return lost
}
