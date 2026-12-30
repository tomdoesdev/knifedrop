package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// Rule is the subset of an effect the visual editor can change. The loader
// installs ordinary hooks so ordering, duration and stacking stay with auras.
type Rule struct {
	Formula
	When       When
	Do         string
	Aura       AuraID
	Turns      int
	Delay      string
	Any        bool
	Conditions []RuleCondition
}

type RuleCondition struct {
	Value, Op string
	Number    int
}

// valid checks the shared comparison vocabulary. Each caller separately
// checks whether this measure is available at its particular moment.
func (c RuleCondition) valid() bool {
	return c.Value != "" && comparisons[c.Op] != nil && c.Number >= 0 && c.Number <= 1000000
}

// readCheck reads the same single comparison on a step or a whole rule.
func (d *definition) readCheck() RuleCondition {
	if c := d.record("check"); c != nil {
		return c.comparison()
	}
	return RuleCondition{}
}

func (d *definition) comparison() RuleCondition {
	d.need("value", "op", "number")
	c := RuleCondition{d.text("value"), d.text("op"), d.number("number", 0)}
	d.finish()
	return c
}

// Trigger describes only the choices that are meaningful at this boundary.
// Keys match the Lua fields. Clients supply their own wording.
type Trigger struct {
	When            When
	Actions, Values []string
	Card            bool
}

var ruleActions = []string{"block", "gain", "heal", "draw"}
var targetFacts = []string{"target_loss", "target_health", "same_target"}
var streaks = []string{"same", "same_copy", "attack_streak", "is_attack", "is_defensive", "printed_cost", "interrupted"}

// Validation and execution accept exactly the same comparisons.
var comparisons = map[string]func(int, int) bool{
	"=":  func(a, b int) bool { return a == b },
	"!=": func(a, b int) bool { return a != b },
	">":  func(a, b int) bool { return a > b },
	">=": func(a, b int) bool { return a >= b },
	"<":  func(a, b int) bool { return a < b },
	"<=": func(a, b int) bool { return a <= b },
}

// These triggers belong to native aura hooks. They need holder, lifetime
// or cancellation semantics beyond the single-action Rule form.
func scriptOnly(w When) string {
	switch w {
	case onDeath, onGiverDied, onHurting, onMiss, onSwing:
		return "requires an enemy holder"
	case onApplied, onRaised, beforeRemoved, afterRemoved, onTimeUp, onCalledBack:
		return "requires aura lifecycle context"
	case beforeStrike, beforeBreak, beforeHitBehind, beforeHit, beforeHeal, beforeUnbreakable, beforeShift:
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
	t := Trigger{When: w, Actions: slices.Clone(actions), Values: slices.Clone(ruleFacts), Card: slices.Contains(usable, w) || slices.Contains(asked, w)}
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
		t.Values = append(t.Values, targetFacts...)
		if !slices.Contains(asked, w) {
			t.Actions = append(t.Actions, "apply")
		}
	}
	return t
}

// RuleFor returns an independent copy for the editor. Scripted effects remain
// read-only unless the editor understands their exact source form.
func (cat *Catalog) RuleFor(id EffectID) (Rule, bool) {
	for _, e := range cat.effects {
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
	t, ok := find(RuleTriggers(), func(t Trigger) bool { return t.When == r.When })
	if !ok {
		return fmt.Errorf("unsupported trigger %q", r.When)
	}
	if !slices.Contains(t.Actions, r.Do) {
		return fmt.Errorf("%s cannot %s", r.When, r.Do)
	}
	return cmp.Or(r.inputs(t), r.bounds(), r.timing())
}

func (r Rule) inputs(t Trigger) error {
	if !t.supports(r.Value) {
		return fmt.Errorf("%s cannot read %s", r.When, r.Value)
	}
	if len(r.Conditions) > 8 {
		return errors.New("use up to eight conditions")
	}
	for _, c := range r.Conditions {
		if !t.supports(c.Value) || !c.valid() {
			return fmt.Errorf("invalid condition on %s for %s", c.Value, r.When)
		}
	}
	return nil
}

func (r Rule) timing() error {
	aura := r.Do == "gain" || r.Do == "apply"
	if aura != (r.Aura != "") || r.Turns < 0 || r.Turns > 99 || !aura && r.Turns != 0 {
		return errors.New("only gain and apply take an aura and duration (0 to 99)")
	}
	canWait := r.When != onFightEnd && !slices.Contains(asked, r.When)
	return invalidIf(r.Delay != "" && (!canWait || r.Delay != "next"), "only reactions can wait until the next turn")
}

// readRule accepts a single data table. Existing scripts are never combined
// with a rule implicitly, which would make a rewrite ambiguous.
func (e *Effect) readRule(d *definition) {
	def := d.record("rule")
	if def == nil {
		return
	}
	if e.any() || e.adds != "" || e.only == theyHave || e.keepsUp != "" || e.rewords != nil {
		d.fail("rule needs one player effect without other hooks")
		return
	}
	r := readRuleTable(def)
	if err := r.Validate(); err != nil {
		d.fail("%v", err)
		return
	}
	e.installRule(d, r)
}

func readRuleTable(v *definition) Rule {
	v.need("times", "divide", "cap")
	r := Rule{
		When: When(v.text("when")), Do: v.text("action"), Formula: v.formula(v.number("times", 1)),
		Aura: AuraID(v.text("aura")), Turns: v.number("turns", 0),
		Delay: v.text("delay"), Any: v.flag("any"),
	}
	if v.has("check") {
		v.reject(v.has("conditions"), "choose check or conditions")
		r.Conditions = append(r.Conditions, v.readCheck())
	}
	for _, c := range v.records("conditions", "condition") {
		r.Conditions = append(r.Conditions, c.comparison())
	}
	v.finish()
	return r
}

func (e *Effect) installRule(d *definition, r Rule) {
	e.rule = &r
	e.onlyIf = r.matches
	if slices.Contains(asked, r.When) {
		d.reject(e.onceATurn, "a modifier cannot consume a turn limit")
		e.asks[r.When] = r.modify
	} else {
		e.on[r.When] = r.react
	}
}

func (in *interpreter) checkEffectRule(e Effect) error {
	if e.rule != nil {
		return in.checkMetrics(*e.rule)
	}
	return nil
}

// Dynamic amounts have no fixed numeral. Keep an aura's own icon and
// duration so the game and the editor can display the same result.
func (r Rule) signs(c *content, strength int) []Signs {
	symbol := map[string]string{"block": SignBlocking, "heal": SignHealing, "draw": SignDrawing, "discount": SignRolling, "surcharge": SignRolling}
	result := Sign{Means: symbol[r.Do]}
	if result.Means == "" {
		result.Means = SignDamaging
	}
	if r.Aura != "" {
		result = c.auras[r.Aura].Sign(1, Term{Turns: r.Turns})
		result.N = 0
	}
	if result.Means == "" {
		return nil // no trigger or duration without a visible outcome
	}
	if r.Value == "strength" || r.Value == "one" {
		result.N = r.amount(&Fight{}, moment{amount: strength})
	}
	if r.Do == "discount" { // the die can show less
		result.N = -result.N
	}
	return []Signs{append(r.leadIn(), result)}
}

// leadIn is what an icon line shows before the result: when it happens, and whether it waits.
func (r Rule) leadIn() Signs {
	line := slices.Clone(momentSigns[r.When])
	if len(line) > 0 {
		line = append(line, Sign{Means: SignThen})
	}
	if r.Delay != "" {
		line = append(line, Sign{Means: SignLater})
	}
	return line
}
