package words

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine/player"
)

// Both clients show the applicable price and the condition for the other.
func Terms(v player.View) string {
	switch v.Active.Kind {
	case "shop":
		return fmt.Sprintf("Price %s · You have %d", Count(v.Active.Price, "coin"), v.Coins)
	case "bargain":
		alt := fmt.Sprintf("%d maximum health", v.Active.MaxCost)
		if v.Threat == v.MaxThreat {
			return "Threat full. Lose " + alt + " to take the reward, or leave."
		}
		return "+1 threat. In new fights, " + v.NextDanger + ". At maximum threat, lose " + alt + " instead."
	}
	return ""
}

func Count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// Openings are the ways to get in the way of a plan, and the ones that won't
// work.
func Openings(e player.Enemy) []string {
	var out []string
	add := func(ok bool, text string) {
		if ok {
			out = append(out, text)
		}
	}
	add(e.Preventable, "Interruptible")
	add(e.Steady, "Can’t be delayed")
	add(e.Removable, "Guard can be dispelled")
	add(e.Releases, "Break ends guard")
	return out
}

// Intent is the move that an enemy prepares. What it does follows if that's
// only one thing. Parts has the rest.
func Intent(e player.Enemy) string {
	text := e.Intent
	if len(e.Parts) == 1 {
		text += " · " + part(e.Parts[0])
	}
	if e.Guarding != 0 {
		text += fmt.Sprintf(" · guarding rank %d (%d%%)", e.ProtectedRank, e.Protection)
	}
	return text
}

// Parts lists what a move does in order, if it's more than one thing.
func Parts(e player.Enemy) []string {
	if len(e.Parts) < 2 {
		return nil
	}
	out := make([]string, len(e.Parts))
	for i, x := range e.Parts {
		out[i] = fmt.Sprintf("%d. %s", i+1, part(x))
	}
	return out
}

func part(x player.Plan) string {
	if x.Ends == "" {
		return x.Text
	}
	return strings.TrimSuffix(x.Text, ".") + " (" + x.Ends + ")"
}

// Breaks says how much more damage would break the move, if damage can.
func Breaks(e player.Enemy) string {
	if e.Break == 0 {
		return ""
	}
	return fmt.Sprintf("Break with %d more damage", e.Break)
}

// Plans describes the parts of a move that players may know about. The hits
// are the sizes worked out for this fight, for all of its attacks in order.
// Without them, each is the number that the author wrote.
func Plans(p *core.Pack, m core.Move, hits []int) []player.Plan {
	var out []player.Plan
	for _, x := range m.All() {
		if x.IsEffect() {
			if !p.Silent(x.Does()) {
				out = append(out, effectPlan(p, x.Does()))
			}
			continue
		}
		plan := deedPlan(p, x, hits)
		hits = hits[min(len(plan.Hits), len(hits)):]
		out = append(out, plan)
	}
	return out
}

// ExplainMove says what each condition that a move gives would do.
func ExplainMove(p *core.Pack, m core.Move) []player.Condition {
	var all []core.Effect
	for _, x := range m.All() {
		if x.IsEffect() {
			all = append(all, x.Does())
		}
	}
	return explain(p, all, true)
}

func deedPlan(p *core.Pack, x core.Part, hits []int) player.Plan {
	switch {
	case x.Damage > 0:
		sizes := slices.Repeat([]int{x.Damage}, x.Strikes())
		copy(sizes, hits)
		return player.Plan{Sign: "damage", Harm: true, Hits: sizes, Text: Hits(sizes)}
	case x.Summon != "":
		return player.Plan{Sign: "summon", Text: "Summon " + p.Enemies[x.Summon].Name}
	}
	return player.Plan{
		Sign: "shield", Rank: x.Guard, Protection: x.Protection,
		Text: fmt.Sprintf("Protect rank %d by %d%% for %s", x.Guard, x.Protection, Count(x.Duration, "turn")),
		Ends: pick(x.Removable, "can be dispelled", "can’t be dispelled"),
	}
}

func effectPlan(p *core.Pack, e core.Effect) player.Plan {
	does := p.Meaning(e)
	to := does.Reaches()
	plan := player.Plan{
		Sign: cmp.Or(core.ActionOf(does.Op).Sign, "unknown"), // a script only knows when it runs
		Text: cmp.Or(does.Text, happens(p, e, true)), Rank: e.Rank,
		Harm: to == "target" || to == "player" || to == "all",
	}
	if given, ok := p.Auras[does.Aura]; ok && does.Op == "aura" && !given.Hidden {
		plan.Ends = pick(given.Kept, "can’t be removed", "can be removed")
	}
	if plan.Harm && (does.Op == "lose" || does.Op == "drain") {
		plan.Amount = does.Amount
	}
	return plan
}

// Plain is a whole move inside a sentence.
func Plain(p *core.Pack, m core.Move) string {
	var all []string
	for _, x := range Plans(p, m, nil) {
		all = append(all, lower(strings.TrimSuffix(x.Text, ".")))
	}
	return strings.Join(all, ", then ")
}

// Hits is the damage of an attack, before block.
func Hits(sizes []int) string {
	if len(sizes) == 1 {
		return fmt.Sprintf("%d damage", sizes[0])
	}
	if slices.Min(sizes) == slices.Max(sizes) {
		return fmt.Sprintf("%d damage, %d times", sizes[0], len(sizes))
	}
	all := make([]string, len(sizes))
	for i, n := range sizes {
		all[i] = fmt.Sprint(n)
	}
	return List(all) + " damage"
}
