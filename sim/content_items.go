package sim

import (
	"fmt"
	"strings"
)

// readItem keeps targeting on the quick action. Playing the physical card
// always equips it, even when the action needs an enemy.
func (in *interpreter) readItem(d *definition) CardKind {
	d.need("cost", "hands")
	g := &Equipment{Hands: d.number("hands", 0), Grants: CardID(d.text("grants")), auras: d.auras("auras"),
		moved: d.number("first_moved", 1), miss: d.number("first_miss", 1),
		behind: d.number("first_front", 1), push: d.number("first_push", 1), broken: d.number("first_break", 1)}
	if countWhere([]int{len(g.auras), g.moved, g.miss, g.behind, g.push, g.broken}, func(n int) bool { return n > 0 }) != 1 {
		d.fail("needs exactly one equipment passive")
	}
	if g.Hands > 2 || d.has(onUse) && g.Grants != "" {
		d.fail("needs 0–2 hands and either on_use or grants")
	}
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 1), Charges: d.number("charges", 1), Gear: g}
	c.Play = func(f *Fight, _ Rank) { f.wear(f.using, f.chosen.Remove) }
	c.Signs = in.readQuick(d, g)
	return c
}

// readQuick reads its quick action, if it has one, and returns how to show that.
func (in *interpreter) readQuick(d *definition, g *Equipment) []Signs {
	quick := d.has(onUse) || g.Grants != ""
	if quick != d.has("charges") || !quick && g.auras == nil {
		d.fail("needs charges and a quick action together, or auras and neither")
	}
	switch {
	case d.has(onUse):
		in.readUse(d, &g.Active)
		return g.Active.Signs
	case quick:
		g.Active.Play = func(f *Fight, _ Rank) { f.hold(g.Grants) }
		return []Signs{means(SignBonusCard)}
	}
	return nil
}

// describeItem runs after loading all cards so a grant can reference a later
// definition. Its preview always uses that card's own cost and effects.
func (in *interpreter) describeItem(id CardID) error {
	c := in.cards[id]
	g := c.Gear
	if g == nil {
		return nil
	}
	action, err := in.quickAction(id, g)
	if err != nil {
		return err
	}
	if err := in.checkWorn(id, g); err != nil {
		return err
	}
	hands := []string{"Hands free", "One hand", "Two hands"}[g.Hands]
	c.Text = in.passive(g)
	c.Signs = append(in.passiveSigns(g), c.Signs...)
	full := hands + ". " + c.Text
	if action != "" {
		full += fmt.Sprintf(" Quick ×%d: %s", c.Charges, action)
	}
	c.Description = Description{{Text: full}}
	in.cards[id] = c
	return nil
}

// quickAction is how to say what activating it does, or nothing if you can't.
func (in *interpreter) quickAction(id CardID, g *Equipment) (string, error) {
	if g.Grants == "" {
		return g.Active.Text, nil
	}
	k := in.cards[g.Grants]
	if !k.temporary || k.Play == nil {
		return "", fmt.Errorf("%s needs a temporary card called %q", id, g.Grants)
	}
	return fmt.Sprintf("gain %s (%d).", k.Name, k.Cost), nil
}

// checkWorn makes sure what it gives you is real, and only ends when you take it off.
func (in *interpreter) checkWorn(id CardID, g *Equipment) error {
	for _, w := range g.auras {
		a, ok := in.auras[w.Aura]
		switch {
		case !ok:
			return in.wrong("item", string(id), ": there's no aura called %q", w.Aura)
		case a.usual != (Term{}) || a.cards != nil:
			return in.wrong("item", string(id), ": %s ends by itself, so it can't be for as long as you wear something", w.Aura)
		}
	}
	return nil
}

// passiveSigns is what it does while you wear it, without words.
func (in *interpreter) passiveSigns(g *Equipment) []Signs {
	if g.miss+g.broken > 0 {
		return []Signs{{{Means: SignBlocking, N: g.miss + g.broken}}}
	}
	if g.auras == nil {
		return []Signs{{{Means: SignDamaging, N: max(g.moved, g.behind, g.push)}}}
	}
	var lines []Signs
	for _, w := range g.auras {
		coin := in.auras[w.Aura].Sign(w.Stacks, Term{})
		coin.On = youHave
		lines = append(lines, Signs{coin})
	}
	return lines
}

// passive describes the same values consumed by combat.
func (in *interpreter) passive(g *Equipment) string {
	switch {
	case g.auras != nil:
		return in.wornText(g)
	case g.moved > 0:
		return fmt.Sprintf("First hit each turn on a foe you moved: +%d damage.", g.moved)
	case g.miss > 0:
		return fmt.Sprintf("First miss each turn: gain %d block.", g.miss)
	case g.behind > 0:
		return fmt.Sprintf("First front hit each turn: deal %d behind it.", g.behind)
	case g.push > 0:
		return fmt.Sprintf("First foe pushed each turn takes %d damage.", g.push)
	default:
		return fmt.Sprintf("First break each turn: gain %d block.", g.broken)
	}
}

// wornText is what its auras do, in their own words.
func (in *interpreter) wornText(g *Equipment) string {
	var text []string
	for _, w := range g.auras {
		text = append(text, capital(in.auras[w.Aura].words(w.Stacks, youHave))+".")
	}
	return strings.Join(text, " ")
}

// stepDeed moves exactly one rank. Ordinary push and drag have different ranges.
func stepDeed(step Rank, text, sign string) func(*given) deed {
	return func(*given) deed {
		return deed{to: toThem, step: step, say: words(text), show: showing(sign), do: at(func(f *Fight, from Rank) { f.stepEnemy(from, step) })}
	}
}

// stepEnemy also guards speculative previews against empty or blocked ranks.
func (f *Fight) stepEnemy(from, step Rank) {
	if !f.canAim(from) || f.checkStep(from, step) != nil {
		return
	}
	if step > 0 {
		f.pushTo(f.enemyAt(from), from+step)
	} else {
		f.pullTo(f.enemyAt(from), from+step, EnemyDragged)
	}
}

// burnFront applies a timed condition without dealing an attack blow.
func burnFront(g *given) deed {
	it := g.gift()
	return deed{gives: it.aura, calls: true, show: it.coins(theyHave), say: func(c *content, _ CardKind) string { return "first three ranks get " + it.named(c) }, do: some(it.n, func(f *Fight, _ Subject, _ moment, n int) {
		for at := range Rank(3) {
			if f.canAim(at) {
				f.giveAura(f.whoIsAt(at), it.aura, n, it.term)
			}
		}
	})}
}

// wideSwing is one attack with two direct blows, including in forecasts.
func wideSwing(g *given) deed {
	q := g.amount("damage")
	return deed{calls: true, blow: true, say: words("%d damage to both front ranks", q), show: signs(SignDamaging, q), do: some(q, func(f *Fight, _ Subject, _ moment, n int) {
		for at := range Rank(2) {
			f.hit(at, n)
		}
	})}
}
