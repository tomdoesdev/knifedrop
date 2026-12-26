package sim

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// readCard reads a card of yours, one from the ground, or a negative one.
func (in *interpreter) readCard(d *definition) CardKind {
	c := in.cardRules(d)
	in.readDescription(d, &c)
	return c
}

// cardRules builds the effects before any description can refer to them.
func (in *interpreter) cardRules(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 0), Loud: d.flag("loud"), Lasts: d.flag("lasts"), temporary: d.flag("temporary")}
	if d.getsInTheWay() {
		in.readNegative(d, &c)
		return c
	}
	c.suits = in.callback(d, "suits")
	if c.temporary {
		in.readWait(d, &c)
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
	if d.has(string(onStrike)) || d.has(string(onTurn)) {
		in.readPlaced(d, &c)
		return c
	}
	in.readUse(d, &c)
	return c
}

// getsInTheWay says whether this is a negative card.
func (d *definition) getsInTheWay() bool { return d.has("clear") || d.has("stuck") }

// readNegative reads how a card gets in your way, and what clears it, if anything does.
func (in *interpreter) readNegative(d *definition, c *CardKind) {
	d.need("text")
	c.Text, c.NoBreath, c.stuck = d.text("text"), d.flag("no_breath"), d.flag("stuck")
	var deeds []deed
	c.onClear, deeds = in.readHook(d, momentKind{when: onClear, nobody: true}, aCard)
	in.promise(d, deeds)
	deeds = in.readWait(d, c)
	if c.stuck && d.has("clear") {
		d.fail("can't have both stuck and clear")
	}
	for _, clear := range d.tables("clear", "clear") {
		c.clearCards, c.clearAttacks = clear.number("cards", 1), clear.number("attacks", 1)
		ways := min(c.clearCards, 1) + min(c.clearAttacks, 1)
		if clear.finish(); ways != 1 {
			d.fail("clear needs one of cards or attacks")
		}
	}
	c.Signs = append(in.signing().when(means(SignEnding), deeds), c.inTheWay()...)
}

// readWait reads what a card does if you're still holding it when your turn ends.
func (in *interpreter) readWait(d *definition, c *CardKind) []deed {
	var deeds []deed
	c.onWait, deeds = in.readHook(d, momentKind{when: onWait, nobody: true}, aHeld)
	in.promise(d, deeds)
	return deeds
}

// inTheWay is how a negative card says what it does, and what gets rid of it.
func (c CardKind) inTheWay() []Signs {
	var lines []Signs
	if c.NoBreath {
		lines = append(lines, means(SignNo, SignBreathing))
	}
	if c.stuck {
		return append(lines, means(SignCamping, SignThen, SignClearing))
	}
	cost := Sign{Means: SignAnyCard, N: c.clearCards}
	if c.clearAttacks > 0 {
		cost = Sign{Means: SignAttackCard, N: c.clearAttacks}
	}
	return append(lines, slices.Concat(Signs{cost}, means(SignThen, SignClearing)))
}

// readChoices reads a card that does one of several things.
func readChoices(d *definition, c *CardKind) {
	for _, choose := range d.tables("choose", "choose") {
		c.Choose = Choices{Find: choose.number("find", 1), Heal: choose.number("heal", 1)}
		choose.finish()
	}
	if len(c.Choose.Ways()) < 2 {
		d.fail("choose needs both find and heal")
	}
	var text []string
	for _, w := range c.Choose.Ways() {
		text = append(text, c.Choose.Describe(w))
	}
	c.Text = "choose one: " + strings.Join(text, ", or ")
	c.Signs = []Signs{slices.Concat(c.Choose.Signs(Find), means(SignOr), c.Choose.Signs(Heal))}
	c.Play = func(f *Fight, _ Rank) { f.carryOutChoice(c.Choose) }
}

// readUse reads what something does, and writes its text from the same deeds. A script has
// to come with its own text.
func (in *interpreter) readUse(d *definition, c *CardKind) {
	near := in.readZone(d)
	defer func() { in.sayZone(d, near, c) }()
	if _, ok := d.fields.RawGetString(onUse).(*lua.LFunction); ok {
		d.need("text")
		u := use{script: in.script(d, onUse, acts), near: near}
		c.Text, c.Targeted, c.Play, c.Signs = d.text("text"), d.flag("targeted"), u.happen, d.signsIn("signs").at(0)
		return
	}
	if !d.has(onUse) {
		d.fail("does nothing")
	}
	if d.text("text") != "" {
		d.fail("doesn't need text, because it's written from what it does")
	}
	u := use{deeds: in.onCard(d, in.readDeeds(d, onUse)), near: near}
	in.sortOut(d, u, c)
	c.Text = u.describe(d, &in.content, *c)
	c.Signs = in.signing().linesOf(u.deeds)
	c.Play = u.happen
}

const onUse = "on_use"

// sortOut works out what kind of card it is, from what it does.
func (in *interpreter) sortOut(d *definition, u use, c *CardKind) {
	evades := func(do deed) bool { return do.evades != nil && do.evades(&in.content) }
	c.Targeted = slices.ContainsFunc(u.deeds, func(do deed) bool { return do.to == toThem })
	for _, do := range u.deeds {
		c.step += do.step
	}
	c.wide = u.any(func(do deed) bool { return do.name == "wide_swing" })
	c.draws = u.any(func(do deed) bool { return do.draws })
	c.hits = u.any(func(do deed) bool { return do.blow })
	c.calls = u.any(func(do deed) bool { return do.calls })
	c.guards = u.any(func(do deed) bool { return do.guards || in.auras[do.gives].has(weaving) })
	c.evades = u.any(evades)
	c.passes = u.any(func(do deed) bool { return do.passes })
	c.timed = u.any(func(do deed) bool { return do.timed != nil && do.timed(&in.content) })
	if c.evades && u.any(func(do deed) bool { return do.to == toThem && !evades(do) }) {
		d.fail("moves you out of the way, so it can't be part of an attack")
	}
}

func (in *interpreter) checkCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.cards)) {
		if err := in.describeItem(id); err != nil {
			return err
		}
		if c := in.cards[id]; c.yours() && !c.taught && c.suits == nil {
			return in.wrong("card", string(id), " isn't in anyone's deck, because no talent gives it to you, no chain earns it, and it has no suits, so you can't find it")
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
