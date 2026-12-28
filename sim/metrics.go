package sim

import (
	"fmt"
	"slices"
	"strings"
)

// A metric is a fact with a subject. Keep the existing simple fact names
// so old rules and saved drafts don't need migrating.
type metric struct {
	kind, subject string
	status        AuraID
}

func parseMetric(key string) (metric, bool) {
	kind, rest, ok := strings.Cut(key, ":")
	if !ok {
		return metric{}, false
	}
	who, id, has := strings.Cut(rest, ":")
	m := metric{kind, who, AuraID(id)}
	switch kind {
	case "offensive", "defensive":
		return m, !has && slices.Contains([]string{"you", "target", "any", "all"}, who)
	case "has":
		return m, has && id != "" && slices.Contains([]string{"you", "target", "any", "all"}, who)
	case "stacks":
		ok = has && id != ""
	case "lost", "health":
		ok = !has && who != "you" && who != "all"
	default:
		return metric{}, false
	}
	return m, ok && slices.Contains([]string{"you", "target", "all", "1", "2", "3", "4", "5", "6"}, who)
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
	if a, found := c.auras[m.status]; !found || a.hidden {
		return fmt.Errorf("unknown or private status %q", m.status)
	}
	return nil
}

func (c *content) checkMetrics(r Rule) error {
	if a, ok := c.auras[r.Aura]; r.Aura != "" && (!ok || a.hidden) {
		return fmt.Errorf("unknown or private aura %q", r.Aura)
	}
	for _, condition := range r.Conditions {
		if err := c.checkBasis(condition.Value); err != nil {
			return err
		}
	}
	return c.checkBasis(r.Value)
}

// A named target follows that combatant. A numbered rank is looked up
// at evaluation time and can be empty after a move.
func (m metric) read(f *Fight, event moment) int {
	if m.kind == "has" || m.kind == "offensive" || m.kind == "defensive" {
		return flagValue(m.present(f, event.them))
	}
	switch m.subject {
	case "you":
		return f.Stacks(You, m.status)
	case "all":
		n := 0
		for _, e := range f.Enemies {
			n += f.Stacks(e.num, m.status)
		}
		return n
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
