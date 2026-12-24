package sim

import (
	"fmt"
	"slices"
	"strings"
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
	onceATurn bool // what it does at a moment, it only does the first time each turn
	order     int  // effects happen in the order they're written in
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageTaken Stat = "damage_taken"

	// These are only yours, and not an enemy's.
	MaxHealthLost  Stat = "max_health_lost" // a percentage
	TiredDamage    Stat = "tired_damage"    // to your attacks, for every 2 full pips
	BreakDamage    Stat = "break_damage"    // what each of your blows counts for, towards breaking an attack
	StrikeDamage   Stat = "strike_damage"   // to strikes
	AttackDiscount Stat = "attack_discount" // off an attack's cost, for every one you've played this turn
	Spread         Stat = "spread"          // a percentage of what you do to one enemy, for the ones beside them
)

var stats = []Stat{DamageDealt, DamageTaken, MaxHealthLost, TiredDamage, BreakDamage, StrikeDamage, AttackDiscount, Spread}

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
	Lasts     int  // how many of your turns, or 0 if time doesn't end it
	pauses    bool // a turn you spend catching your breath doesn't count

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

// text is what it does, as strongly as it does it.
func (p part) text() string { return strings.ReplaceAll(p.Effect.text, "{n}", fmt.Sprint(p.strength)) }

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
