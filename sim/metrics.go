package sim

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// A metric is a fact with a subject. Keep the existing simple fact names
// so old rules and saved drafts don't need migrating.
type metric struct {
	kind, subject string
	status        AuraID
}

// MetricSpec tells action formulas and rule editors which subjects make
// sense for each measure and whether an aura ID is also needed.
type MetricSpec struct {
	Subjects []string
	Aura     bool
}

var metrics = func() map[string]MetricSpec {
	holders := []string{"you", "target", "any", "all"}
	ranks := make([]string, Ranks)
	for i := range ranks {
		ranks[i] = strconv.Itoa(i + 1)
	}
	occupants := slices.Concat(ranks, []string{"target"})
	return map[string]MetricSpec{
		"has": {holders, true}, "offensive": {holders, false}, "defensive": {holders, false},
		"stacks": {slices.Concat([]string{"you", "target", "all"}, ranks), true},
		"lost":   {occupants, false}, "health": {occupants, false},
	}
}()

func parseMetric(key string) (metric, bool) {
	kind, rest, _ := strings.Cut(key, ":")
	who, id, has := strings.Cut(rest, ":")
	spec, ok := metrics[kind]
	m := metric{kind, who, AuraID(id)}
	return m, ok && has == spec.Aura && (!has || id != "") && slices.Contains(spec.Subjects, who)
}

func (t Trigger) supports(key string) bool {
	if slices.Contains(t.Values, key) {
		return true
	}
	m, ok := parseMetric(key)
	return ok && (m.subject != "target" || slices.Contains(t.Values, "target_health"))
}

func (c *content) checkBasis(key string) error {
	m, ok := parseMetric(key)
	if !ok || m.status == "" {
		return nil
	}
	a, found := c.auras[m.status]
	return invalidIf(!found || a.private, "unknown or private status %q", m.status)
}

func (c *content) checkMetrics(r Rule) error {
	if a, ok := c.auras[r.Aura]; r.Aura != "" && (!ok || a.private) {
		return fmt.Errorf("unknown or private aura %q", r.Aura)
	}
	keys := project(r.Conditions, func(cond RuleCondition) string { return cond.Value })
	return checkEach(append(keys, r.Value), c.checkBasis)
}

// A named target follows that combatant. A numbered rank is looked up
// at evaluation time and can be empty after a move.
func (m metric) read(f *Fight, event moment) int {
	if m.kind == "has" || m.kind == "offensive" || m.kind == "defensive" {
		return oneIf(m.present(f, event.them))
	}
	switch m.subject {
	case "you":
		return f.Stacks(You, m.status)
	case "all":
		return f.onEnemies(m.status)
	case "target":
		return m.forEnemy(f, event.them)
	default:
		return m.forEnemy(f, f.whoIsAt(Rank(m.subject[0]-'1')))
	}
}

// Test one holder at a time. Extra stacks on one enemy cannot satisfy
// "every enemy", and neither group matches an empty line.
func (m metric) present(f *Fight, target Subject) bool {
	has := func(who Subject) bool {
		if m.kind == "has" {
			return f.Stacks(who, m.status) > 0
		}
		return slices.ContainsFunc(f.Auras(who), func(a AuraOn) bool { return a.Role.includes(CombatRole(m.kind)) })
	}
	switch m.subject {
	case "you":
		return has(You)
	case "target":
		return target != You && has(target)
	case "any":
		return slices.ContainsFunc(f.inLine(), has)
	default:
		line := f.inLine()
		return len(line) > 0 && !slices.ContainsFunc(line, func(who Subject) bool { return !has(who) })
	}
}

func (m metric) forEnemy(f *Fight, who Subject) int {
	if who == You {
		return 0
	}
	switch m.kind {
	case "lost":
		return f.history.now.targets[who]
	case "health":
		return f.targetHealth(who)
	default:
		return f.Stacks(who, m.status)
	}
}
