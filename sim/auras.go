package sim

import (
	"fmt"
	"slices"
	"strings"
)

// AuraID names a condition, such as "burning".
type AuraID string

// AuraStack is an aura someone starts a fight with.
type AuraStack struct {
	Aura   AuraID
	Stacks int
}

// OpeningAuras are the extra conditions of a fight. The shared ones
// apply even to enemies summoned after the first turn.
type OpeningAuras struct {
	Yours      []AuraStack
	Auras      [][]AuraStack // one list per starting enemy
	AllEnemies []AuraStack
}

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
	onceATurn bool     // what it does at a moment, it only does the first time each turn
	order     int      // effects happen in the order they're written in
	harms     bool     // it's bad for whoever has it
	own       ownSigns // what it does in signs, if they can't be worked out
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageTaken Stat = "damage_taken"

	BloodiedDamage Stat = "bloodied_damage"  // per full quarter lost by the attacker
	WindupDamage   Stat = "windup_damage"    // per turn before a slow attack lands
	DrawnOutDamage Stat = "drawn_out_damage" // to quick attacks, per turn the fight has lasted
	ExtraTurns     Stat = "extra_turns"      // extra time for a slow attack, without delay debt
	Shelter        Stat = "shelter"          // a percentage off hits on whoever's behind them

	// These are only yours, and not an enemy's.
	HeldDamage     Stat = "held_damage" // per turn a card stayed in hand
	BreathLost     Stat = "breath_lost"
	MaxHealthLost  Stat = "max_health_lost" // a percentage
	TiredDamage    Stat = "tired_damage"    // to your attacks, for every 2 full pips
	BreakDamage    Stat = "break_damage"    // what each of your blows counts for, towards breaking an attack
	StrikeDamage   Stat = "strike_damage"   // to strikes
	AttackDiscount Stat = "attack_discount" // off an attack's cost, for every one you've played this turn
	Spread         Stat = "spread"          // a percentage of what you do to one enemy, for the ones beside them
	ExtraPips      Stat = "extra_pips"      // on your exertion bar
	HandSize       Stat = "hand_size"       // how many more cards you can hold as a turn starts
)

var stats = []Stat{DamageDealt, DamageTaken, BloodiedDamage, WindupDamage, DrawnOutDamage, ExtraTurns, Shelter, HeldDamage, BreathLost, MaxHealthLost, TiredDamage, BreakDamage, StrikeDamage, AttackDiscount, Spread, ExtraPips, HandSize}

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
	harms   bool     // it's bad for whoever has it, whatever its effects are
	ends    string   // atRest, atLevelEnd, or atRunEnd, if it outlasts the fight. On enemies, nothing does
}

const (
	spentByHit        = "hit"    // that they take
	spentByAttack     = "attack" // that you play
	spentByLosingTurn = "lost_turn"

	atRest     = "rest"
	atLevelEnd = "level" // when you go down to the next one
	atRunEnd   = "run"
)

// part is an effect and how strong it is. An aura's own hooks are one too.
type part struct {
	Effect
	strength int
}

// text is what it does, as strongly as it does it.
func (p part) text() string { return strings.ReplaceAll(p.Effect.text, "{n}", fmt.Sprint(p.strength)) }

// onlyAdds is whether all it does is add to numbers.
func (a Aura) onlyAdds() bool {
	return a.card == "" && len(a.cards) == 0 && !slices.ContainsFunc(a.parts, func(p part) bool { return p.adds == "" })
}

// scaledText shows the total, with every stack counted. If it does anything besides adding
// to numbers, it all stays as it is for one stack, so the text never mixes the two.
func (a Aura) scaledText(stacks int) string {
	text := a.Text
	if !a.onlyAdds() {
		return text
	}
	for _, p := range a.parts {
		one := p.text()
		p.strength *= min(stacks, a.MaxStacks)
		text = strings.Replace(text, one, p.text(), 1)
	}
	return text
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
