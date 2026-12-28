package sim

import (
	"errors"
	"fmt"
	"slices"
)

// Rule is the subset of an effect the visual editor can change. The loader
// installs ordinary hooks so ordering, duration and stacking stay with auras.
type Rule struct {
	When                             When
	Do, Value                        string
	Times, Divide, Add, Minimum, Cap int
	RoundUp                          bool
	Aura                             AuraID
	Turns                            int
	Delay                            string
	Any                              bool
	Conditions                       []RuleCondition
}

type RuleCondition struct {
	Value, Op string
	Number    int
}

// Trigger describes only the choices that are meaningful at this boundary.
// Keys match the Lua fields. Clients supply their own wording.
type Trigger struct {
	When            When
	Actions, Values []string
	Card            bool
}

var ruleActions = []string{"block", "gain", "heal", "recover", "tire", "draw"}
var ruleFacts = []string{"strength", "one", "round", "health", "missing", "block", "exertion", "room", "locked", "strains", "hand", "enemies", "front_loss", "previous_spent", "previous_end", "previous_lost", "previous_enemy_loss", "fight_lost", "fight_enemy_loss", "fight_spent", "fight_plays", "last_action_lost", "last_action_enemy_loss"}
var totals = []string{"spent", "cards_paid", "dodge_paid", "forced", "recovered", "peak", "opening", "plays", "attacks", "hits", "lost", "healed", "enemy_loss", "enemy_healed", "enemy_attacks", "preparations", "items", "abilities", "aura_loss", "enemy_aura_loss", "pips_locked"}
var streaks = []string{"same", "same_copy", "attack_streak", "is_attack", "is_defensive", "printed_cost", "interrupted"}
var comparisons = []string{"=", "!=", ">", ">=", "<", "<="}

// Keep lifecycle hooks and interceptors in Lua until the editor can express
// their holder, return type and cancellation semantics.
func scriptOnly(w When) string {
	switch w {
	case onDeath, onGiverDied, onHurting, onMiss:
		return "requires an enemy holder"
	case onApplied, beforeRemoved, afterRemoved, onTimeUp:
		return "requires aura lifecycle context"
	case beforeStrike, beforeBreak, beforeHitBehind, beforeHit, beforeHeal, beforeDodge, beforeUnbreakable, beforeAbsorb, beforeShift, beforeStuck, beforeDodgeCost, beforeDodgeRoom:
		return "specialized modifier"
	}
	if slices.Contains(stoppable, w) {
		return "intercepts an action"
	}
	return ""
}

// Expose omissions explicitly so new simulation hooks need a conscious
// decision about their scope before the form can offer them.
func RuleTriggers() []Trigger {
	var all []Trigger
	for _, k := range moments {
		if scriptOnly(k.when) != "" {
			continue
		}
		t := triggerFor(k.when, ruleActions)
		if k.size != "" {
			t.Values = append(t.Values, "size")
		}
		all = append(all, t)
	}
	return append(all, triggerFor(beforeRepeat, []string{"repeat_attack"}), triggerFor(beforeCost, []string{"discount", "surcharge"}), triggerFor(beforeAttack, []string{"damage"}), triggerFor(beforeScale, []string{"percent"}), triggerFor(beforeBlow, []string{"first_hit", "hit_damage"}))
}

func triggerFor(w When, actions []string) Trigger {
	t := Trigger{When: w, Actions: slices.Clone(actions), Values: slices.Concat(ruleFacts, totals), Card: slices.Contains(usable, w) || slices.Contains(asked, w)}
	switch w {
	case onHealthLoss, onEnemyLoss:
		t.Values = append(t.Values, "health_before", "health_after", "from_aura", "physical", "fire", "poison", "true_damage")
	case onAbility, onItem:
		t.Values = append(t.Values, "is_attack", "is_defensive")
	case onEnemyMove:
		t.Values = append(t.Values, "preparation")
	case beforeBlow:
		t.Values = append(t.Values, "blow_number", "repeat")
	case onAttack, onBlow:
		t.Values = append(t.Values, "repeat")
	}
	return cardContext(t, w)
}

func cardContext(t Trigger, w When) Trigger {
	if slices.Contains([]When{beforeRepeat, beforeCost, beforeAttack, beforeScale, beforeBlow, onPlay, onAttack, onBlow}, w) {
		t.Values = append(t.Values, streaks...)
	}
	if slices.Contains([]When{beforeBlow, onAttack, onBlow, onHit, onHurt, onEnemyLoss, onEnemyMove, onKill, onBreak, onPush, onCollide}, w) {
		t.Values = append(t.Values, "target_loss", "target_health", "same_target")
		if !slices.Contains(asked, w) {
			t.Actions = append(t.Actions, "apply")
		}
	}
	return t
}

// RuleFor returns an independent copy for the editor. Scripted effects remain
// read-only unless the editor understands their exact source form.
func RuleFor(id EffectID) (Rule, bool) {
	for _, e := range loaded.effects {
		if e.ID == id && e.rule != nil {
			r := *e.rule
			r.Conditions = slices.Clone(r.Conditions)
			return r, true
		}
	}
	return Rule{}, false
}

// Validate rejects hidden or absent inputs before running any command.
func (r Rule) Validate() error {
	triggers := RuleTriggers()
	i := slices.IndexFunc(triggers, func(t Trigger) bool { return t.When == r.When })
	if i < 0 {
		return fmt.Errorf("unsupported trigger %q", r.When)
	}
	t := triggers[i]
	if !slices.Contains(t.Actions, r.Do) {
		return fmt.Errorf("%s cannot %s", r.When, r.Do)
	}
	if err := r.inputs(t); err != nil {
		return err
	}
	return r.bounds()
}

func (r Rule) inputs(t Trigger) error {
	if !t.supports(r.Value) {
		return fmt.Errorf("%s cannot read %s", r.When, r.Value)
	}
	if len(r.Conditions) > 8 {
		return errors.New("use up to eight conditions")
	}
	for _, c := range r.Conditions {
		if !t.supports(c.Value) || !slices.Contains(comparisons, c.Op) || c.Number < 0 || c.Number > 1000000 {
			return fmt.Errorf("invalid condition on %s for %s", c.Value, r.When)
		}
	}
	return nil
}

func (r Rule) bounds() error {
	if r.Times < 1 || r.Times > 1000 || r.Divide < 1 || r.Divide > 1000 {
		return errors.New("multiply and divide by 1 to 1000")
	}
	if r.Add < -10000 || r.Add > 10000 || r.Minimum < 0 || r.Cap < r.Minimum || r.Cap > 10000 || r.Cap == 0 {
		return errors.New("use a positive cap up to 10000 and a minimum between zero and the cap")
	}
	return r.timing()
}

func (r Rule) timing() error {
	aura := r.Do == "gain" || r.Do == "apply"
	if aura != (r.Aura != "") || r.Turns < 0 || r.Turns > 99 || !aura && r.Turns != 0 {
		return errors.New("only gain and apply take an aura and duration (0 to 99)")
	}
	if r.Delay != "" && (r.When == onFightEnd || slices.Contains(asked, r.When) || !slices.Contains([]string{"next", "playable"}, r.Delay)) {
		return errors.New("only reactions can wait until the next or next playable turn")
	}
	return nil
}

// readRule accepts a single data table. Existing scripts are never combined
// with a rule implicitly, which would make a rewrite ambiguous.
func (e *Effect) readRule(d *definition) {
	defs := d.tables("rule", "rule")
	if len(defs) == 0 {
		return
	}
	if len(defs) != 1 || e.any() || e.adds != "" || e.only == theyHave || e.keepsUp != "" || e.rewords != nil {
		d.fail("rule needs one player effect without other hooks")
		return
	}
	r := readRuleTable(defs[0])
	if err := r.Validate(); err != nil {
		d.fail("%v", err)
		return
	}
	e.installRule(d, r)
}

func readRuleTable(v *definition) Rule {
	r := Rule{
		When: When(v.text("when")), Do: v.text("action"), Value: v.text("value"),
		Times: v.number("times", 1), Divide: v.number("divide", 1), RoundUp: v.flag("round_up"),
		Add: v.number("add", -10000), Minimum: v.number("minimum", 0), Cap: v.number("cap", 1),
		Aura: AuraID(v.text("aura")), Turns: v.number("turns", 0),
		Delay: v.text("delay"), Any: v.flag("any"),
	}
	for _, c := range v.tables("conditions", "condition") {
		c.need("number")
		r.Conditions = append(r.Conditions, RuleCondition{c.text("value"), c.text("op"), c.number("number", 0)})
		c.finish()
	}
	v.finish()
	return r
}

func (e *Effect) installRule(d *definition, r Rule) {
	e.rule = &r
	e.onlyIf = r.matches
	if slices.Contains(asked, r.When) {
		if e.onceATurn {
			d.fail("a modifier cannot consume a turn limit")
		}
		e.asks[r.When] = r.modify
	} else {
		e.on[r.When] = r.react
	}
}

func (in *interpreter) checkRulesForEffects() error {
	for _, e := range in.effects {
		if e.rule == nil {
			continue
		}
		if err := in.checkMetrics(*e.rule); err != nil {
			return in.wrong("effect", string(e.ID), ": %v", err)
		}

	}
	return nil
}

// Dynamic amounts have no fixed numeral. Keep an aura's own icon and
// duration so the game and the editor can display the same result.
func (r Rule) signs(c *content, strength int) []Signs {
	symbol := map[string]string{"block": SignBlocking, "heal": SignHealing, "recover": SignBreathing, "tire": SignExerting, "draw": SignDrawing, "discount": SignBreathing, "surcharge": SignExerting}
	result := Sign{Means: symbol[r.Do]}
	if result.Means == "" {
		result.Means = SignDamaging
	}
	if r.Aura != "" {
		result = c.auras[r.Aura].Sign(1, Term{Turns: r.Turns})
		result.N = 0
	}
	if r.Value == "strength" || r.Value == "one" {
		result.N = r.amount(&Fight{}, moment{amount: strength})
	}
	line := slices.Clone(momentSigns[r.When])
	if len(line) > 0 {
		line = append(line, Sign{Means: SignThen})
	}
	if r.Delay != "" {
		line = append(line, Sign{Means: SignLater})
	}
	return []Signs{append(line, result)}
}
