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
	From   string // what gave it to them, for the player
	Term
}

// Term is how long someone has an aura for. Whatever gives it to them can say. Otherwise,
// it's as long as that aura usually lasts.
type Term struct {
	Turns int   `json:"turns,omitempty"` // how many of your turns, or 0 if time doesn't end it
	Until Until `json:"until,omitempty"` // what else ends it, if anything does
}

// Until is something that ends an aura, apart from time.
type Until string

const (
	untilHit    Until = "hit"    // that they take
	untilAttack Until = "attack" // that you play
	untilDeath  Until = "death"  // of the enemy who gave it to them

	// With these, you still have it when the fight's over. On enemies, nothing lasts that long.
	atRest     Until = "rest"
	atLevelEnd Until = "level" // when you go down to the next one
	atRunEnd   Until = "run"
)

// untils is all of them, and how to say each one.
var untils = map[Until]string{
	untilHit: "until the next hit", untilAttack: "until your next attack", untilDeath: "while whoever gave it lives",
	atRest: "until you rest", atLevelEnd: "until you go down a level", atRunEnd: "for the rest of the run",
}

// Known is whether it means anything.
func (u Until) Known() bool { _, ok := untils[u]; return ok }

// or is the usual one, if this doesn't say.
func (t Term) or(usual Term) Term {
	if t == (Term{}) {
		return usual
	}
	return t
}

// Outlasts says whether you'd still have it when a fight is over.
func (t Term) Outlasts() bool {
	return t.Until == atRest || t.Until == atLevelEnd || t.Until == atRunEnd
}

// words is how to say it after something's name.
func (t Term) words() string {
	switch {
	case t.Turns == 1:
		return " for a turn"
	case t.Turns > 1:
		return fmt.Sprintf(" for %d turns", t.Turns)
	case t.Until != "":
		return " " + untils[t.Until]
	}
	return ""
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

// holder is who has an aura, for one that isn't the same on both.
type holder string

const (
	youHave  holder = "you"
	theyHave holder = "them"
)

// holderOf is which side someone's on.
func holderOf(who Subject) holder {
	if who == You {
		return youHave
	}
	return theyHave
}

// counts is whether something that's only for one side does anything on another. Everything
// does, if it isn't known who has it.
func (s holder) counts(on holder) bool { return s == "" || on == "" || s == on }

// Effect is one thing an aura can do. The aura says how strongly.
type Effect struct {
	ID   EffectID
	Name string

	text      string // with {n} for how strong it is
	adds      Stat
	losesTurn bool
	onceATurn bool       // what it does at a moment, it only does the first time each turn
	after     []EffectID // the ones it has to come after
	order     int        // effects happen in this order, which putInOrder works out
	harms     bool       // it's bad for whoever has it
	only      holder     // whose it does anything for, or nothing if it's the same for anyone
	own       ownSigns   // what it does in signs, if they can't be worked out
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageTaken Stat = "damage_taken"

	DamageStopped  Stat = "damage_stopped"  // from each hit
	DamageReturned Stat = "damage_returned" // to whoever hits them

	BloodiedDamage Stat = "bloodied_damage"  // per full quarter lost by the attacker
	WindupDamage   Stat = "windup_damage"    // per turn before a slow attack lands
	DrawnOutDamage Stat = "drawn_out_damage" // to quick attacks, per turn the fight has lasted
	ExtraTurns     Stat = "extra_turns"      // extra time for a slow attack, without delay debt
	FewerTurns     Stat = "fewer_turns"      // the opposite
	Shelter        Stat = "shelter"          // a percentage off hits on whoever's behind them

	// These are only yours, and not an enemy's.
	HeldDamage     Stat = "held_damage" // per turn a card stayed in hand
	BreathLost     Stat = "breath_lost"
	BreathGained   Stat = "breath_gained"
	MaxHealthLost  Stat = "max_health_lost" // a percentage
	TiredDamage    Stat = "tired_damage"    // to your attacks, for every 2 full pips
	BreakDamage    Stat = "break_damage"    // what each of your blows counts for, towards breaking an attack
	StrikeDamage   Stat = "strike_damage"   // to strikes
	AttackDiscount Stat = "attack_discount" // off an attack's cost, for every one you've played this turn
	Spread         Stat = "spread"          // a percentage of what you do to one enemy, for the ones beside them
	ExtraPips      Stat = "extra_pips"      // on your exertion bar
	HandSize       Stat = "hand_size"       // how many more cards you can hold as a turn starts
)

var stats = []Stat{DamageDealt, DamageTaken, DamageStopped, DamageReturned, FewerTurns, BreathGained, BloodiedDamage, WindupDamage, DrawnOutDamage, ExtraTurns, Shelter, HeldDamage, BreathLost, MaxHealthLost, TiredDamage, BreakDamage, StrikeDamage, AttackDiscount, Spread, ExtraPips, HandSize}

// ending is why an aura went away.
type ending string

const (
	ranOut    ending = "time"
	usedUp    ending = "spent"
	cured     ending = "cured"
	died      ending = "death" // whoever had it
	giverDied ending = "giver_died"
	takenOff  ending = "taken_off" // the equipment that gave it
)

// Aura is a condition someone can have: a name, what it does, and what more of it does.
// docs/auras.md explains how they work.
type Aura struct {
	ID   AuraID
	Name string
	Text string // what it does, but not for how long

	MaxStacks int
	usual     Term // how long it lasts, unless whatever gives it out says

	parts   []part
	own     string   // what else it does, in words, if its effects don't say
	more    stacking // what getting more of it does
	spentBy string   // what uses up a stack: spentByLosingTurn, or nothing
	card    CardID   // a negative card that each stack puts in your deck as a fight starts
	cards   []CardID // ones from the ground that each stack puts in your deck, for one fight
	harms   bool     // it's bad for whoever has it, whatever its effects are
}

// stacking is what happens when someone gets more of an aura. It depends on the aura, and
// never on who gave it.
type stacking string

const (
	buildsUp    stacking = ""             // it all counts, and each part ends in its own time
	startsAgain stacking = "starts_again" // it all counts, and it all lasts as long as the newest
	lastsLonger stacking = "lasts_longer" // the turns add up, and the strongest goes first
)

const spentByLosingTurn = "lost_turn"

// part is an effect and how strong it is. An aura's own hooks are one too.
type part struct {
	Effect
	strength int
}

// text is what it does, as strongly as it does it.
func (p part) text() string { return strings.ReplaceAll(p.Effect.text, "{n}", fmt.Sprint(p.strength)) }

// words is what it does, with every stack counted. One that puts a card in your deck is
// worded for a single stack throughout, because the card is too.
func (a Aura) words(stacks int, on holder) string { return strings.Join(a.phrases(stacks, on), ", ") }

func (a Aura) phrases(stacks int, on holder) []string {
	if a.card != "" {
		stacks = 1
	}
	var text []string
	for _, p := range a.parts {
		if p.Effect.text != "" && p.only.counts(on) {
			p.strength *= min(stacks, a.MaxStacks)
			text = append(text, p.text())
		}
	}
	if a.own != "" {
		text = append(text, a.own)
	}
	return text
}

// explained is the same, and how long it's for.
func (a Aura) explained(stacks int, on holder, t Term) string {
	text := a.words(stacks, on)
	if t != (Term{}) {
		text += "," + t.words()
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

// Usual is how long it lasts, unless whatever gives it out says.
func (a Aura) Usual() Term { return a.usual }

func (a Aura) losesTurn() bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.losesTurn })
}

func (id EffectID) Known() bool {
	return slices.ContainsFunc(loaded.effects, func(e Effect) bool { return e.ID == id })
}

func (id AuraID) Known() bool { _, ok := loaded.auras[id]; return ok }

// Kind looks up an aura's definition.
func (id AuraID) Kind() Aura { return lookup(loaded.auras, id, "aura") }
