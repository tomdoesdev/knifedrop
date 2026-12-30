package sim

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Things happen in a fight, and whatever someone has can react to them. This is every
// moment there is. What a reaction does is a list of deeds, or a script: deeds.go has the
// deeds. The rules only say that something's happened, so most effects are only written
// in Lua.

// When is a moment that an effect, or an aura itself, can react to.
type When string

const (
	// These happen to whoever has the aura.
	onApplied     When = "on_applied"     // they have it now, and didn't before
	onRaised      When = "on_raised"      // they had it already, and now they have more. Its strength only counts what's new
	onTurn        When = "on_turn"        // as each of your turns starts
	beforeRemoved When = "before_removed" // the last of it is about to go, but still counts
	onTimeUp      When = "on_time_up"     // the same, but only because it's run out of turns
	afterRemoved  When = "after_removed"  // it's gone
	onGiverDied   When = "on_giver_died"  // the same, but only because whoever was keeping it up has died
	onCalledBack  When = "on_called_back" // the same, but only because something called it back early

	// These are for an enemy that has it.
	onHurting When = "on_hurting" // it's just got an attack past your block
	onMiss    When = "on_miss"    // its attack has just missed you
	onSwing   When = "on_swing"   // its attack is over, even if it missed or you blocked it
	onDeath   When = "on_death"   // it's died. An enemy itself can use this too

	// And these are for you.
	beforeFight  When = "before_fight" // your deck is about to be shuffled, once for every stack
	onFightStart When = "on_fight_start"
	onBlow       When = "on_blow"      // each direct hit from one of your attacks
	onAttack     When = "on_attack"    // you've attacked someone, once for each time the card happens
	onBreak      When = "on_break"     // you've broken someone's attack
	onBlind      When = "on_blind"     // you've just Blinded someone, before they miss
	onDodge      When = "on_dodge"     // someone's attack has missed you
	onHurt       When = "on_hurt"      // an attack got past your block
	onUnhurt     When = "on_unhurt"    // everyone's had a turn, and no attack hurt you
	onKill       When = "on_kill"      // someone's died
	onHit        When = "on_hit"       // you've hit one enemy, whether that was a card, a strike, or hitting back
	onGuarded    When = "on_guarded"   // your block or Protection stopped some of an attack
	onMoved      When = "on_moved"     // a card of yours has moved someone. It's once a card, after you've paid for it
	onPush       When = "on_push"      // you've pushed someone back, and they're where they've ended up
	onCollide    When = "on_collide"   // you've pushed two enemies together, once for each of them
	onChain      When = "on_chain"     // you've finished a chain
	onFinisher   When = "on_finisher"  // you've played what a chain earned you
	onClear      When = "on_clear"     // you've cleared a negative card
	onOverexert  When = "on_overexert" // you've pushed yourself too far
	onWait       When = "on_wait"      // your turn's over, however many of your cards you left unplayed
	onStrike     When = "on_strike"    // a strike has landed
	onAbility    When = "on_ability"
	onItem       When = "on_item"
	onEnemyMove  When = "on_enemy_move"
	onHealthLoss When = "on_health_loss"
	onEnemyLoss  When = "on_enemy_loss"
	onAct        When = "on_act"         // something you've put in the line has done what it does
	onLanding    When = "on_landing"     // an enemy's about to do what it's been busy with
	onBlindEarly When = "on_blind_early" // you've Blinded someone for this turn, but they're still winding up. You can only do that if something reacts
	onFightEnd   When = "on_fight_end"   // you've won

	// These are about one of your dice. An enchantment only hears about the die that it's on.
	onDieRolled When = "on_die_rolled" // you've just rolled it
	onDieSpent  When = "on_die_spent"  // you've put it on a card, to play or to charge
	onDieTurned When = "on_die_turned" // something's turned it to another side
	onDieUnused When = "on_die_unused" // your turn's over, and you still have it

	// A card can use this one about itself. It can also use onClear, onWait, and onFightEnd.
	onPlay When = "on_play" // you've just played a card, once, however many times it happened

	// This one is for an enemy's move, and not an aura. A move can also use onHurting.
	onLand When = "on_land" // it's happened, whether or not it got past your block

	// Numeric modifiers use a compiled expression or a custom script.
	beforeAttack    When = "before_attack"     // how much more does each blow of their attack do?
	beforeScale     When = "before_scale"      // and what percentage more does each blow of their attack do, on top of all that?
	beforeBlow      When = "before_blow"       // and how much more to whoever you're about to hit?
	beforeStrike    When = "before_strike"     // how much more does a strike do?
	beforeBreak     When = "before_break"      // how much more does your blow count for, towards breaking an attack?
	beforeCost      When = "before_cost"       // how much less does a card cost?
	beforeHitBehind When = "before_hit_behind" // how much of a hit on someone behind them does it stop?
	beforeHit       When = "before_hit"        // how much of a hit on them does it stop?
	beforeHeal      When = "before_heal"       // how much of some healing don't they get?

	// With these, nothing answering means that you can't.
	beforeDodge       When = "before_dodge"       // how much damage do you dodge for each exertion?
	beforeRepeat      When = "before_repeat"      // does your attack happen again? Anything but 0 means that it does
	beforeUnbreakable When = "before_unbreakable" // how much damage breaks an attack that you couldn't?
	beforeAbsorb      When = "before_absorb"      // how much exertion do you get back for taking in a strike yourself?
	beforeShift       When = "before_shift"       // how far can you move something you've put in the line, instead of using your ability?

	// And with these, it means that there's no limit.
	beforeDodgeCost When = "before_dodge_cost" // what's the most exertion that dodging an attack takes?
	beforeDodgeRoom When = "before_dodge_room" // what's the most you can spend on dodging in a turn?

	// This one is for a card that gets in your way, for as long as you hold it.
	beforeBreath When = "before_breath" // how many of the cards you've left unplayed still get you some breath?
)

// owner is what can do something at a moment.
type owner string

const (
	anAura owner = "an aura"
	aStop  owner = "a moment that can be stopped"
	aStart owner = "before_fight"
	aMove  owner = "an enemy's move"
	aCard  owner = "a card" // that gets in your way, when you clear it
	aHeld  owner = "a card you still have as your turn ends"
	aPlay  owner = "a card you've just played"
	aKept  owner = "a card that's still in your deck as the fight ends"
	aUse   owner = "something you use"

	anAbility owner = "an ability" // which can do anything else you use can too
)

// momentKind is what there is to know about a moment.
type momentKind struct {
	when   When
	nobody bool   // it isn't about any enemy
	size   string // what its size is, if it has one
}

// moments is all of them, in the order they're read.
var moments = []momentKind{
	{when: onAbility, nobody: true}, {when: onItem, nobody: true}, {when: onEnemyMove, size: "damage through"},
	{when: onHealthLoss, nobody: true, size: "health lost"}, {when: onEnemyLoss, size: "enemy health lost"},
	{when: onApplied}, {when: onRaised, size: "how many stacks there are now"}, {when: onTurn}, {when: beforeRemoved}, {when: onTimeUp}, {when: afterRemoved}, {when: onGiverDied}, {when: onCalledBack},
	{when: onHurting, size: "how much got through"},
	{when: onMiss}, {when: onSwing, size: "how much got through"}, {when: onDeath},
	{when: onFightStart, nobody: true},
	{when: onAttack}, {when: onBlow, size: "damage from this blow"},
	{when: onBreak, size: "how much it would have hurt you"},
	{when: onBlind}, {when: onDodge},
	{when: onHurt, size: "how much got through"},
	{when: onUnhurt, nobody: true},
	{when: onGuarded, size: "how much your block and Protection stopped"}, {when: onMoved, nobody: true},
	{when: onKill, size: "how much of the blow was left over"},
	{when: onHit, size: "how hard you hit, before anything of theirs changes it"},
	{when: onPush}, {when: onCollide}, {when: onPlay, nobody: true},
	{when: onChain, nobody: true}, {when: onFinisher, nobody: true},
	{when: onClear, nobody: true}, {when: onOverexert, nobody: true},
	{when: onWait, nobody: true, size: "how many cards you left"},
	{when: onStrike}, {when: onAct, nobody: true}, {when: onLanding}, {when: onBlindEarly}, {when: onFightEnd, nobody: true},
	{when: onDieRolled, nobody: true, size: dieSize}, {when: onDieSpent, nobody: true, size: dieSize},
	{when: onDieTurned, nobody: true, size: dieSize}, {when: onDieUnused, nobody: true, size: dieSize},
}

const dieSize = "what the die shows"

var dieMoments = []When{onDieRolled, onDieSpent, onDieTurned, onDieUnused}

// asked is the moments that are only asked about. Most are asked again and again, to show
// you what would happen, so only before_blow can be once a turn.
var asked = []When{beforeAttack, beforeScale, beforeBlow, beforeStrike, beforeBreak, beforeCost, beforeHitBehind, beforeHit, beforeHeal,
	beforeDodge, beforeRepeat, beforeUnbreakable, beforeAbsorb, beforeShift, beforeDodgeCost, beforeDodgeRoom}

// attacking is what there is to know about an attack before it's aimed at anyone, whoever's it is.
type attacking struct {
	health, full int  // of whoever's attacking
	slow         bool // it takes an enemy more than a turn
}

type finalShare struct{ worn, stacks int }

// moment is what a reaction gets to know.
type moment struct {
	aimedCard             CardID // a death on the chosen target, not collateral damage
	removed               []finalShare
	endBar                *int // frozen before end-turn reactions can change it
	damage                DamageType
	fromAura, preparation bool
	equipment             int
	before                int  // health immediately before a loss, before any reaction can heal it
	candidate             Card // card being priced, before it becomes the active card
	stacks                int
	giver                 Subject // the enemy who's giving it to someone, only when that could be refused
	amount                int     // the effect's strength, for every stack
	why                   ending  // only when it's being removed
	quiet                 bool    // the log has already said what this does
	aura                  AuraID  // the one that's reacting
	effect                EffectID
	holder                Subject // owner of the effect, distinct from the target

	them   Subject // the enemy it's about, or You if there isn't one
	at     Rank    // where they are, or were
	size   int     // moments says what this is for each one
	earned CardID  // the card a chain earned you, if that's what you've played

	die     int // the number of the one it's about
	placed  int // the number of what's just acted in the line
	holding int // the number of the card that's doing it, if it's doing it by itself

	moved bool       // you've moved them this turn
	near  [2]Subject // whoever was on either side of them, or You for anywhere empty

	attack    attacking  // only as an attack's worked out
	quickRole CombatRole // active ability or equipment action, distinct from playing its card
	isAttack  bool       // the card that costs something is one

	card    bool      // it's a card or an item doing something, and not an aura
	instead int       // conditional amount for just this step
	struck  []Subject // distinct enemies hit during this action list
	hit     []Subject // everyone that card is aimed at
}

// rank is where the enemy it's about is now, or nowhere if they've died.
func (m moment) rank(f *Fight) Rank {
	if i := f.enemyNumbered(m.them); i >= 0 {
		return f.Enemies[i].At
	}
	return nowhere
}

// about is a moment to do with one enemy.
func (f *Fight) about(who Subject, size int) moment {
	m := moment{them: who, size: size, moved: slices.Contains(f.moved, who)}
	if m.at = m.rank(f); m.at != nowhere {
		m.near = [2]Subject{f.whoIsAt(m.at - 1), f.whoIsAt(m.at + 1)}
	}
	return m
}

// hook is what happens at a moment.
type hook func(*Fight, Subject, moment)

// hooks are the moments that an effect, or an aura itself, reacts to.
type hooks struct {
	beforeApplied question[bool] // false stops it
	asks          map[When]question[int]
	onlyIf        question[bool] // false means that none of the rest happens this time
	on            map[When]hook
	does          map[When][]Deed // what those are made of, unless they're scripts
	cheaper       int             // what before_cost says, if it's always the same
}

// A question reads state without modifying it, even during a forecast.
type question[T any] func(*Fight, Subject, moment) T

func (h hooks) any() bool { return h.beforeApplied != nil || h.reacts() }

// reacts is whether it does anything that only_if and once_a_turn could stop.
func (h hooks) reacts() bool { return len(h.asks) > 0 || len(h.on) > 0 }

// reaction is one part of an aura reacting to something.
type reaction struct {
	aura *Aura
	part *part
	worn int // which piece of equipment it's from, if that has a go of its own
}

// Each equipped copy owns its activation and pending rewards. Existing shared
// auras still combine their stacks unless they already had a per-turn limit.
func (r reaction) perCopy() bool { return r.part.onceATurn || r.aura.worn || r.aura.die }

// Each worn item gets one reaction. All other sources share one, even
// when they supplied separate grants of the aura.
func (f *Fight) appendSources(all []reaction, who Subject, r reaction) []reaction {
	if !r.perCopy() {
		return append(all, r)
	}
	start := len(all)
	for _, g := range f.grants {
		mine := func(o reaction) bool { return o.worn == g.from.worn }
		if (heldAura{who, r.aura.ID}).keptBy(g) && !slices.ContainsFunc(all[start:], mine) {
			all = append(all, reaction{r.aura, r.part, g.from.worn})
		}
	}
	return all
}

// stacksFor is how many stacks a reaction counts: all of them, or only that equipment's.
func (f *Fight) stacksFor(who Subject, r reaction) int {
	return f.stacksWhere(r.aura.ID, func(g grant) bool {
		return heldAura{who, r.aura.ID}.keptBy(g) && (!r.perCopy() || g.from.worn == r.worn)
	})
}

// reactions snapshots the active sources in grant order. An earlier
// event may remove an aura, so only its identity is frozen here.
func (f *Fight) reactions(who Subject, when When) []reaction {
	listeners := f.Catalog.listeners[when]
	if len(listeners) == 0 {
		return nil
	}
	var all []reaction
	for _, id := range f.activeAuras(who) {
		for _, r := range listeners[id] {
			all = f.appendSources(all, who, r)
		}
	}
	return all
}

func (f *Fight) orderedReactions(who Subject, when When) []reaction {
	all := f.reactions(who, when)
	slices.SortStableFunc(all, func(a, b reaction) int { return cmp.Compare(a.part.order, b.part.order) })
	return all
}

// Broadcasts run in declaration order. Ties keep the original order of
// grants. Resolve each source against the state left by the previous one.
func (f *Fight) happens(who Subject, when When, m moment) {
	f.caption.observe(f, when, m)
	m.stacks = 0 // only lifecycle hooks use a frozen stack count
	for _, r := range f.orderedReactions(who, when) {
		reactionStep{when, who, r}.trigger(f, m)
	}
}

// Aura lifecycle hooks keep the final stack count, even after removal.
// An earlier hook can change the equipment available to the next one.
func (f *Fight) react(who Subject, id AuraID, when When, m moment) {
	m.them = who
	m.at = m.rank(f)
	if f.caption != nil {
		// An otherwise anonymous lifecycle event must not reveal the
		// acquisition or expiry of a hidden marker.
		event := m
		event.aura = id
		f.caption.observe(f, when, event)
	}
	for _, handler := range f.Catalog.listeners[when][id] {
		reactionStep{when, who, handler}.lifecycle(f, m)
	}
}

func (s reactionStep) lifecycle(f *Fight, m moment) {
	if m.removed != nil && s.perCopy() {
		for _, share := range m.removed {
			s.worn, m.stacks = share.worn, share.stacks
			s.trigger(f, m)
		}
		return
	}
	for _, r := range f.appendSources(nil, s.who, s.reaction) {
		reactionStep{s.when, s.who, r}.trigger(f, m)
	}
}

func (s reactionStep) currentStacks(f *Fight, m moment) int {
	if m.removed != nil {
		return m.stacks
	}
	if m.stacks == 0 || s.perCopy() {
		return f.stacksFor(s.who, s.reaction)
	}
	return m.stacks
}

// Modifiers, interceptions and broadcasts share one read-only check.
// A preview can stop here without spending a once-per-turn activation.
func (s reactionStep) prepare(f *Fight, m moment) (moment, bool) {
	if !s.part.only.counts(s.who.side()) {
		return m, false
	}
	m.stacks = s.currentStacks(f, m)
	m = s.told(m)
	m.holder = s.who
	switch {
	case m.stacks == 0:
	case s.aboutAnother(m):
	case s.when == onItem && s.aura.worn && m.candidate.Num != s.worn:
	case s.part.onceATurn && slices.Contains(f.once, s.slot()):
	case s.part.onlyIf != nil && !s.part.onlyIf(f, s.who, m):
	default:
		return m, true
	}
	return m, false
}

func (s reactionStep) slot() reacted { return reacted{s.who, s.part.ID, s.worn} }

// Commit before invoking a hook so a nested trigger cannot reuse its slot.
func (s reactionStep) commit(f *Fight) {
	if s.part.onceATurn {
		f.once = append(f.once, s.slot())
	}
}

func (s reactionStep) trigger(f *Fight, m moment) {
	if ready, ok := s.prepare(f, m); ok {
		s.fire(f, ready)
	}
}

// told is a moment, with what an aura needs to know about itself.
func (r reaction) told(m moment) moment {
	m.amount, m.aura, m.effect, m.equipment = r.part.strength*m.stacks, r.aura.ID, r.part.ID, r.worn
	return m
}

// Numeric modifiers accumulate in grant order. Keep separate equipment
// activations but combine their values under one name in the combat log.
func (f *Fight) asks(who Subject, when When, m moment) Sum {
	f.caption.observe(f, when, m)
	var all Sum
	for _, r := range f.reactions(who, when) {
		s := reactionStep{when, who, r}
		ready, ok := s.prepare(f, m)
		if !ok {
			continue
		}
		s.commit(f)
		f.caption.observe(f, when, ready)
		n := r.part.asks[when](f, who, ready)
		if f.trace != nil && r.part.rule == nil {
			f.explain(ready, when, "modifier", "%s · %+d", r.part.Name, n)
		}
		all = all.with(Part{n, r.aura.label()})
	}
	return all
}

// ask is a question that's only about you.
func (f *Fight) ask(when When) int { return f.asks(You, when, moment{}).total() }

// answered is whether anything of yours has an answer, even if it's 0.
func (f *Fight) answered(when When) bool {
	listeners := f.Catalog.listeners[when]
	return slices.ContainsFunc(f.grants, func(g grant) bool {
		return g.on == You && len(listeners[g.aura]) > 0 && !f.paused(g)
	})
}

// reacted is something that only happens once a turn, and has.
type reacted struct {
	who    Subject
	effect EffectID
	worn   int // which piece of equipment it was from, because each gets its own go
}

const tooDeep = 20 // auras setting off auras

// reactionContext names the source of grants and damage. A nested effect
// supersedes this source only until the original effect resumes.
type reactionContext struct {
	source   source
	cause    string
	reactsTo Subject
}

// Keep identities during a reaction, rendering the path only on a loop.
// Two worn copies can react independently to the very same trigger.
type reactionStep struct {
	when When
	who  Subject
	reaction
}

func (s reactionStep) String() string {
	return fmt.Sprintf("%s[%s] %s (holder %d, item %d)", s.aura.ID, s.part.ID, s.when, s.who, s.worn)
}

// A hook runs in its own source and action scope. Preserve the outer
// attack and the exact effect path until every nested reaction returns.
func (s reactionStep) fire(f *Fight, m moment) {
	f.caption.observe(f, s.when, m)
	s.commit(f)
	defer f.leave(f.enterReaction(s.when, s.part.ID))
	parent, depth := f.reactionContext, len(f.chain)
	defer func() {
		f.reactionContext = parent
		f.chain = f.chain[:depth]
	}()
	f.chain = append(f.chain, s)
	if depth >= tooDeep {
		path := project(f.chain, reactionStep.String)
		panic("aura chain never stops: " + strings.Join(path, " -> "))
	}
	f.reactionContext = reactionContext{
		source: source{name: string(s.aura.ID), enemy: s.who, hidden: s.aura.Hidden},
		cause:  s.part.Name, reactsTo: m.them,
	}
	if f.trace != nil && s.part.rule == nil {
		stage := pick(slices.Contains(stoppable, s.when), "intercept", "reaction")
		f.explain(m, s.when, stage, "%s · strength %d", s.part.Name, m.amount)
	}
	f.withBonus(nil, func() { s.part.on[s.when](f, s.who, m) })
}

// before_applied is a read-only veto. Like a modifier it belongs to
// the enclosing action, and cannot start another reaction of its own.
func (f *Fight) refuses(who Subject, a Aura, stacks int) bool {
	for i := range a.parts {
		p := &a.parts[i]
		if p.beforeApplied == nil || !p.only.counts(who.side()) {
			continue
		}
		m := reaction{aura: &a, part: p}.told(moment{stacks: stacks, giver: f.source.enemy, holder: who})
		ok := p.beforeApplied(f, who, m)
		f.traceApplication(m, p.Name, ok)
		if !ok {
			return true
		}
	}
	return false
}

func (f *Fight) traceApplication(m moment, name string, ok bool) {
	if f.trace != nil {
		f.explain(m, "before_applied", "condition", "%s · allowed %t", name, ok)
	}
}
