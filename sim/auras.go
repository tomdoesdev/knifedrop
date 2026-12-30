package sim

import (
	"cmp"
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
	untilGuard  Until = "guard"  // that the enemy who gave it to them drops. guarding.go says when

	// With these, you still have it when the fight's over. On enemies, nothing lasts that long.
	atRest     Until = "rest"
	atLevelEnd Until = "level" // when you go down to the next one
	atRunEnd   Until = "run"
)

// untils is all of them, and how to say each one.
var untils = map[Until]string{
	untilHit: "until the next hit", untilAttack: "until your next attack", untilDeath: "while the enemy that gave it is alive, and not off balance or Stunned",
	untilGuard: "until the enemy that gave it is defeated, off balance, Stunned or interrupted",
	atRest:     "until you rest", atLevelEnd: "until you go down a level", atRunEnd: "for the rest of the run",
}

// Known is whether it means anything.
func (u Until) Known() bool { _, ok := untils[u]; return ok }

// or is the usual one, if this doesn't say.
func (t Term) or(usual Term) Term {
	return cmp.Or(t, usual)
}

// Outlasts says whether you'd still have it when a fight is over.
func (t Term) Outlasts() bool {
	return t.Until == atRest || t.Until == atLevelEnd || t.Until == atRunEnd
}

// words is how to say it after something's name.
func (t Term) words() string {
	switch {
	case t.Turns > 0:
		return " for " + plural("turn")(t.Turns)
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

// EffectID names something an aura does, such as "burning". Look for effects
// rather than auras, because many auras can share one.
type EffectID string

// holder is who has an aura, for one that isn't the same on both.
type holder string

const (
	youHave  holder = "you"
	theyHave holder = "them"
)

// counts is whether something that's only for one side does anything on another. Everything
// does, if it isn't known who has it.
func (s holder) counts(on holder) bool { return s == "" || on == "" || s == on }

func (who Subject) side() holder { return pick(who == You, youHave, theyHave) }

// Effect is one thing an aura can do. The aura says how strongly.
type Effect struct {
	debug, consumesOwnStacks bool
	definitionTags
	rule *Rule
	ID   EffectID
	Name string

	where     string // Lua registration site, including effects created by helper functions
	text      string // with {n} for how strong it is
	adds      Stat
	onceATurn bool           // what it does at a moment, it only does the first time each turn
	lightsUp  question[bool] // whether a card that has it stands out in your hand now
	after     []EffectID     // the ones it has to come after
	order     int            // effects happen in this order, which putInOrder works out
	harms     bool           // it's bad for whoever has it
	only      holder         // whose it does anything for, or nothing if it's the same for anyone
	own       ownSigns       // what it does in signs, if they can't be worked out
	keepsUp   AuraID         // another aura that you have because of it. keeping.go explains it
	howMuch   question[int]
	rewords   []rewording // what it does to the keywords on your cards
	hooks
}

// Stat is a number in the rules that effects can add to.
type Stat string

const (
	DamageDealt Stat = "damage_dealt"
	DamageLost  Stat = "damage_lost" // the opposite
	DamageTaken Stat = "damage_taken"

	DamageStopped  Stat = "damage_stopped"  // from each hit
	DamageReturned Stat = "damage_returned" // to whoever hits them

	ExtraTurns Stat = "extra_turns" // extra time for a slow attack, without delay debt
	FewerTurns Stat = "fewer_turns" // the opposite

	MaxHealthLost   Stat = "max_health_lost"   // a percentage
	MaxHealthGained Stat = "max_health_gained" // the same, and only an enemy's

	// These are only yours, and not an enemy's.
	BreathLost   Stat = "breath_lost"
	FewerDice    Stat = "fewer_dice" // that you roll as your turn starts
	MoreDice     Stat = "more_dice"
	BreathGained Stat = "breath_gained"
)

var stats = []Stat{DamageDealt, DamageLost, DamageTaken, DamageStopped, DamageReturned, FewerTurns, BreathGained, ExtraTurns, BreathLost, FewerDice, MoreDice, MaxHealthLost, MaxHealthGained}

// ending is why an aura went away.
type ending string

const (
	ranOut       ending = "time"
	usedUp       ending = "spent"
	cured        ending = "cured"
	calledBack   ending = "called_back"
	died         ending = "death" // whoever had it
	giverDied    ending = "giver_died"
	giverStopped ending = "giver_stopped" // they were guarding them, and something stopped it
)

// Aura is a condition someone can have: a name, what it does, and what more of it does.
// docs/content.md#auras explains how they work.
type Aura struct {
	definitionTags
	Role CombatRole // queried by conditions, independent of whether this harms its holder
	ID   AuraID
	Name string
	Text string // what it does, but not for how long

	Hidden    bool // authored status with no player-facing name, coin or lifecycle events
	MaxStacks int
	usual     Term // how long it lasts, unless whatever gives it out says

	parts []part
	own   string   // what else it does, in words, if its effects don't say
	more  stacking // what getting more of it does
	harms bool     // it's bad for whoever has it, whatever its effects are

	worn    bool // private to each equipped copy
	die     bool // private to each copy that's on a die
	Passive bool // owned by another definition, including public adventurer passives
	private bool // a passive owned by a card, fragment or class, unavailable to other rules
}

// label keeps the numeric contribution of a hidden modifier in damage
// breakdowns without revealing its source. Repeat checks also need a nonempty reason.
func (a Aura) label() string {
	return pick(a.Hidden, "effect", a.Name)
}

// Reapplication is the Lua stacking policy, including the empty default.
func (a Aura) Reapplication() string { return string(a.more) }

// Marker reports whether this status only records state for other rules.
func (a Aura) Marker() bool { return len(a.parts) == 0 }

// ReactsOnGain tells trials when installing a status at fight setup would
// skip its eligibility test or its immediate effects.
func (a Aura) ReactsOnGain() bool {
	return a.listens(onApplied) || slices.ContainsFunc(a.parts, func(p part) bool { return p.beforeApplied != nil })
}

// stacking is what happens when someone gets more of an aura. It depends on the aura, and
// never on who gave it.
type stacking string

const (
	buildsUp    stacking = ""             // it all counts, and each part ends in its own time
	startsAgain stacking = "starts_again" // it all counts, and it all lasts as long as the newest
	lastsLonger stacking = "lasts_longer" // the turns add up, and the strongest goes first
)

// EffectStrengths returns a detached snapshot of the named effects per
// stack. Inline hooks have no effect ID and must stay in the aura's Lua,
// even if an editor removes every named effect.
func (a Aura) EffectStrengths() (named map[EffectID]int, inline bool) {
	named = make(map[EffectID]int)
	for _, p := range a.parts {
		if p.ID == "" {
			inline = true
		} else {
			named[p.ID] = p.strength
		}
	}
	return named, inline
}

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
	if a.shuffled() != nil {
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

func (a Aura) addsFor(s Stat, on holder) int {
	return sumOf(a.parts, func(p part) int { return countIf(p.only.counts(on) && p.adds == s, p.strength) })
}

func (a Aura) hasFor(id EffectID, on holder) bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.ID == id && p.only.counts(on) })
}

// strengthOf only counts answers that can apply to the intended holder.
func (a Aura) strengthOf(when When, on holder) int {
	p, _ := find(a.parts, func(p part) bool { return p.only.counts(on) && p.asks[when] != nil })
	return p.strength
}

// Usual is how long it lasts, unless whatever gives it out says.
func (a Aura) Usual() Term { return a.usual }

// shuffled is every card that a stack of it puts in your deck before a fight.
func (a Aura) shuffled() []CardID {
	var all []CardID
	for _, p := range a.parts {
		if !p.only.counts(youHave) {
			continue
		}
		for _, d := range p.does[beforeFight] {
			all = append(all, d.shuffled()...)
		}
	}
	return all
}

func (id EffectID) Known(cat *Catalog) bool { return cat.hasEffect(id) }

func (id AuraID) Known(cat *Catalog) bool { _, ok := cat.auras[id]; return ok }

// Kind looks up an aura's definition.
func (id AuraID) Kind(cat *Catalog) Aura { return lookup(cat.auras, id, "aura") }
