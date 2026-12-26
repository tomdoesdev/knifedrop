package sim

import "fmt"

// readItem keeps targeting on the quick action. Playing the physical card
// always equips it, even when the action needs an enemy.
func (in *interpreter) readItem(d *definition) CardKind {
	d.need("cost", "hands", "charges")
	g := &Equipment{Hands: d.number("hands", 0), Grants: CardID(d.text("grants")),
		perBlow: d.number("per_blow", 1), moved: d.number("first_moved", 1), miss: d.number("first_miss", 1),
		behind: d.number("first_front", 1), push: d.number("first_push", 1), broken: d.number("first_break", 1)}
	if countWhere([]int{g.perBlow, g.moved, g.miss, g.behind, g.push, g.broken}, func(n int) bool { return n > 0 }) != 1 {
		d.fail("needs exactly one equipment passive")
	}
	if g.Hands > 2 || d.has(onUse) == (g.Grants != "") {
		d.fail("needs 0–2 hands and either on_use or grants")
	}
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 1), Charges: d.number("charges", 1), Gear: g}
	c.Play = func(f *Fight, _ Rank) { f.wear(f.using, f.chosen.Remove) }
	if !d.has(onUse) {
		g.Active.Play = func(f *Fight, _ Rank) { f.hold(g.Grants) }
		c.Signs = []Signs{means(SignBonusCard)}
	} else {
		in.readUse(d, &g.Active)
		c.Signs = g.Active.Signs
	}
	return c
}

// describeItem runs after loading all cards so a grant can reference a later
// definition. Its preview always uses that card's own cost and effects.
func (in *interpreter) describeItem(id CardID) error {
	c := in.cards[id]
	g := c.Gear
	if g == nil {
		return nil
	}
	action := g.Active.Text
	if g.Grants != "" {
		k := in.cards[g.Grants]
		if !k.temporary || k.Play == nil {
			return fmt.Errorf("%s needs a temporary card called %q", id, g.Grants)
		}
		action = fmt.Sprintf("gain %s (%d).", k.Name, k.Cost)
	}
	hands := []string{"Hands free", "One hand", "Two hands"}[g.Hands]
	c.Text = g.passive()
	sign := Sign{Means: SignDamaging, N: max(g.perBlow, g.moved, g.behind, g.push)}
	if g.miss+g.broken > 0 {
		sign = Sign{Means: SignBlocking, N: g.miss + g.broken}
	}
	c.Signs = append([]Signs{{sign}}, c.Signs...)
	full := fmt.Sprintf("%s. %s Quick ×%d: %s", hands, c.Text, c.Charges, action)
	c.Description = Description{{Text: full}}
	in.cards[id] = c
	return nil
}

// passive describes the same values consumed by combat.
func (g Equipment) passive() string {
	switch {
	case g.perBlow > 0:
		return fmt.Sprintf("+%d damage per direct blow.", g.perBlow)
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
