package sim

import (
	"slices"
)

// AuraID names a condition, such as "burning".
type AuraID string

// Exhausted is what too much Strain turns into.
const Exhausted AuraID = "exhausted"

// EffectID names something an aura does, such as "burning". Look for effects
// rather than auras, because many auras can share one.
type EffectID string

// Effect is one thing an aura can do. The aura says how strongly.
type Effect struct {
	ID   EffectID
	Name string

	text      string // with {n} for how strong it is
	adds      Stat
	losesTurn bool
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageTaken Stat = "damage_taken"

	MaxHealthLost Stat = "max_health_lost" // a percentage. Only yours, not an enemy's
)

// hooks are the moments an effect, or an aura itself, can react to. Any can be
// nil.
type hooks struct {
	beforeApplied func(*Fight, Subject, moment) bool // false stops it
	onApplied     hook                               // they have it now, and didn't before
	onTurn        hook                               // as each of your turns starts
	onHurting     hook                               // an enemy that has it has just got an attack past your block
	beforeRemoved hook                               // the last of it is about to go, but still counts
	afterRemoved  hook                               // it's gone
}

func (h hooks) any() bool {
	return h.beforeApplied != nil || h.onApplied != nil || h.onTurn != nil || h.onHurting != nil || h.beforeRemoved != nil || h.afterRemoved != nil
}

type hook func(*Fight, Subject, moment)

func (h hook) run(f *Fight, who Subject, m moment) {
	if h != nil {
		h(f, who, m)
	}
}

// moment is what a hook gets to know.
type moment struct {
	stacks int
	amount int    // the effect's strength, for every stack
	why    ending // only when it's being removed
}

// ending is why an aura went away.
type ending string

const (
	ranOut    ending = "time"
	usedUp    ending = "spent"
	cured     ending = "cured"
	died      ending = "death" // whoever had it
	giverDied ending = "giver_died"
)

// Aura is a condition someone can have: a name, how it ends, and what it does.
// docs/auras.md explains how they work.
type Aura struct {
	ID   AuraID
	Name string
	Text string // what it does, but not for how long

	MaxStacks int
	Lasts     int // how many of your turns, or 0 if time doesn't end it

	parts   []part
	spentBy string   // spentByHit, spentByAttack, spentByLosingTurn, or nothing
	held    bool     // ends when the enemy who gave it dies
	card    CardID   // a negative card that each stack puts in your deck as a fight starts
	cards   []CardID // ones from the ground that each stack puts in your deck, for one fight
	ends    string   // atRest or atRunEnd, if it outlasts the fight. On enemies, nothing does
}

const (
	spentByHit        = "hit"    // that they take
	spentByAttack     = "attack" // that you play
	spentByLosingTurn = "lost_turn"

	atRest   = "rest"
	atRunEnd = "run"
)

// part is an effect and how strong it is. An aura's own hooks are one too.
type part struct {
	Effect
	strength int
}

func (a Aura) adds(s Stat) int {
	n := 0
	for _, p := range a.parts {
		if p.adds == s {
			n += p.strength
		}
	}
	return n
}

func (a Aura) has(id EffectID) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.ID == id })
}

// strength is how much of an effect it has.
func (a Aura) strength(id EffectID) int {
	i := slices.IndexFunc(a.parts, func(p part) bool { return p.ID == id })
	if i < 0 {
		return 0
	}
	return a.parts[i].strength
}

// Outlasts says whether you'd still have it when a fight is over.
func (a Aura) Outlasts() bool { return a.ends != "" }

func (a Aura) losesTurn() bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.losesTurn })
}

func (id EffectID) Known() bool {
	return slices.ContainsFunc(loaded.effects, func(e Effect) bool { return e.ID == id })
}

func (id AuraID) Known() bool { _, ok := loaded.auras[id]; return ok }

// Kind looks up an aura's definition.
func (id AuraID) Kind() Aura { return lookup(loaded.auras, id, "aura") }
