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
		d.need("text")
		c.Text, c.Stuck, c.NoBreath = d.text("text"), d.flag("stuck"), d.flag("no_breath")
		for _, clear := range d.tables("clear", "clear") {
			c.clearCards, c.clearAttacks, c.clearHeld = clear.number("cards", 1), clear.number("attacks", 1), clear.number("unplayed", 1)
			ways := 0
			for _, n := range []int{c.clearCards, c.clearAttacks, c.clearHeld} {
				ways += min(n, 1)
			}
			if clear.finish(); ways != 1 {
				d.fail("clear needs one of cards, attacks, or unplayed")
			}
		}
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
	c.Play = func(f *Fight, _ Square) { f.carryOutChoice(c.Choose) }
}

// Describe says what a choice does.
func (c Choices) Describe(w Way) string {
	many := func(n int, what string) string {
		if n == 1 {
			return "a " + what
		}
		return fmt.Sprintf("%d %ss", n, what)
	}
	switch w {
	case Find:
		return "find " + many(c.Find, "card") + " in your draw pile"
	case Clear:
		return "clear " + many(c.Clear, "Strain")
	}
	return fmt.Sprintf("heal %d", c.Heal)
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
		c.Text = d.text("text")
		if c.Rested = d.number("rested", 1); c.Rested > 0 {
			c.Text = fmt.Sprintf("eat it when you rest, for %d Well Rested", c.Rested)
		} else if !d.has("while_carried") {
			d.need("text")
		}
	case d.has("applies_to"):
		in.readApplied(d, &c)
	default:
		in.readUse(d, &c)
	}
	if a, ok := in.auraNamed(d, "while_carried", true); ok {
		if a.Lasts > 0 || a.spentBy != "" || a.ends != "" {
			d.fail("%s has to last for as long as you carry this, so it can't end any other way", a.ID)
		}
		c.whileCarried = a.ID
		carried := "while you carry it: " + a.Text
		if c.Text != "" {
			carried = c.Text + ", " + carried
		}
		c.Text = carried
	}
	return c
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
	c.Play = func(f *Fight, _ Square) { f.applyToGear() }
}

func readGear(d *definition) GearKind {
	g := GearKind{ID: d.id, Name: d.text("name"), Slot: d.slot(d.text("slot"))}
	d.need("cards")
	for _, id := range d.list("cards") {
		g.Cards = append(g.Cards, CardID(id))
	}
	g.Type, g.Signature, g.MakesWay = d.text("type"), CardID(d.text("signature")), CardID(d.text("makes_way"))
	g.Found = d.flag("found")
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
// each card the slot it's for. If something's wrong, it also says with what.
func (in *interpreter) checkGear() (string, error) {
	fit := func(id CardID, s Slot) error {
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
	slots := map[string]Slot{} // that each type of gear goes in
	for _, g := range in.gear {
		for _, id := range g.Cards {
			if err := fit(id, g.Slot); err != nil {
				return called("gear", g.ID), err
			}
		}
		if s, met := slots[g.Type]; met && g.Type != "" && s != g.Slot {
			return called("gear", g.ID), fmt.Errorf("another %s goes in the %s slot", g.Type, s)
		}
		slots[g.Type] = g.Slot
	}
	delete(slots, "")
	for _, c := range in.classes {
		what := called("class", string(c.ID))
		for i, s := range c.skills {
			slot, ok := slots[s.gear]
			if !ok {
				return what, fmt.Errorf("there's no gear of the type %q", s.gear)
			}
			if slices.ContainsFunc(c.skills[:i], func(o skill) bool { return o.gear == s.gear }) {
				return what, fmt.Errorf("there are two skills for %q", s.gear)
			}
			for i, id := range append([]CardID{s.card}, s.techniques...) {
				if err := fit(id, slot); err != nil {
					return what, err
				}
				card := in.cards[id]
				if card.Class != "" || slices.ContainsFunc(in.gear, func(g GearKind) bool { return slices.Contains(g.Cards, id) }) {
					return what, fmt.Errorf("%q belongs to something else already", id)
				}
				card.Class, card.Technique = c.ID, i > 0
				in.cards[id] = card
			}
		}
		for _, kind := range slices.Sorted(maps.Keys(slots)) {
			if c.with(kind).gear == "" {
				return what, fmt.Errorf("needs a skill for %q", kind)
			}
		}
	}
	return "", nil
}

// use is what a card, item, or ability does. The fields are in the order they
// happen.
type use struct {
	damage  int
	row     bool // the damage is to a whole row
	push    bool
	block   int
	heal    int
	recover int
	draw    int
	aura    Aura // for whoever it hits, or for you if it isn't aimed
	stacks  int  // of the aura, or 0 if it doesn't give one
	script  script

	targeted bool
}

// readUse reads what something does, and writes its text from the same numbers.
func (in *interpreter) readUse(d *definition, c *CardKind) {
	u := use{
		damage: d.number("damage", 1), row: d.flag("row"), push: d.flag("push"),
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
	if u.row && u.damage == 0 {
		d.fail("row needs damage")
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
		c.Text, c.ranksText = u.describe(*c, false), u.describe(*c, true)
	}
}

// describe says what it does, on a grid or in single file. Scripts have to describe
// themselves.
func (u use) describe(c CardKind, ranks bool) string {
	var text []string
	say := func(applies bool, format string, args ...any) {
		if applies {
			text = append(text, fmt.Sprintf(format, args...))
		}
	}
	where, back := "", "a row"
	if ranks {
		back = fmt.Sprintf("%d ranks", pushRanks)
	}
	if u.row && ranks {
		where = " to it and the ranks either side"
	} else if u.row {
		where = " to a row"
	} else if c.Item() {
		where = " to any enemy"
	}
	say(c.Pay > 0, "lose %d health", c.Pay)
	say(u.damage > 0, "%d damage%s", u.damage, where)
	say(c.Reach, "ignores enemies in the way")
	say(u.push, "push back %s", back)
	say(u.block > 0, "%d block", u.block)
	say(u.heal > 0, "heal %d", u.heal)
	say(u.recover > 0, "lower your exertion by %d", u.recover)
	say(u.draw == 1, "draw a card")
	say(u.draw > 1, "draw %d cards", u.draw)
	if u.stacks > 0 {
		text = append(text, u.aura.named(u.stacks))
	}
	say(c.Reusable, "reusable")
	say(c.Charges > 0, "%d uses", c.Charges)
	return strings.Join(text, ", ")
}

// happen does everything, in order.
func (u use) happen(f *Fight, target Square) {
	getsAura := u.receivers(f, target) // found first, because pushing moves them
	if u.row {
		f.damageRow(target, u.damage)
	} else if u.damage > 0 {
		f.damage(target, u.damage)
	}
	if u.push {
		f.push(target)
	}
	if u.block > 0 {
		f.gainBlock(u.block)
	}
	f.heal(u.heal)
	if u.recover > 0 {
		f.calm(u.recover)
	}
	f.draw(u.draw)
	for _, who := range getsAura {
		f.giveAura(who, u.aura.ID, u.stacks)
	}
	if u.script != nil {
		u.script(f, target)
	}
}

// receivers is everyone who would get its aura.
func (u use) receivers(f *Fight, target Square) []Subject {
	if u.stacks == 0 {
		return nil
	}
	if !u.targeted {
		return []Subject{You}
	}
	var who []Subject
	for _, e := range f.Enemies {
		if e.At == target || u.row && target.swept(e.At) {
			who = append(who, e.num)
		}
	}
	return who
}
