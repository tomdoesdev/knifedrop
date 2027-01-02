package words

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

// Terms is the price that applies now, and the condition for the other. Once
// you've paid, there isn't one.
func Terms(v player.View) string {
	if v.Decision != model.Visit {
		return ""
	}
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

// RoomPrice is what a room costs, short enough for its card. It's empty if the
// room costs nothing, or nothing more.
func RoomPrice(r player.Room) string {
	switch {
	case r.Price > 0:
		return Count(r.Price, "coin")
	case r.MaxCost > 0:
		return fmt.Sprintf("+1 threat or −%d max HP at cap", r.MaxCost)
	}
	return ""
}

func Count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// Openings are the ways to get in the way of a move, and the ones that won't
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
	add(e.Releases, "Stopping it ends its guard")
	return out
}

// Intent is the move that an enemy prepares. What it does follows if that's only
// one thing, with nothing to add. Parts has the rest.
func Intent(e player.Enemy) string {
	text := e.Intent
	if len(e.Parts) == 1 && len(Parts(e)) == 0 {
		text += " · " + e.Parts[0].Text
	}
	if e.Guarding != 0 {
		text += fmt.Sprintf(" · guarding rank %d (%d%%)", e.ProtectedRank, e.Protection)
	}
	return text
}

// Lands says when the move comes.
func Lands(e player.Enemy) string {
	switch {
	case e.Due == 0:
		return "now"
	case e.Stopped:
		return "won’t land this turn"
	case e.Due == 1:
		return "this turn"
	}
	return fmt.Sprintf("in %d turns", e.Due)
}

// Parts lists what a move does in order, if that's too much to put after its name:
// more than one thing, or one with something to add.
func Parts(e player.Enemy) []string {
	if len(e.Parts) == 1 {
		if x := e.Parts[0]; about(x) != "" {
			return []string{part(x)}
		}
		return nil
	}
	var out []string
	for i, x := range e.Parts {
		out = append(out, fmt.Sprintf("%d. %s", i+1, part(x)))
	}
	return out
}

func part(x player.MovePart) string {
	if about(x) == "" {
		return x.Text
	}
	return strings.TrimSuffix(x.Text, ".") + " (" + about(x) + ")"
}

// About is what the text of a part can't say by itself.
func about(x player.MovePart) string { return cmp.Or(x.Vain, x.Ends) }

// Vain says why a part for one rank would do nothing if it landed now. Stands says
// if anyone is there, and own is the rank of the enemy itself.
func Vain(x player.MovePart, own int, stands bool) string {
	switch {
	case x.Rank == 0:
		return ""
	case !stands:
		return "nobody is there now"
	case x.Protection > 0 && x.Rank == own:
		return "does nothing now, because that’s its own rank"
	}
	return ""
}

// Breaks says how much more damage would break the move, if damage can.
func Breaks(e player.Enemy) string {
	if e.Break == 0 {
		return ""
	}
	return fmt.Sprintf("Break with %d more damage", e.Break)
}

// MoveParts describes the parts of a move that players may know about. The hits
// are the sizes worked out for this fight, for all of its attacks in order.
// Without them, each is the number that the author wrote.
func MoveParts(p *core.Pack, m core.Move, hits []int) []player.MovePart {
	var out []player.MovePart
	for _, x := range m.All() {
		if x.IsEffect() {
			if !p.Silent(x.Does()) {
				out = append(out, effectPart(p, x.Does()))
			}
			continue
		}
		shown := deedPart(p, x, hits)
		hits = hits[min(len(shown.Hits), len(hits)):]
		out = append(out, shown)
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

func deedPart(p *core.Pack, x core.Part, hits []int) player.MovePart {
	switch {
	case x.Damage > 0:
		sizes := slices.Repeat([]int{x.Damage}, x.Strikes())
		copy(sizes, hits)
		return player.MovePart{Sign: "damage", Harm: true, Hits: sizes, Text: Hits(sizes)}
	case x.Summon != "":
		return player.MovePart{Sign: "summon", Text: "Summon " + p.Enemies[x.Summon].Name}
	}
	return player.MovePart{
		Sign: "shield", Rank: x.Guard, Protection: x.Protection,
		Text: fmt.Sprintf("Protect rank %d by %d%% for %s", x.Guard, x.Protection, Count(x.Duration, "turn")),
		Ends: pick(x.Removable, "can be dispelled", "can’t be dispelled"),
	}
}

func effectPart(p *core.Pack, e core.Effect) player.MovePart {
	does := p.Meaning(e)
	to := does.Reaches()
	out := player.MovePart{
		Sign: cmp.Or(core.ActionOf(does.Op).Sign, "unknown"), // a script only knows when it runs
		Text: cmp.Or(does.Text, happens(p, e, true)), Rank: e.Rank,
		Harm: to == "target" || to == "player" || to == "all",
	}
	if given, ok := p.Auras[does.Aura]; ok && does.Op == "aura" && !given.Hidden {
		out.Ends = pick(given.Kept, "can’t be removed", "can be removed")
	}
	// Expose the announced amount directly. A heal can be capped when it
	// lands, so the timeline must not measure it against today's missing HP.
	switch does.Op {
	case "heal", "block", "lasting":
		out.Amount = does.Amount
	case "lose", "drain":
		if out.Harm {
			out.Amount = does.Amount
		}
	}
	return out
}

// Plain is a whole move inside a sentence.
func Plain(p *core.Pack, m core.Move) string {
	var all []string
	for _, x := range MoveParts(p, m, nil) {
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
