package words

import (
	"fmt"
	"slices"
	"strings"

	core "knifedrop/content"
)

// Now is what an effect has counted so far, and how strong its neighbours make
// it. An empty one is for something that isn't in play.
type Now struct {
	Seen   int
	Used   bool
	Amount int // with its neighbours, or 0 without any
}

// Some lists are shorter, because nothing has happened yet.
func at(now []Now, i int) Now {
	if i < len(now) {
		return now[i]
	}
	return Now{}
}

var limits = map[string]string{"card": "once for each card", "turn": "once a turn", "fight": "once a fight", "ever": "only once"}

// Pace is how often an effect happens.
func pace(e core.Effect) string {
	var parts []string
	if e.Every > 1 {
		parts = append(parts, "every "+ordinal(e.Every)+" time")
	}
	if e.Limit != "" {
		parts = append(parts, limits[e.Limit])
	}
	return strings.Join(parts, ", ")
}

// After puts how far along an effect is behind its words, for planning ahead.
// An author's own words can end in a full stop, and that stays at the end.
func (n Now) after(text string, p *core.Pack, e core.Effect) string {
	words := strings.TrimSuffix(text, ".")
	return words + n.state(p, e) + text[len(words):]
}

func (n Now) state(p *core.Pack, e core.Effect) string {
	var parts []string
	if n.Amount > 0 {
		parts = append(parts, fmt.Sprintf("now %d%s", n.Amount, percent(p.Meaning(e))))
	}
	if n.Seen > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d", n.Seen, e.Every))
	}
	if n.Used {
		parts = append(parts, pick(e.Limit == "turn", "used this turn", "used"))
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}

// Without an amount of its own, an item does nothing until something touches
// it. So say what each neighbour is worth, and not that it starts at 0.
func neighbours(p *core.Pack, e core.Effect, enemy bool) string {
	if e.Near.Add == 0 {
		return outcome(p, e, enemy)
	}
	kind := strings.ReplaceAll(e.Near.Kind, "_", " ")
	each := " for each " + pick(kind == "", "item", kind) + " touching it"
	if e.Amount == 0 {
		e.Amount = e.Near.Add
		return outcome(p, e, enemy) + each
	}
	unit := percent(e)
	if e.Aura != "" {
		unit = " " + p.Auras[e.Aura].Name // and not more turns
	}
	return outcome(p, e, enemy) + fmt.Sprintf(", plus %d%s", e.Near.Add, unit) + each
}

func percent(e core.Effect) string { return pick(core.ActionOf(e.Op).Percent != 0, "%", "") }

// CheckFirst says if the check has to come before the rest. Only the times that pass
// it count, so it's before "every 3rd time". It's also before the name of another
// enemy, or "it" would seem to be that one.
func checkFirst(e core.Effect, enemy bool) bool {
	another := []string{"rank", "enemies", "others", "all", "passed"}
	return e.Every > 1 || enemy && slices.Contains(another, e.Reaches())
}

// Lead says when an effect counts, and when it happens.
func lead(p *core.Pack, e core.Effect, enemy bool) string {
	if !checkFirst(p.Meaning(e), enemy) {
		return pace(e)
	}
	return strings.Trim(strings.TrimSpace(proviso(p, e, enemy))+", "+pace(e), ", ")
}

// Proviso is the check, after what it's about. One with its own text has
// already said it.
func proviso(p *core.Pack, e core.Effect, enemy bool) string {
	if e.Only.Empty() || e.Text != "" {
		return ""
	}
	return " if " + condition(p, e.Only, e.When, enemy)
}

// Condition is a check by itself. When is the moment that it's asked in.
func condition(p *core.Pack, c core.Check, when string, enemy bool) string {
	var parts []string
	if c.Mark != "" {
		parts = append(parts, pick(when == "rolled", "it shows ", "you paid with ")+p.Marks[c.Mark].Name)
	}
	if len(c.Ranks) > 0 {
		parts = append(parts, pick(enemy, "it’s at ", "the enemy is at ")+oneOf(c.Ranks))
	}
	if c.Personal() {
		parts = append(parts, state(p, c, enemy))
	}
	return strings.Join(parts, " and ")
}

// State is what has to be true of somebody: what they have, and how hurt they are.
func state(p *core.Pack, c core.Check, enemy bool) string {
	who := holder(c.On, enemy)
	yours := who == "you"
	if short := map[string]string{"it": "it’s ", "you": "you’re "}[who]; short != "" && !c.Held() {
		return short + atHealth(c.Health)
	}
	var parts []string
	if c.Held() {
		parts = append(parts, pick(yours, "have ", "has ")+number(c)+p.Auras[c.Aura].Name)
	}
	if c.Health > 0 {
		parts = append(parts, pick(yours, "are ", "is ")+atHealth(c.Health))
	}
	return who + " " + strings.Join(parts, " and ")
}

func atHealth(percent int) string { return fmt.Sprintf("at %d%% health or less", percent) }

// OneOf is about one enemy, which can only be at one of them.
func oneOf(list []int) string {
	return strings.NewReplacer("ranks", "rank", " and ", " or ").Replace(ranks(list))
}
