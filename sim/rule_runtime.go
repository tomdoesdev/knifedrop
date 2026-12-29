package sim

import (
	"fmt"
	"slices"
)

// RuleStep links each trial calculation to the action that used it. A
// modifier keeps its own effect identity even when read inside another hook.
type RuleStep struct {
	Action         Action
	Source         AuraID
	Hidden         bool // the author sees the source even when playback omits it
	Effect         EffectID
	Holder, Target Subject
	Item           int
	When           When
	Stage, Detail  string
}

// TraceRules observes only this fight. Copies and forecasts start silent.
func (f *Fight) TraceRules(steps *[]RuleStep) { f.trace = steps }

func (f *Fight) explain(m moment, when When, stage, format string, args ...any) {
	if out := f.trace; out != nil && len(*out) < 256 {
		step := RuleStep{
			Action: f.action, Source: m.aura, Effect: m.effect, Hidden: f.Catalog.auras[m.aura].Hidden,
			Holder: m.holder, Target: m.them, Item: m.equipment,
			When: when, Stage: stage, Detail: fmt.Sprintf(format, args...),
		}
		if !step.repeatedQuestion(*out) {
			*out = append(*out, step)
		}
	}
}

// Pricing can run several times for affordability and overexertion.
// Identical values from different contacts or equipment still count.
func (s RuleStep) repeatedQuestion(prior []RuleStep) bool {
	return slices.Contains([]When{beforeCost, beforeAttack, beforeScale}, s.When) && len(prior) > 0 && prior[len(prior)-1] == s
}

// Observe exactly when an effect changes the board. A death followed by
// on_kill or a refused status cannot be reconstructed from the final state.
func (f *Fight) traceEvent(e Event) {
	m := moment{aura: e.Aura, them: e.Who}
	switch e.Kind {
	case AuraGained, AuraEnded, AuraRefused:
		f.traceAura(m, e)
	case EnemyDied:
		f.explain(m, "", "death", "%s defeated", e.Which)
	case FightEnded:
		f.explain(m, "", "outcome", "Fight %s", e.Name)
	default:
		f.traceDamage(e)
	}
}

// Hidden statuses have no accompanying playback event. Include the
// recipient and name here so short-lived grants still have an explanation.
func (f *Fight) traceAura(m moment, e Event) {
	stage, detail := "gained", plural("stack")(f.Stacks(e.Who, e.Aura))
	switch e.Kind {
	case AuraEnded:
		stage, detail = "ended", "no stacks left"
	case AuraRefused:
		stage, detail = "prevented", "status refused"
	}
	if a := e.Aura.Kind(f.Catalog); a.Hidden {
		holder := "You"
		if i := f.enemyNumbered(e.Who); i >= 0 {
			holder = fmt.Sprintf("Rank %d", f.Enemies[i].At+1)
		}
		detail = fmt.Sprintf("%s · %s %s · %s · Hidden", holder, a.Name, stage, detail)
	}
	f.explain(m, "", stage, "%s", detail)
}

// The outgoing and incoming totals bracket all target-side modifiers.
// Only a resolving hit calls this, never a read of the enemy's plan.
func (f *Fight) traceHit(who Subject, stage string, why Sum) {
	if f.trace == nil {
		return
	}
	detail := fmt.Sprintf("%d damage", why.total())
	if terms := why.words(); terms != "" {
		detail += " (" + terms + ")"
	}
	f.explain(moment{them: who}, "", stage, "%s", detail)
}

// Reflected damage is applied once, even if several effects contribute.
func (f *Fight) traceReturn(a Aura, holder Subject, stacks int) {
	for _, p := range a.parts {
		if p.adds == DamageReturned {
			m := moment{aura: a.ID, effect: p.ID, holder: holder, them: pick(holder == You, f.source.enemy, You)}
			f.explain(m, When(DamageReturned), "modifier", "%s · %+d", p.Name, p.strength*stacks)
		}
	}
}

// PlayerAttacked names the attacker, while all other damage events name
// the recipient. Record the actual recipient, including a blocked hit.
func (f *Fight) traceDamage(e Event) {
	m := moment{them: e.Who}
	switch e.Kind {
	case HitStopped:
		f.explain(m, beforeHurt, "prevented", "Hit stopped")
		return
	case PlayerAttacked:
		m.them = You
		if n := e.Incoming.Dodge.Damage; n > 0 {
			f.explain(m, "", "dodge", "%d damage avoided", n)
		}
		if e.FullyDodged() {
			return
		}
	case EnemyHurt, AuraHurt:
	default:
		return
	}
	f.explain(m, "", "damage", "%d %s damage · %d health left", e.Amount, e.Type, e.After.Health)
}

// Common facts are available to both action lists and aura rules. Keep
// their editor order and their implementations together. Only evaluate
// the requested fact, since some of them consult other auras.
type factReader func(*Fight, moment) int

var ruleFacts, factReaders = func() ([]string, map[string]factReader) {
	facts := []struct {
		key  string
		read factReader
	}{
		{"strength", func(f *Fight, m moment) int { return m.amount }},
		{"one", func(f *Fight, m moment) int { return 1 }},
		{"round", func(f *Fight, m moment) int { return f.Round }},
		{"health", func(f *Fight, m moment) int { return f.Health }},
		{"missing", func(f *Fight, m moment) int { return f.MaxHealth() - max(0, f.Health) }},
		{"block", func(f *Fight, m moment) int { return f.Guard() }},
		{"exertion", func(f *Fight, m moment) int { return m.exertion(f) }},
		{"room", func(f *Fight, m moment) int { return max(0, f.Limit()-f.Exertion) }},
		{"locked", func(f *Fight, m moment) int { return f.Locked }},
		{"strains", func(f *Fight, m moment) int { return f.Strains() }},
		{"hand", func(f *Fight, m moment) int {
			return len(f.Hand) - oneIf(m.candidate.ID != "" && slices.Contains(f.Hand, m.candidate))
		}},
		{"enemies", func(f *Fight, m moment) int { return len(f.Enemies) }},
		{"front_loss", func(f *Fight, m moment) int { return f.history.now.targets[f.whoIsAt(0)] }},
		{"previous_spent", func(f *Fight, m moment) int { return f.history.last.spent() }},
		{"previous_end", func(f *Fight, m moment) int { return f.history.endBar }},
		{"previous_lost", func(f *Fight, m moment) int { return f.history.last.Lost }},
		{"previous_enemy_loss", func(f *Fight, m moment) int { return f.history.last.EnemyLost }},
		{"fight_lost", func(f *Fight, m moment) int { return f.history.total.Lost }},
		{"fight_enemy_loss", func(f *Fight, m moment) int { return f.history.total.EnemyLost }},
		{"fight_spent", func(f *Fight, m moment) int { return f.history.total.spent() }},
		{"fight_plays", func(f *Fight, m moment) int { return f.history.total.Plays }},
		{"last_action_lost", func(f *Fight, m moment) int { return f.history.lastAction.lost }},
		{"last_action_enemy_loss", func(f *Fight, m moment) int { return f.history.lastAction.enemyLost }},
		{"spent", func(f *Fight, m moment) int { return f.history.now.spent() }},
		{"cards_paid", func(f *Fight, m moment) int { return f.history.now.CardsPaid }},
		{"dodge_paid", func(f *Fight, m moment) int { return f.history.now.DodgePaid }},
		{"forced", func(f *Fight, m moment) int { return f.history.now.Forced }},
		{"recovered", func(f *Fight, m moment) int { return f.history.now.Recovered }},
		{"peak", func(f *Fight, m moment) int { return f.history.now.Peak }},
		{"opening", func(f *Fight, m moment) int { return f.history.now.Opening }},
		{"plays", func(f *Fight, m moment) int { return f.history.now.Plays }},
		{"attacks", func(f *Fight, m moment) int { return f.history.now.Attacks }},
		{"hits", func(f *Fight, m moment) int { return f.history.now.Hits }},
		{"lost", func(f *Fight, m moment) int { return f.history.now.Lost }},
		{"healed", func(f *Fight, m moment) int { return f.history.now.Healed }},
		{"enemy_loss", func(f *Fight, m moment) int { return f.history.now.EnemyLost }},
		{"enemy_healed", func(f *Fight, m moment) int { return f.history.now.EnemyHealed }},
		{"enemy_attacks", func(f *Fight, m moment) int { return f.history.now.EnemyAttacks }},
		{"preparations", func(f *Fight, m moment) int { return f.history.now.Preparations }},
		{"items", func(f *Fight, m moment) int { return f.history.now.Items }},
		{"abilities", func(f *Fight, m moment) int { return f.history.now.Abilities }},
		{"aura_loss", func(f *Fight, m moment) int { return f.history.now.FromAuras }},
		{"enemy_aura_loss", func(f *Fight, m moment) int { return f.history.now.EnemyFromAuras }},
		{"pips_locked", func(f *Fight, m moment) int { return f.history.now.Locked }},
	}

	keys := make([]string, len(facts))
	readers := make(map[string]factReader, len(facts))
	for i, fact := range facts {
		keys[i], readers[fact.key] = fact.key, fact.read
	}
	// These facts only exist for particular triggers. Keep them out of
	// the editor's common list and expose them through triggerFor.
	readers["size"] = func(_ *Fight, m moment) int { return m.size }
	readers["from_aura"] = func(_ *Fight, m moment) int { return oneIf(m.fromAura) }
	readers["preparation"] = func(_ *Fight, m moment) int { return oneIf(m.preparation) }
	readers["interrupted"] = func(f *Fight, _ moment) int { return oneIf(f.history.interrupted) }
	readers["true_damage"] = func(_ *Fight, m moment) int { return oneIf(m.damage == TrueDamage) }
	for _, kind := range []DamageType{Physical, Fire, Poison} {
		readers[string(kind)] = func(_ *Fight, m moment) int { return oneIf(m.damage == kind) }
	}
	readers["repeat"] = func(f *Fight, _ moment) int { return oneIf(f.repeated) }
	readers["blow_number"] = func(f *Fight, _ moment) int { return f.landedBlows + 1 }
	readers["health_before"] = func(_ *Fight, m moment) int { return m.before }
	readers["health_after"] = func(_ *Fight, m moment) int { return max(0, m.before-m.size) }
	readers["target_loss"] = func(f *Fight, m moment) int { return f.history.now.targets[m.them] }
	readers["target_health"] = func(f *Fight, m moment) int { return f.targetHealth(m.them) }
	return keys, readers
}()

// End-turn reactions see the bar as it stood before any of them fired.
func (m moment) exertion(f *Fight) int {
	if m.endBar != nil {
		return *m.endBar
	}
	return f.Exertion
}

func (t TurnFacts) spent() int { return t.CardsPaid + t.DodgePaid }

// Read metrics from actual fight state. A target is a subject, never a rank
// that a different enemy could occupy by the time the effect is evaluated.
func (f *Fight) ruleValue(key string, m moment) int {
	if read := factReaders[key]; read != nil {
		return read(f, m)
	}
	if metric, ok := parseMetric(key); ok {
		return metric.read(f, m)
	}
	// Card-specific facts also work during pricing, before f.using changes.
	c := m.candidate
	if c.ID == "" {
		c = f.using
	}
	switch key {
	case "same":
		return f.history.plays.prior(f.Catalog, c, m.them).same
	case "same_copy":
		return f.history.plays.prior(f.Catalog, c, m.them).copyCount
	case "attack_streak":
		return f.history.plays.prior(f.Catalog, c, m.them).attacks
	case "same_target":
		return f.history.plays.prior(f.Catalog, c, m.them).aimed
	case "printed_cost":
		if c.ID != "" {
			return c.kind(f.Catalog).Cost
		}
		return 0
	case "is_attack", "is_defensive":
		return f.roleValue(c, m.quickRole, key)
	default:
		panic("unregistered rule value " + key)
	}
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
		role = f.kind(c).actionRole()
	}
	return pick(key == "is_defensive", oneIf(role.includes(Defensive)), oneIf(role.includes(Offensive)))
}

// Show the actual comparison for action lists and whole-effect checks alike.
func (c RuleCondition) matches(f *Fight, m moment, r Rule) bool {
	n := f.ruleValue(c.Value, m)
	compare := comparisons[c.Op]
	ok := compare != nil && compare(n, c.Number)
	if f.trace != nil {
		f.explain(m, r.When, "condition", "%s", c.explanation(f.Catalog, n, ok))
	}
	return ok
}

// The trial presents presence checks as yes or no, just like the picker.
// Keep the actual comparison for numeric conditions.
func (c RuleCondition) explanation(cat *Catalog, n int, passed bool) string {
	if label := conditionLabel(cat, c.Value); label != "" && c.Op == "=" && c.Number <= 1 {
		answer := []string{"no", "yes"}
		return fmt.Sprintf("%s · expected %s, found %s", label, answer[c.Number], answer[n])
	}
	return fmt.Sprintf("%s (%d) %s %d → %t", c.Value, n, c.Op, c.Number, passed)
}

// Use the same question as the editor for named auras and combat roles.
func conditionLabel(cat *Catalog, value string) string {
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
	case "has_aura_tag", "has_effect_tag":
		return capital(metrics[key.kind].Tag) + " tagged " + key.tag + " on " + holder[key.subject]
	case "has":
		return key.status.Kind(cat).Name + " on " + holder[key.subject]
	case "offensive", "defensive":
		return capital(key.kind) + " aura on " + holder[key.subject]
	}
	return ""
}

// Conditions run through only_if so a failed comparison never takes the
// once-per-turn slot. Modifiers can be queried freely before committing.
func (r Rule) matches(f *Fight, who Subject, m moment) bool {
	if who != You || r.Do == "first_hit" && f.landedBlows > 0 {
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

// A value beyond this bound already reaches the maximum possible cap
// even at the largest divisor and negative offset. Bound before multiplying.
func amountInput(n int) int { return min(20000000, max(0, n)) }

func (r Rule) amount(f *Fight, m moment) int {
	n := amountInput(f.ruleValue(r.Value, m))
	result := r.calculate(n)
	f.explain(m, r.When, "amount", "%s (%d) × %d ÷ %d, offset %+d, range %d–%d → %d %s", r.Value, n, r.Times, r.Divide, r.Add, r.Minimum, r.Cap, result, r.Do)
	return result
}

// Display formulas use the same rounding and limits without logging
// a gameplay calculation or invoking any effect hooks.
func (r Rule) calculate(n int) int {
	q := int64(n) * int64(r.Times)
	if r.RoundUp {
		q += int64(r.Divide - 1)
	}
	return int(max(int64(r.Minimum), min(int64(r.Cap), q/int64(r.Divide)+int64(r.Add))))
}

func (r Rule) modify(f *Fight, _ Subject, m moment) int {
	n := r.amount(f, m)
	return pick(r.Do == "surcharge", -n, n)
}

// delivery captures the value at trigger time. A transient card aura can
// deliberately leave a reward behind after the card returns to the discard.
type delivery struct {
	round     int
	rule      Rule
	origin    source
	effect    EffectID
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
	f.history.pending = append(f.history.pending, delivery{f.Round + 1, r, f.source, f.action.Effect, m.them, n, m.equipment})
	f.explain(m, r.When, "remember", "%d for %s turn", n, r.Delay)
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
		f.as(d.origin, func() {
			defer f.leave(f.enterReaction(d.rule.When, d.effect))
			m := moment{aura: AuraID(d.origin.name), effect: d.effect, holder: d.origin.enemy, them: d.target, equipment: d.equipment}
			f.explain(m, d.rule.When, "deliver", "%d %s", d.amount, d.rule.Do)
			d.rule.apply(f, d.target, d.amount)
		})
		if f.settle() {
			return
		}
	}
}
