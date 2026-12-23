package sim

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// readCard reads a card that comes from gear, or a negative one.
func (in *interpreter) readCard(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 0), Reach: d.flag("long_reach"), Pay: d.number("pay", 1), Loud: d.flag("loud"), Lasts: d.flag("lasts")}
	if d.has("clear") {
		readNegative(d, &c)
		return c
	}
	d.need("cost")
	if d.has("choose") {
		readChoices(d, &c)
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
	c.Text, c.Stuck, c.NoBreath = d.text("text"), d.flag("stuck"), d.flag("no_breath")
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
	c := CardKind{Name: d.text("name"), Weight: 1, Reusable: d.flag("reusable"), Charges: d.number("charges", 2)}
	if c.Charges > 0 && (c.Reusable || d.flag("baggage")) {
		d.fail("charges are for items you use up in a fight")
	}
	if d.has("weight") {
		c.Weight = d.number("weight", 1)
	}
	switch {
	case d.flag("baggage"):
		readBaggage(d, &c)
	case d.has("applies_to"):
		in.readApplied(d, &c)
	default:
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

// readApplied reads an item that goes on your gear, such as oil.
func (in *interpreter) readApplied(d *definition, c *CardKind) {
	d.need("text")
	c.Text = d.text("text")
	for _, s := range d.list("applies_to") {
		c.AppliesTo = append(c.AppliesTo, d.slot(s))
	}
	c.GearBonus = d.number("attack_bonus", 1)
	if script := in.script(d, "on_block", acts); script != nil {
		c.onBlock = func(f *Fight) { script(f) }
	}
	if c.GearBonus == 0 && c.onBlock == nil {
		d.fail("needs attack_bonus or on_block, or it does nothing")
	}
	c.Play = func(f *Fight, _ Rank) { f.applyToGear() }
}

func readGear(d *definition) GearKind {
	g := GearKind{ID: d.id, Name: d.text("name"), Slot: d.slot(d.text("slot"))}
	d.need("cards")
	g.Cards = ids[CardID](d.list("cards"))
	g.Type, g.Signature, g.MakesWay = d.text("type"), CardID(d.text("signature")), CardID(d.text("makes_way"))
	if g.Type == "" {
		if g.Signature != "" || g.MakesWay != "" {
			d.fail("signature and makes_way need a type")
		}
		return g
	}
	d.need("signature", "makes_way")
	for _, id := range []CardID{g.Signature, g.MakesWay} {
		if !slices.Contains(g.Cards, id) {
			d.fail("%q isn't one of its cards", id)
		}
	}
	return g
}

func readClass(d *definition) Class {
	c := Class{ID: ClassID(d.id), Name: d.text("name"), Text: d.text("text")}
	d.need("text")
	for _, s := range d.tables("skills", "skill") {
		s.need("type", "card", "techniques")
		c.skills = append(c.skills, skill{gear: s.text("type"), card: CardID(s.text("card")), techniques: ids[CardID](s.list("techniques"))})
		s.finish()
	}
	return c
}

// checkGear makes sure every class knows what to do with all the gear, and gives
// each card the slot it's for.
func (in *interpreter) checkGear() error {
	slots := map[string]Slot{} // that each type of gear goes in
	for _, g := range in.gear {
		if err := in.checkPiece(g, slots); err != nil {
			return in.wrong("gear", g.ID, ": %v", err)
		}
	}
	for _, c := range in.classes {
		if err := in.checkClass(c, slots); err != nil {
			return in.wrong("class", string(c.ID), ": %v", err)
		}
	}
	return nil
}

// checkPiece looks at one piece of gear, and notes which slot its type goes in.
func (in *interpreter) checkPiece(g GearKind, slots map[string]Slot) error {
	for _, id := range g.Cards {
		if err := in.fit(id, g.Slot); err != nil {
			return err
		}
	}
	if g.Type == "" {
		return nil
	}
	if s, met := slots[g.Type]; met && s != g.Slot {
		return fmt.Errorf("another %s goes in the %s slot", g.Type, s)
	}
	slots[g.Type] = g.Slot
	return nil
}

// checkClass makes sure a class has one skill for each type of gear.
func (in *interpreter) checkClass(c Class, slots map[string]Slot) error {
	for i, s := range c.skills {
		slot, ok := slots[s.gear]
		if !ok {
			return fmt.Errorf("there's no gear of the type %q", s.gear)
		}
		if slices.ContainsFunc(c.skills[:i], func(o skill) bool { return o.gear == s.gear }) {
			return fmt.Errorf("there are two skills for %q", s.gear)
		}
		if err := in.claim(s, c.ID, slot); err != nil {
			return err
		}
	}
	return c.checkCovers(slices.Sorted(maps.Keys(slots)))
}

// checkCovers makes sure there's a skill for every type of gear.
func (c Class) checkCovers(types []string) error {
	for _, kind := range types {
		if c.with(kind).gear == "" {
			return fmt.Errorf("needs a skill for %q", kind)
		}
	}
	return nil
}

// claim makes a skill's cards belong to its class.
func (in *interpreter) claim(s skill, class ClassID, slot Slot) error {
	for i, id := range append([]CardID{s.card}, s.techniques...) {
		if err := in.fit(id, slot); err != nil {
			return err
		}
		card := in.cards[id]
		if card.Class != "" || slices.ContainsFunc(in.gear, func(g GearKind) bool { return slices.Contains(g.Cards, id) }) {
			return fmt.Errorf("%q belongs to something else already", id)
		}
		card.Class, card.Technique = class, i > 0
		in.cards[id] = card
	}
	return nil
}

// fit gives a card the slot it's for. It can only have one.
func (in *interpreter) fit(id CardID, s Slot) error {
	c, ok := in.cards[id]
	switch {
	case !ok:
		return fmt.Errorf("there's no card called %q", id)
	case c.Item():
		return fmt.Errorf("%q is an item, not a card", id)
	case c.Negative():
		return nil // these don't belong to a slot
	case c.Slot != "" && c.Slot != s:
		return fmt.Errorf("%q is already a card for the %s slot", id, c.Slot)
	}
	c.Slot = s
	in.cards[id] = c
	return nil
}

// readUse reads what something does, and writes its text from the same numbers.
func (in *interpreter) readUse(d *definition, c *CardKind) {
	u := use{
		damage: d.number("damage", 1), sweeps: d.flag("sweeps"), push: d.flag("push"),
		block: d.number("block", 1), heal: d.number("heal", 1), recover: d.number("recover", 1), draw: d.number("draw", 1),
		script: in.script(d, "play", acts),
	}
	u.targeted = d.flag("targeted") || u.damage > 0 || u.push
	stacks, gives := max(1, d.number("stacks", 1)), false
	if u.aura, gives = in.auraNamed(d, "aura", !u.targeted); gives {
		u.stacks = stacks
	} else if d.has("stacks") {
		d.fail("stacks needs an aura")
	}
	if u.sweeps && u.damage == 0 {
		d.fail("sweeps needs damage")
	}

	c.Blocks, c.Targeted, c.Play = u.block > 0, u.targeted, u.happen
	switch {
	case u.script != nil:
		d.need("text")
		c.Text = d.text("text")
	case u.damage+u.block+u.heal+u.recover+u.draw+u.stacks == 0 && !u.push:
		d.fail("does nothing")
	case d.text("text") != "":
		d.fail("doesn't need text, because it's written from the numbers")
	default:
		c.Text = u.describe(*c)
	}
}

func (in *interpreter) checkCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.cards)) {
		if c := in.cards[id]; !c.Item() && !c.Negative() && !c.Lasts && c.Slot == "" {
			return in.wrong("card", string(id), " isn't on any gear, or for any class")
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
