package sim

import (
	"fmt"
	"slices"
)

// RuleStep is an opt-in explanation. Copies used by ordinary forecasts never
// write to the editor's trace, even when the UI asks the same question twice.
type RuleStep struct {
	Source        AuraID
	When          When
	Stage, Detail string
}

func (f *Fight) TraceRules(steps *[]RuleStep) { f.history.trace = steps }

func (f *Fight) explain(m moment, r Rule, stage, format string, args ...any) {
	if out := f.history.trace; out != nil && len(*out) < 256 {
		step := RuleStep{m.aura, r.When, stage, fmt.Sprintf(format, args...)}
		// Pricing runs several times for affordability and the overexertion check.
		if step.repeatedQuestion(*out) {
			return
		}
		*out = append(*out, step)
	}
}

func (s RuleStep) repeatedQuestion(prior []RuleStep) bool {
	return slices.Contains([]When{beforeCost, beforeAttack, beforeScale}, s.When) && len(prior) > 0 && prior[len(prior)-1] == s
}

// Report actual outcomes as well as intended gains. A refused or expired
// status cannot be inferred by inspecting only the final stack count.
func (f *Fight) traceStatus(e Event) {
	m := moment{aura: e.Aura}
	switch e.Kind {
	case AuraGained:
		f.explain(m, Rule{}, "gained", "%s", plural("stack")(f.Stacks(e.Who, e.Aura)))
	case AuraEnded:
		f.explain(m, Rule{}, "ended", "no stacks left")
	case AuraRefused:
		f.explain(m, Rule{}, "prevented", "status refused")
	}
}

// Read metrics from actual fight state. A target is a subject, never a rank
// that a different enemy could occupy by the time the effect is evaluated.
func (f *Fight) ruleValue(key string, m moment) int {
	if metric, ok := parseMetric(key); ok {
		return metric.read(f, m)
	}
	h := &f.history
	c := m.candidate
	if c.ID == "" {
		c = f.using
	}
	switch key {
	case "one":
		return 1
	case "strength":
		return m.amount
	case "size":
		return m.size
	case "health":
		return f.Health
	case "missing":
		return f.MaxHealth() - max(0, f.Health)
	case "block":
		return f.Guard()
	case "round":
		return f.Round
	case "exertion":
		if m.endBar != nil {
			return *m.endBar
		}
		return f.Exertion
	case "locked":
		return f.Locked
	case "room":
		return max(0, f.Limit()-f.Exertion)
	case "strains":
		return f.Strains()
	case "hand":
		return f.otherCards(m.candidate)
	case "from_aura":
		return flagValue(m.fromAura)
	case "preparation":
		return flagValue(m.preparation)
	case "interrupted":
		return flagValue(h.interrupted)
	case "true_damage":
		return flagValue(m.damage == TrueDamage)
	case "physical", "fire", "poison":
		return flagValue(string(m.damage) == key)
	case "last_action_lost":
		return h.lastAction.lost
	case "last_action_enemy_loss":
		return h.lastAction.enemyLost
	case "repeat":
		return flagValue(h.repeated)
	case "blow_number":
		return h.blows + 1
	case "health_before":
		return m.before
	case "health_after":
		return max(0, m.before-m.size)
	case "enemies":
		return len(f.Enemies)
	case "front_loss":
		return h.now.targets[f.whoIsAt(0)]
	case "target_loss":
		return h.now.targets[m.them]
	case "target_health":
		return f.targetHealth(m.them)
	case "previous_spent":
		return h.last.CardsPaid + h.last.DodgePaid
	case "previous_end":
		return h.endBar
	case "previous_lost":
		return h.last.Lost
	case "previous_enemy_loss":
		return h.last.EnemyLost
	case "fight_lost":
		return h.total.Lost
	case "fight_enemy_loss":
		return h.total.EnemyLost
	case "fight_plays":
		return h.total.Plays
	case "fight_spent":
		return h.total.CardsPaid + h.total.DodgePaid
	case "same":
		return h.plays.prior(c, m.them).same
	case "same_copy":
		return h.plays.prior(c, m.them).copyCount
	case "attack_streak":
		return h.plays.prior(c, m.them).attacks
	case "same_target":
		return h.plays.prior(c, m.them).aimed
	case "printed_cost":
		if c.ID != "" {
			return c.Kind().Cost
		}
		return 0
	case "is_attack", "is_defensive":
		return f.roleValue(c, m.quickRole, key)
	default:
		return h.now.value(key)
	}
}

// Price previews still have the candidate in hand, resolution does not.
func (f *Fight) otherCards(c Card) int {
	if c.ID != "" && slices.Contains(f.Hand, c) {
		return len(f.Hand) - 1
	}
	return len(f.Hand)
}

// Flags are also valid amounts and can be compared like any other input.
func flagValue(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func (f *Fight) targetHealth(who Subject) int {
	if i := f.enemyNumbered(who); i >= 0 {
		return max(0, f.Enemies[i].Health)
	}
	return 0
}

// What you're using takes precedence over its equipment card.
func (f *Fight) roleValue(c Card, role CombatRole, key string) int {
	if role == "" && c.ID != "" {
		role = f.Kind(c).actionRole()
	}
	if key == "is_defensive" {
		return flagValue(role.includes(Defensive))
	}
	return flagValue(role.includes(Offensive))
}

func (t TurnFacts) value(key string) int {
	switch key {
	case "items":
		return t.Items
	case "abilities":
		return t.Abilities
	case "aura_loss":
		return t.FromAuras
	case "enemy_aura_loss":
		return t.EnemyFromAuras
	case "pips_locked":
		return t.Locked
	case "spent":
		return t.CardsPaid + t.DodgePaid
	case "cards_paid":
		return t.CardsPaid
	case "dodge_paid":
		return t.DodgePaid
	case "recovered":
		return t.Recovered
	case "forced":
		return t.Forced
	case "opening":
		return t.Opening
	case "peak":
		return t.Peak
	case "plays":
		return t.Plays
	case "attacks":
		return t.Attacks
	case "hits":
		return t.Hits
	case "lost":
		return t.Lost
	case "healed":
		return t.Healed
	case "enemy_loss":
		return t.EnemyLost
	case "enemy_healed":
		return t.EnemyHealed
	case "enemy_attacks":
		return t.EnemyAttacks
	case "preparations":
		return t.Preparations
	default:
		panic("unregistered rule value " + key)
	}
}

func (c RuleCondition) accepts(n int) bool {
	switch c.Op {
	case "=":
		return n == c.Number
	case "!=":
		return n != c.Number
	case ">":
		return n > c.Number
	case ">=":
		return n >= c.Number
	case "<":
		return n < c.Number
	case "<=":
		return n <= c.Number
	default:
		return false
	}
}

// Show the actual comparison for action lists and whole-effect checks alike.
func (c RuleCondition) matches(f *Fight, m moment, r Rule) bool {
	n := f.ruleValue(c.Value, m)
	ok := c.accepts(n)
	if f.history.trace != nil {
		f.explain(m, r, "condition", "%s", c.explanation(n, ok))
	}
	return ok
}

// The trial presents presence checks as yes or no, just like the picker.
// Keep the actual comparison for numeric conditions.
func (c RuleCondition) explanation(n int, passed bool) string {
	if label := conditionLabel(c.Value); label != "" && c.Op == "=" && c.Number <= 1 {
		answer := []string{"no", "yes"}
		return fmt.Sprintf("%s · expected %s, found %s", label, answer[c.Number], answer[n])
	}
	return fmt.Sprintf("%s (%d) %s %d → %t", c.Value, n, c.Op, c.Number, passed)
}

// Use the same question as the editor for named auras and combat roles.
func conditionLabel(value string) string {
	switch value {
	case "is_attack":
		return "Offensive action"
	case "is_defensive":
		return "Defensive action"
	}
	key, ok := parseMetric(value)
	if !ok {
		return ""
	}
	holder := map[string]string{"you": "you", "target": "the target", "any": "any enemy", "all": "every enemy"}
	switch key.kind {
	case "has":
		return key.status.Kind().Name + " on " + holder[key.subject]
	case "offensive", "defensive":
		return capital(key.kind) + " aura on " + holder[key.subject]
	}
	return ""
}

// Conditions run through only_if so a failed comparison never takes the
// once-per-turn slot. Modifiers can be queried freely before committing.
func (r Rule) matches(f *Fight, who Subject, m moment) bool {
	if who != You || r.Do == "first_hit" && f.history.blows > 0 {
		return false
	}
	for _, c := range r.Conditions {
		ok := c.matches(f, m, r)
		if ok == r.Any {
			return ok
		}
	}
	return len(r.Conditions) == 0 || !r.Any
}

func (r Rule) amount(f *Fight, m moment) int {
	// A value beyond this bound already reaches the maximum possible cap
	// even at the largest divisor and negative offset. Bound before multiplying.
	n := min(20000000, max(0, f.ruleValue(r.Value, m)))
	q := int64(n) * int64(r.Times)
	if r.RoundUp {
		q += int64(r.Divide - 1)
	}
	result := int(max(int64(r.Minimum), min(int64(r.Cap), q/int64(r.Divide)+int64(r.Add))))
	f.explain(m, r, "amount", "%s (%d) × %d ÷ %d, offset %+d, range %d–%d → %d %s", r.Value, n, r.Times, r.Divide, r.Add, r.Minimum, r.Cap, result, r.Do)
	return result
}

func (r Rule) modify(f *Fight, _ Subject, m moment) int {
	n := r.amount(f, m)
	if r.Do == "surcharge" {
		return -n
	}
	return n
}

// delivery captures the value at trigger time. A transient card aura can
// deliberately leave a reward behind after the card returns to the discard.
type delivery struct {
	round     int
	rule      Rule
	origin    source
	target    Subject
	amount    int
	equipment int
}

func (r Rule) react(f *Fight, _ Subject, m moment) {
	n := r.amount(f, m)
	if n == 0 {
		return
	}
	if r.Delay == "" {
		r.apply(f, m.them, n)
		return
	}
	if len(f.history.pending) >= 256 {
		panic(fmt.Sprintf("aura %s: too many delayed effects in one fight", m.aura))
	}
	f.history.pending = append(f.history.pending, delivery{f.Round + 1, r, f.source, m.them, n, m.equipment})
	f.explain(m, r, "remember", "%d for %s turn", n, r.Delay)
}

func (r Rule) apply(f *Fight, who Subject, n int) {
	switch r.Do {
	case "gain":
		f.giveAura(You, r.Aura, n, Term{Turns: r.Turns})
	case "apply":
		if who != You && f.here(who) {
			f.giveAura(who, r.Aura, n, Term{Turns: r.Turns})
		}
	case "block":
		f.gainBlock(n)
	case "heal":
		f.heal(n)
	case "recover":
		f.calm(n)
	case "tire":
		f.tire(n)
	case "draw":
		f.drawSoon(n)
	}
}

func (f *Fight) cancelDeliveries(h heldAura) {
	if len(f.history.pending) == 0 {
		return
	}
	f.history.pending = slices.DeleteFunc(f.history.pending, func(d delivery) bool {
		if d.origin.name != string(h.id) || d.origin.enemy != h.who {
			return false
		}
		return !slices.ContainsFunc(f.grants, func(g grant) bool { return h.keptBy(g) && (d.equipment == 0 || g.from.worn == d.equipment) })
	})
}

// Remove due work before running reactions. Newly enqueued effects must
// wait for their own turn, even when a delivery causes another trigger.
func (f *Fight) deliver() {
	var due []delivery
	f.history.pending = slices.DeleteFunc(f.history.pending, func(d delivery) bool {
		if d.round > f.Round || d.rule.Delay == "playable" && f.Winded {
			return false
		}
		due = append(due, d)
		return true
	})
	for _, d := range due {
		f.explain(moment{aura: AuraID(d.origin.name)}, d.rule, "deliver", "%d %s", d.amount, d.rule.Do)
		f.as(d.origin, func() { d.rule.apply(f, d.target, d.amount) })
		if f.settle() {
			return
		}
	}
}
