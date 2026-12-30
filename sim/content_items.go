package sim

import (
	"fmt"
	"strings"
)

// Exploration items share the item namespace, but belong to a level loadout.
// Keeping them out of the combat catalog prevents accidental draws or equips.
func (in *interpreter) registerItem(d *definition) {
	if !d.has("exploration") {
		in.cards[CardID(d.id)] = in.readItem(d)
		return
	}
	d.need("text", "charges")
	t := StackTool{ID: d.id, Name: d.text("name"), Effect: d.text("exploration"),
		Text: d.text("text"), Art: stackArt(d), Charges: d.number("charges", 1)}
	d.reject(t.Effect != "peek" && t.Effect != "swap", "exploration should be peek or swap")
	d.reject(t.ID == "" || t.Name == "" || t.Text == "", "an exploration item needs an id, name and text")
	in.tools[t.ID] = t
}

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
		c.Acts = actsIn(c.Signs)
	}
	in.readCardAura(d, &c, "while_worn")
	full := c.Text
	d.reject(d.has(onUse) != d.has("charges"), "needs both charges and on_use if you can use it, or neither")
	if d.has(onUse) {
		in.readQuickUse(d, &g.Active)
		g.Grants = g.Active.deals
		c.Signs, c.Acts = append(c.Signs, g.Active.Signs...), append(c.Acts, g.Active.Acts...)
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
