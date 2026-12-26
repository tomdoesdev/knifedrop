package sim

import (
	"fmt"
	"strings"
)

// readItem keeps targeting on the quick action. Playing the physical card
// always equips it, even when the action needs an enemy.
func (in *interpreter) readItem(d *definition) CardKind {
	d.need("cost", "hands", "auras")
	g := &Equipment{Hands: d.number("hands", 0), auras: d.auras("auras")}
	if g.Hands > 2 {
		d.fail("needs 0–2 hands")
	}
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 1), Charges: d.number("charges", 1), Gear: g}
	c.Play = func(f *Fight, _ Rank) { f.wear(f.using, f.chosen.Remove) }
	if in.canWear(d, g.auras) {
		c.Text, c.Signs = in.worn(g)
	}
	full := []string{"Hands free", "One hand", "Two hands"}[min(g.Hands, 2)] + ". " + c.Text
	if d.has(onUse) != d.has("charges") {
		d.fail("needs both charges and on_use for a quick action, or neither")
	}
	if d.has(onUse) {
		in.readUse(d, &g.Active)
		g.Grants = g.Active.deals
		c.Signs = append(c.Signs, g.Active.Signs...)
		full += fmt.Sprintf(" Quick ×%d: %s", c.Charges, g.Active.Text)
	}
	c.Description = Description{{Text: full}}
	return c
}

// canWear makes sure what it gives you is real, and only ends when you take it off.
func (in *interpreter) canWear(d *definition, auras []AuraStack) bool {
	for _, w := range auras {
		a, ok := in.auras[w.Aura]
		switch {
		case !ok:
			d.fail("there's no aura called %q", w.Aura)
			return false
		case a.usual != (Term{}) || a.shuffled() != nil:
			d.fail("%s ends by itself, so it can't be for as long as you wear something", w.Aura)
		}
	}
	return true
}

// worn is what it does while you wear it, in its auras' own words, and without any.
func (in *interpreter) worn(g *Equipment) (string, []Signs) {
	var text []string
	var lines []Signs
	for _, w := range g.auras {
		a := in.auras[w.Aura]
		text = append(text, capital(a.words(w.Stacks, youHave))+".")
		coin := a.Sign(w.Stacks, Term{})
		coin.On = youHave
		lines = append(lines, Signs{coin})
	}
	return strings.Join(text, " "), lines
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
