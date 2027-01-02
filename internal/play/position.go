package play

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// A page collects lines, and leaves out whatever is empty.
type page []string

func (p *page) say(parts ...string) {
	parts = slices.DeleteFunc(parts, func(s string) bool { return strings.TrimSpace(s) == "" })
	if len(parts) > 0 {
		*p = append(*p, strings.Join(parts, " · "))
	}
}

func (p page) String() string { return strings.Join(p, "\n") }

// Position is everything that matters for the next decision.
func (t *Table) Position() string {
	v := t.run.View()
	var p page
	p.say(fmt.Sprintf("-- Decision %d: %s", v.Number, v.Decision), fmt.Sprintf("%s, phase %d of %d", v.Chapter, v.Phase, v.Phases),
		fmt.Sprintf("%d/%d health", v.HP, v.MaxHP), engine.Count(v.Coins, "coin"), danger(v), spare(v))
	switch {
	case v.Combat != nil:
		t.fight(&p, v)
	case t.run.Finished():
		p.say(over(v))
		return p.String()
	case v.Decision == engine.Table:
		p.table(v)
	default:
		p.room(v.Active)
		p.say(engine.Terms(v))
		p.services(v)
	}
	if v.Decision == engine.Carve {
		p = append(p, pool(v)...)
	}
	p.offers(v)
	p.say("You can: " + actions(t.offers(v)))
	return p.String()
}

func danger(v engine.View) string {
	if v.MaxThreat == 0 {
		return ""
	}
	return fmt.Sprintf("threat %d/%d", v.Threat, v.MaxThreat)
}

func spare(v engine.View) string {
	if v.Upgrades == 0 {
		return ""
	}
	return engine.Count(v.Upgrades, "upgrade") + " to spend"
}

func over(v engine.View) string {
	if v.Decision == engine.Victory {
		return "You won"
	}
	return "You died"
}

func (p *page) table(v engine.View) {
	for i, r := range v.Stacks {
		p.stack(fmt.Sprintf("%d ", i+1), r)
		if under := v.Below[i]; under.ID != 0 {
			p.stack("  Under it: ", under)
		}
	}
	for _, x := range v.Belt {
		if x.ID != 0 {
			p.say(x.Name, fmt.Sprintf("%d of %d left", x.Remaining, x.Charges), x.Text)
		}
	}
}

func (p *page) stack(before string, r engine.Room) {
	if r.ID == 0 {
		p.say(before + "Empty")
		return
	}
	p.say(append([]string{before + r.Name, engine.RoomPrice(r)}, about(r)...)...)
	if r.Count > 1 {
		p.say("  Cards under it: " + fmt.Sprint(r.Count-1))
	}
}

func about(r engine.Room) []string {
	return []string{r.Kind, r.Text, r.Prize, r.Benefit, r.Details, r.Danger, when(r.NoRoom, engine.NoRoom), when(r.NoSpot, engine.NoSpot)}
}

func when(so bool, text string) string {
	if so {
		return text
	}
	return ""
}

func (p *page) room(r engine.Room) { p.say(append([]string{"Here: " + r.Name}, about(r)...)...) }

func (p *page) services(v engine.View) {
	if v.Decision == engine.Camp {
		p.say(fmt.Sprintf("Rest recovers %d health", v.Heal))
	}
	if len(v.Merges) == 0 {
		return
	}
	names := visible(v).name
	for _, m := range v.Merges {
		p.say(fmt.Sprintf("%s (#%d) and %s (#%d) make %s", names[m.Left], m.Left, names[m.Right], m.Right, m.Name), m.Text, when(m.NoRoom, engine.NoRoom))
	}
}

func (p *page) offers(v engine.View) {
	for i, c := range v.Offers {
		p.card(fmt.Sprintf("Card %d: ", i+1), c)
	}
}

func (p *page) card(before string, c engine.Card) {
	p.say(append([]string{before + c.Name, engine.CostLabel(c)}, engine.DescribeCard(c).Lines...)...)
	p.conditions("  ", c.Explains)
}

func (p *page) conditions(before string, all []engine.Condition) {
	for _, c := range all {
		p.say(append([]string{before + engine.DescribeCondition(c)}, c.Effects...)...)
	}
}

func (t *Table) fight(p *page, v engine.View) {
	b := v.Combat
	f, err := t.run.Forecast(engine.Command{Number: v.Number, Action: "end"})
	p.say(fmt.Sprintf("Turn %d", b.Turn), engine.Shield(b.Block, b.Lasting), piles(b), when(err == nil, "end turn now: "+engine.Incoming(f)))
	p.conditions("You have ", b.Auras)
	for i, e := range b.Foes {
		p.foe(i+1, e)
	}
	var all []string
	for _, r := range b.Rolls {
		all = append(all, engine.Face(r))
	}
	p.say("Dice: "+cmp.Or(strings.Join(all, ", "), "none"), fmt.Sprintf("%d to roll next turn", b.ToRoll))
	if text := engine.Kept(f); text != "" {
		p.say("You’ll already have: " + text)
	}
	a := b.Ability
	p.say("Ability: "+a.Name, engine.AbilitySocket(a).Label, fmt.Sprintf("%d of %d left", a.Remaining, a.Charges), a.Text, a.Hint)
	if b.LoanOpen {
		p.say("Borrow: one extra roll now, and that die sits out your next turn")
	}
	for i, c := range b.Hand {
		p.card(fmt.Sprintf("Hand %d: ", i+1), c)
	}
}

func piles(b *engine.Combat) string {
	text := fmt.Sprintf("draw pile %d, discard pile %d", b.Draw, b.Discard)
	if b.Gone > 0 {
		text += fmt.Sprintf(", gone %d", b.Gone)
	}
	return text
}

func (p *page) foe(rank int, e engine.Enemy) {
	name := fmt.Sprintf("%d %s", rank, e.Name)
	if e.HP == 0 {
		p.say(name, "dead")
		return
	}
	p.say(name, fmt.Sprintf("%d/%d health", e.HP, e.MaxHP), engine.Shield(e.Block, e.Lasting), engine.Lands(e), engine.Intent(e), engine.Breaks(e), strings.Join(engine.Openings(e), ", "))
	for _, x := range slices.Concat(engine.Parts(e), e.Effects, e.Plans) {
		p.say("  " + x)
	}
	p.conditions("  Has ", e.Auras)
	p.conditions("  Would give ", e.Explains)
}
