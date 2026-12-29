package sim

import (
	"fmt"
	"strings"
)

// readItem reads a piece, and what each star changes about it.
func (in *interpreter) readItem(d *definition) CardKind {
	c := in.itemRules(d)
	in.readStars(d, &c, in.readItem)
	return c
}

// itemRules keeps targeting on what using it does. Playing the physical card
// always equips it, even when the action needs an enemy. It's always free.
func (in *interpreter) itemRules(d *definition) CardKind {
	d.need("auras")
	g := &Equipment{auras: d.auras("auras")}
	c := CardKind{Name: d.text("name"), Charges: d.number("charges", 1), Gear: g, debug: d.debug}
	c.Play = func(f *Fight, _ Rank) { f.wear(f.using) }
	if in.canWear(d, g.auras) {
		c.Text, c.Signs = in.worn(g)
	}
	in.readCardAura(d, &c, "while_worn")
	full := c.Text
	d.reject(d.has(onUse) != d.has("charges"), "needs both charges and on_use if you can use it, or neither")
	if d.has(onUse) {
		in.readQuickUse(d, &g.Active)
		g.Grants = g.Active.deals
		c.Signs = append(c.Signs, g.Active.Signs...)
		if g.Active.Text != "" {
			full += fmt.Sprintf(" Use, %s: %s", plural("charge")(c.Charges), g.Active.Text)
		}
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
		if a.Hidden {
			continue
		}
		if words := a.words(w.Stacks, youHave); words != "" {
			text = append(text, capital(words)+".")
		}
		coin := a.Sign(w.Stacks, Term{})
		coin.On = youHave
		lines = append(lines, Signs{coin})
	}
	return strings.Join(text, " "), lines
}

// stepDeed moves exactly one rank. Ordinary push and drag have different ranges.
func stepDeed(step Rank, text, sign string) *deedBuilder {
	how := EnemyDragged
	if step > 0 {
		how = EnemyPushed
	}
	return fixedDeed(deed{to: toThem, step: step, say: words(text), show: showing(sign), do: at(func(f *Fight, from Rank) {
		// A blocked step in a speculative preview consumes nothing.
		if f.canAim(from) && f.checkStep(from, step) == nil {
			f.forceMove(from, from+step, how)
		}
	})})
}
