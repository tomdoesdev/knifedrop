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
		g.formula = g.readFormula(opt)
	}
}

// A deed's ordinary number becomes its multiplier. Use the same bounded,
// integer arithmetic as the effects editor, including rounding and caps.
func (g *given) readFormula(opt *definition) *Rule {
	r := &Rule{Value: opt.text("value"), Times: 1, Divide: cmp.Or(opt.number("divide", 1), 1), RoundUp: opt.flag("round_up"), Add: opt.number("add", -10000), Minimum: opt.number("minimum", 0), Cap: cmp.Or(opt.number("cap", 1), 10000)}
	if err := r.bounds(); err != nil {
		g.fail("%v", err)
	}
	g.reject(r.Value == "", "a measure needs a name")
	return r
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

func (d Deed) checkValues(k momentKind, of owner) error {
	keys := d.measures()
	if len(keys) == 0 {
		return nil
	}
	t := Trigger{Values: k.values(of)}
	for _, key := range keys {
		if !t.supports(key) {
			return fmt.Errorf("unknown measure %q for %s", key, k.when)
		}
	}
	return nil
}

// configure reads the options that any deed could have.
func (g *given) configure(d *Deed) {
	o := g.options
	if o == nil {
		return
	}
	g.reject(g.formula != nil, "supply the amount to multiply")
	if g.spec.Target == "selected" && o.has("target") {
		d.Target = o.text("target")
		o.checkTarget(d)
	}
	if o.has("check") {
		g.readCheck(d)
	}
	o.finish()
}

func (g *given) readCheck(d *Deed) {
	o := g.options
	o.need("op", "threshold")
	c := RuleCondition{Value: o.text("check"), Op: o.text("op"), Number: o.number("threshold", 0)}
	g.reject(comparisons[c.Op] == nil || c.Number > 1000000, "invalid comparison on %s", c.Value)
	g.reject(c.Value == "", "a measure needs a name")
	d.Check, d.Instead = c, o.number("instead", 1)
	g.reject(d.Instead > 10000 || d.Instead > 0 && !g.spec.canScale(), "choose an alternative amount between 1 and 10000 for an action with an amount")
}

// Reading a target's state requires aim, even on a self-directed action.
func requiresTarget(key string) bool {
	m, _ := parseMetric(key)
	return m.subject == "target" || key == "target_health" || key == "target_loss" || key == "same_target"
}

// delaying is how long to put off an enemy's move, and which kind of move it has to be.
type delaying struct {
	Turns int    `json:"turns,omitempty"`
	Move  string `json:"move,omitempty"`
}

func (d delaying) unusual() bool { return d.Turns > 1 || d.Move != "" }

func (g *given) readDelay() delaying {
	o := g.options
	if o == nil {
		return delaying{Turns: 1}
	}
	d := delaying{cmp.Or(o.number("turns", 1), 1), o.text("move")}
	g.reject(d.Turns > 99 || !slices.Contains([]string{"", "attack", "preparation"}, d.Move), "delay needs 1 to 99 turns and a valid move type")
	return d
}

func delays(f *Fight, _ Subject, m moment, d Deed, _ int) {
	f.delayMove(m.rank(f), d.Delay.Turns, d.Delay.Move)
}

func sayDelay(_ *content, d Deed) string {
	return "delay " + cmp.Or(d.Delay.Move, "it") + " by " + plural("turn")(d.Delay.Turns)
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

// checkTarget makes sure it's a pattern that exists, and reads which ranks it covers. The
// ones that start from an enemy work out their ranks from where that enemy is.
func (o *definition) checkTarget(d *Deed) {
	target, ok := d.aim()
	if !ok {
		o.fail("unknown action target %q", d.Target)
		return
	}
	if !target.NeedsEnemy {
		d.Ranks = everyRank
	}
	if d.Target == "ranks" {
		d.Ranks = span{Rank(o.number("first", 1) - 1), Rank(o.number("last", 1) - 1)}
		o.reject(d.Ranks.First < 0 || d.Ranks.Last < d.Ranks.First || d.Ranks.Last >= Ranks, "choose ordered ranks from 1 to 6")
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
