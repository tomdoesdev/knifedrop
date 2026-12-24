package sim

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// readCard reads a card of yours, one from the ground, or a negative one.
func (in *interpreter) readCard(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 0), Reach: d.flag("long_reach"), Loud: d.flag("loud"), Lasts: d.flag("lasts")}
	if d.has("clear") {
		readNegative(d, &c)
		return c
	}
	d.need("cost")
	if d.has("choose") {
		readChoices(d, &c)
		return c
	}
	if d.flag("ground") {
		in.readGroundCard(d, &c)
		return c
	}
	if d.has("strikes") || d.has("stands") {
		in.readPlaced(d, &c)
		return c
	}
	in.readUse(d, &c)
	if c.Reach && !c.Targeted {
		d.fail("long_reach needs something to aim at")
	}
	return c
}

// readNegative reads how a card gets in your way, and what clears it.
func readNegative(d *definition, c *CardKind) {
	d.need("text")
	c.Text, c.NoBreath, c.breaksChains = d.text("text"), d.flag("no_breath"), d.flag("breaks_chains")
	for _, clear := range d.tables("clear", "clear") {
		c.clearCards, c.clearAttacks, c.clearHeld = clear.number("cards", 1), clear.number("attacks", 1), clear.number("unplayed", 1)
		ways := min(c.clearCards, 1) + min(c.clearAttacks, 1) + min(c.clearHeld, 1)
		if clear.finish(); ways != 1 {
			d.fail("clear needs one of cards, attacks, or unplayed")
		}
	}
}

// readChoices reads a card that does one of several things.
func readChoices(d *definition, c *CardKind) {
	for _, choose := range d.tables("choose", "choose") {
		c.Choose = Choices{Find: choose.number("find", 1), Clear: choose.number("clear", 1), Heal: choose.number("heal", 1)}
		choose.finish()
	}
	if len(c.Choose.Ways()) < 2 {
		d.fail("choose needs at least two of find, clear, and heal")
	}
	var text []string
	for _, w := range c.Choose.Ways() {
		text = append(text, c.Choose.Describe(w))
	}
	c.Text = "choose one: " + strings.Join(text, ", or ")
	c.Play = func(f *Fight, _ Rank) { f.carryOutChoice(c.Choose) }
}

func (in *interpreter) readItem(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), item: true, Charges: d.number("charges", 2)}
	if c.Charges > 0 && d.flag("baggage") {
		d.fail("charges are for items you use up in a fight")
	}
	if d.flag("baggage") {
		readBaggage(d, &c)
	} else {
		in.readUse(d, &c)
	}
	return c
}

// readBaggage reads something you only use between fights.
func readBaggage(d *definition, c *CardKind) {
	c.Text = d.text("text")
	if c.Rested = d.number("rested", 1); c.Rested > 0 {
		c.Text = fmt.Sprintf("eat it when you rest, for %d Well Rested", c.Rested)
		return
	}
	d.need("text")
}

// readUse reads what something does, and writes its text from the same numbers.
func (in *interpreter) readUse(d *definition, c *CardKind) {
	u := use{
		damage: d.number("damage", 1), hits: d.number("hits", 2), slip: d.flag("slip"), aside: d.flag("sidestep"), sweeps: d.flag("sweeps"), all: d.flag("everyone"), push: d.flag("push"), drag: d.flag("drag"), delay: d.flag("delay"),
		block: d.number("block", 1), heal: d.number("heal", 1), recover: d.number("recover", 1), draw: d.number("draw", 1),
		script: in.script(d, "play", acts),
	}
	u.targeted = d.flag("targeted") || u.damage > 0 || u.push || u.drag || u.delay || u.evades()
	in.readGiven(d, &u)
	u.check(d)
	c.Targeted, c.Play = u.targeted, u.happen
	c.slips, c.evades, c.draws = u.slip, u.evades(), u.draw > 0
	c.Text = u.readText(d, *c)
}

// readGiven reads the aura it gives, if there is one.
func (in *interpreter) readGiven(d *definition, u *use) {
	stacks, gives := max(1, d.number("stacks", 1)), false
	if u.aura, gives = in.auraNamed(d, "aura", !u.targeted && !u.all); gives {
		u.stacks = stacks
	} else if d.has("stacks") {
		d.fail("stacks needs an aura")
	}
}

// check looks for things that don't make sense together.
func (u use) check(d *definition) {
	if u.sweeps && u.damage == 0 {
		d.fail("sweeps needs damage")
	}
	if u.all && (u.stacks == 0 || u.targeted) {
		d.fail("everyone is for an aura, on a card you don't aim")
	}
	u.checkBlows(d)
}

func (u use) checkBlows(d *definition) {
	if u.hits > 0 && (u.damage == 0 || u.sweeps) {
		d.fail("hits needs damage to one enemy")
	}
	if u.evades() && (u.damage > 0 || u.push || u.drag || u.delay) {
		d.fail("slip and sidestep can't be part of an attack")
	}
}

// readText is the text it came with if it has a script, or one made from the numbers.
func (u use) readText(d *definition, c CardKind) string {
	switch {
	case u.script != nil:
		d.need("text")
		return d.text("text")
	case u.nothing():
		d.fail("does nothing")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the numbers")
	}
	return u.describe(c)
}

func (u use) nothing() bool {
	return u.damage+u.block+u.heal+u.recover+u.draw+u.stacks == 0 && !u.push && !u.drag && !u.delay && !u.evades()
}

// evades is whether it moves you, and not them.
func (u use) evades() bool { return u.slip || u.aside }

func (in *interpreter) checkCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.cards)) {
		if c := in.cards[id]; c.yours() && !c.taught {
			return in.wrong("card", string(id), " isn't in anyone's deck, because no talent gives it to you, and no chain earns it")
		}
	}
	return nil
}

func (c content) haveItems(ids []CardID) error {
	for _, id := range ids {
		if !c.cards[id].Item() {
			return fmt.Errorf("there's no item called %q", id)
		}
	}
	return nil
}
