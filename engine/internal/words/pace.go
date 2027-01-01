package words

import (
	"fmt"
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

// Lead says when an effect counts, and when it happens. Only the times that
// pass the check count, so the check has to come before "every 3rd time".
func lead(p *core.Pack, e core.Effect, enemy bool) string {
	often := pace(e)
	if check := strings.TrimSpace(proviso(p, e, enemy)); check != "" && e.Every > 1 {
		return check + ", " + often
	}
	return often
}

// Proviso is the check, after what it's about. One with its own text has
// already said it.
func proviso(p *core.Pack, e core.Effect, enemy bool) string {
	c := e.Only
	if c.Empty() || e.Text != "" {
		return ""
	}
	var parts []string
	if c.Mark != "" {
		parts = append(parts, pick(e.When == "rolled", "it shows ", "you paid with ")+p.Marks[c.Mark].Name)
	}
	if len(c.Ranks) > 0 {
		parts = append(parts, pick(enemy, "it’s at ", "the enemy is at ")+oneOf(c.Ranks))
	}
	if c.Held() {
		parts = append(parts, holder(c.On, enemy)+" "+number(c)+p.Auras[c.Aura].Name)
	}
	return " if " + strings.Join(parts, " and ")
}

// OneOf is about one enemy, which can only be at one of them.
func oneOf(list []int) string {
	return strings.NewReplacer("ranks", "rank", " and ", " or ").Replace(ranks(list))
}
