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
	in.wornEffects(d, &c)
	full := c.Text
	if d.has(onUse) != d.has("charges") {
		d.fail("needs both charges and on_use if you can use it, or neither")
	}
	if d.has(onUse) {
		in.readQuickUse(d, &g.Active)
		g.Grants = g.Active.deals
		c.Signs = append(c.Signs, g.Active.Signs...)
		full += fmt.Sprintf(" Use, %s: %s", charges(c.Charges), g.Active.Text)
	}
	c.Description = Description{{Text: full}}
	return c
}

// wornEffects gives an item its own hidden aura, just like a class passive.
// Keeping it on the item avoids changing every other source of a shared aura.
func (in *interpreter) wornEffects(d *definition, c *CardKind) {
	for _, own := range d.tables("while_worn", "while_worn") {
		a := Aura{ID: AuraID(own.id), Name: c.Name, MaxStacks: 99, hidden: true, worn: true}
		in.readParts(own, &a)
		own.finish()
		if len(a.parts) == 0 || a.shuffled() != nil {
			d.fail("while_worn needs a lasting effect")
			return
		}
		a.Text = a.words(1, youHave)
		in.auras[a.ID] = a
		c.Gear.auras = append(c.Gear.auras, AuraStack{Aura: a.ID, Stacks: 1})
		c.Text += " " + capital(a.Text) + "."
		c.Signs = append(c.Signs, a.signs(&in.content, 1, youHave)...)
	}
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

func charges(n int) string {
	if n == 1 {
		return "1 charge"
	}
	return fmt.Sprintf("%d charges", n)
}
