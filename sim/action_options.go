package sim

import (
	"cmp"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// An optional final table extends existing calls without changing their
// positional defaults. Only the action that owns an option can read it.
func (g *given) readOptions() {
	last := len(g.args) - 1
	if last < 0 {
		return
	}
	fields, ok := g.args[last].(*lua.LTable)
	if !ok {
		return
	}
	g.args = g.args[:last]
	opt := &definition{L: g.L, fields: fields, read: map[string]lua.LValueType{}, what: g.name, where: g.where}
	g.options = opt
	if opt.has("value") {
		g.reject(!g.spec.canScale(), "this action requires a fixed amount")
		g.calc = g.formula(opt)
	}
}

// A deed's ordinary number becomes its multiplier. Use the same bounded,
// integer arithmetic as the effects editor, including rounding and caps.
func (g *given) formula(opt *definition) *Rule {
	r := &Rule{Value: opt.text("value"), Times: 1, Divide: cmp.Or(opt.number("divide", 1), 1), RoundUp: opt.flag("round_up"), Add: opt.number("add", -10000), Minimum: opt.number("minimum", 0), Cap: cmp.Or(opt.number("cap", 1), 10000)}
	if err := r.bounds(); err != nil {
		g.fail("%v", err)
	}
	g.requireMeasure(r.Value)
	return r
}

// Formulas and per-action checks read the same facts. Record dependencies
// so the enclosing trigger can reject a missing event amount or strength.
func (g *given) requireMeasure(key string) {
	g.reject(key == "", "a measure needs a name")
	switch key {
	case "strength":
		g.uses = append(g.uses, byStrength)
	case "size":
		g.uses = append(g.uses, bySize)
	}
}

// Validate formulas in their actual event context. A health-loss event
// has a damage type, for example, while a draw has no such fact.
func (k momentKind) values(of owner) []string {
	keys := triggerFor(k.when, nil).Values
	if of != anAura && of != aStop {
		keys = slices.DeleteFunc(keys, func(key string) bool { return key == "strength" })
	}
	if k.size != "" {
		keys = append(keys, "size")
	}
	if !k.nobody && !slices.Contains(keys, "target_health") {
		keys = append(keys, targetFacts...)
	}
	return keys
}

func (d deed) checkValues(k momentKind, of owner) error {
	if d.basis == "" && d.condition == "" {
		return nil
	}
	t := Trigger{Values: k.values(of)}
	for _, key := range []string{d.basis, d.condition} {
		if key != "" && !t.supports(key) {
			return fmt.Errorf("unknown measure %q for %s", key, k.when)
		}
	}
	return nil
}

func (q quantity) resolve(f *Fight, m moment) int {
	if m.instead > 0 {
		return m.instead
	}
	if q.calc != nil {
		return q.calc.amount(f, m)
	}
	return q.in(m)
}

func (g *given) configure(d *deed) {
	o := g.options
	if o == nil {
		return
	}
	// A plain single-target status is still priceable from its signs.
	d.custom = !g.simpleStatus(o)
	g.reject(g.calc != nil, "supply the amount to multiply")
	d.basis = o.text("value")
	if g.spec.Target == "selected" && o.has("target") {
		d.aim(o)
	}
	g.guard(d, o)
	if d.readsTarget() {
		d.to = toThem
	}
	o.finish()
}

func (g *given) simpleStatus(o *definition) bool {
	return g.name == "apply" && o.text("target") == "selected" && !o.has("value") && !o.has("check")
}

// Test an action just before it runs. A skipped action leaves later ones
// intact, so one list can respond to the outcome of its earlier actions.
func (g *given) guard(d *deed, o *definition) {
	if !o.has("check") {
		return
	}
	o.need("op", "threshold")
	c := RuleCondition{Value: o.text("check"), Op: o.text("op"), Number: o.number("threshold", 0)}
	g.reject(comparisons[c.Op] == nil || c.Number > 1000000, "invalid comparison on %s", c.Value)
	g.requireMeasure(c.Value)
	d.condition = c.Value
	instead := o.number("instead", 1)
	g.reject(instead > 10000 || instead > 0 && !g.spec.canScale(), "choose an alternative amount between 1 and 10000 for an action with an amount")
	d.do = conditional(d.do, c, instead)
}

// Resolve the comparison once before the action. A replacement is local to
// this copy of the moment, so it adds neither a blow nor another trigger.
func conditional(run hook, c RuleCondition, instead int) hook {
	return func(f *Fight, who Subject, m moment) {
		matches := c.matches(f, m, Rule{})
		if matches {
			m.instead = instead
		}
		if matches || instead > 0 {
			run(f, who, m)
		}
	}
}

func (d deed) readsTarget() bool {
	return requiresTarget(d.basis) || requiresTarget(d.condition)
}

// Reading a target's state requires aim, even on a self-directed action.
func requiresTarget(key string) bool {
	m, _ := parseMetric(key)
	return m.subject == "target" || key == "target_health" || key == "target_loss" || key == "same_target"
}

func delayDeed(g *given) deed {
	turns, filter := 1, ""
	if o := g.options; o != nil {
		turns, filter = cmp.Or(o.number("turns", 1), 1), o.text("move")
		g.reject(turns > 99 || !slices.Contains([]string{"", "attack", "preparation"}, filter), "delay needs 1 to 99 turns and a valid move type")
	}
	text := fmt.Sprintf("delay %s by %d turns", cmp.Or(filter, "it"), turns)
	if turns == 1 {
		text = text[:len(text)-1]
	}
	return deed{to: toThem, do: at(func(f *Fight, r Rank) { f.delayMove(r, turns, filter) }), say: words(text), show: showing(SignDelaying)}
}

// Snapshot each action separately. Earlier hits are identities, not ranks,
// so following a push never transfers a status to a replacement occupant.
func (m *moment) run(f *Fight, who Subject, list []deed) {
	for _, d := range list {
		start := len(f.events)
		d.do(f, who, *m)
		if d.blow && (m.card || len(list) > 1) {
			m.remember(f.events[start:], f.causeNow())
		}
	}
}

func (m *moment) remember(events []Event, cause Cause) {
	for _, e := range events {
		if e.Kind == EnemyHurt && e.Cause == cause && !slices.Contains(m.struck, e.Who) {
			m.struck = append(m.struck, e.Who)
		}
	}
}

// ActionTarget describes a selection strategy. Some patterns only need
// ranks or earlier hits, so they can run even on a trigger without aim.
type ActionTarget struct {
	ID         string
	NeedsEnemy bool
	words      string
}

var aims = []ActionTarget{
	{"selected", true, "selected enemy"},
	{"original", true, "original rank"},
	{"area", true, "target and neighbours"},
	{"neighbours", true, "neighbouring enemies"},
	{"next", true, "next enemy behind"},
	{"behind", true, "all enemies behind"},
	{"hit", false, "enemies already hit"},
	{"moved", false, "enemies this moved"},
	{"all", false, "every enemy"},
	{"ranks", false, "selected ranks"},
}

// aim translates a pattern into individual calls to the ordinary action.
func (d *deed) aim(o *definition) {
	key := o.text("target")
	target, ok := find(aims, func(a ActionTarget) bool { return key == a.ID })
	wordsForTarget := target.words
	if !ok {
		o.fail("unknown action target %q", key)
		return
	}
	ranks := everyRank
	if key == "ranks" {
		ranks = span{Rank(o.number("first", 1) - 1), Rank(o.number("last", 1) - 1)}
		if ranks.first < 0 || ranks.last < ranks.first || ranks.last >= Ranks {
			o.fail("choose ordered ranks from 1 to 6")
			return
		}
		wordsForTarget = ranks.String()
	}
	if !target.NeedsEnemy {
		d.to = toYou
		d.reach = ranks.size()
	}
	act, describe := d.do, d.say
	d.say = func(c *content, k CardKind) string { return describe(c, k) + " (" + wordsForTarget + ")" }
	d.do = aimed(act, key, ranks)
}

// Resolve the group once, before reactions can move or defeat anyone.
func aimed(act hook, key string, ranks span) hook {
	return func(f *Fight, who Subject, m moment) {
		for _, target := range m.targets(f, key, ranks) {
			if i := f.enemyNumbered(target); i >= 0 {
				one := m
				one.them, one.at, one.hit = target, f.Enemies[i].At, []Subject{target}
				act(f, who, one)
			}
		}
	}
}

func (m moment) targets(f *Fight, key string, ranks span) []Subject {
	at := m.rank(f)
	if at == nowhere {
		at = m.at
	}
	switch key {
	case "selected":
		return []Subject{m.them}
	case "original":
		return []Subject{f.whoIsAt(m.at)}
	case "all", "ranks":
		return ranks.in(f)
	case "hit":
		return m.struck
	case "moved":
		return f.justMoved()
	case "area":
		return span{max(0, at-1), min(Ranks-1, at+1)}.in(f)
	case "neighbours":
		return slices.DeleteFunc((span{max(0, at-1), min(Ranks-1, at+1)}).in(f), func(id Subject) bool { return id == m.them })
	default:
		behind := span{at + 1, Ranks - 1}.in(f)
		if key == "next" && len(behind) > 0 {
			return behind[:1]
		}
		return behind
	}
}
