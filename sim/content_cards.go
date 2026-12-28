package sim

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// readCard reads a playable or negative card.
func (in *interpreter) readCard(d *definition) CardKind {
	c := in.cardRules(d)
	in.readWhileUsed(d, &c)
	in.readDescription(d, &c)
	in.readStars(d, &c, in.readCard)
	return c
}

// cardRules builds the effects before any description can refer to them.
func (in *interpreter) cardRules(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), Cost: d.number("cost", 0), Role: readRole(d), Keywords: readKeywords(d), Class: ClassID(d.text("class")), debug: d.debug}
	in.readEnd(d, &c)
	if d.getsInTheWay() {
		in.readNegative(d, &c)
		return c
	}
	c.suits = in.callback(d, "suits")
	in.readPlay(d, &c)
	in.readWait(d, &c)
	if c.Has(Unplayable) && !d.has(onUse) {
		in.readIdle(d, &c)
		return c
	}
	d.need("cost")
	if d.has("choose") {
		readChoices(d, &c)
		return c
	}
	if d.has(string(onStrike)) || d.has(string(onTurn)) {
		in.readPlaced(d, &c)
		return c
	}
	in.readUse(d, &c)
	return c
}

// getsInTheWay says whether this is a negative card. It says what it costs to clear, and not
// what it costs to play. If it says neither, nothing in a fight clears it.
func (d *definition) getsInTheWay() bool {
	return d.has("clear") || !d.has("cost") && !d.has(onUse) && !slices.Contains(d.list("keywords"), string(Unplayable))
}

// readIdle reads a card of yours that you can't play, so all it does is what comes of holding it.
func (in *interpreter) readIdle(d *definition, c *CardKind) {
	if c.onWait == nil {
		d.fail("can't be played, so it needs %s", onWait)
	}
	d.need("text")
	c.Text, c.Signs = d.text("text"), d.signsIn("signs").at(1)
}

// readPlay reads what comes of playing a card, apart from what it does.
func (in *interpreter) readPlay(d *definition, c *CardKind) {
	var deeds []deed
	c.onPlay, deeds = in.readHook(d, momentKind{when: onPlay, nobody: true}, aPlay)
	in.promise(d, deeds)
	c.Loud = slices.ContainsFunc(deeds, func(do deed) bool { return do.noisy })
}

// readEnd reads what a card does when you've won with it still in your deck.
func (in *interpreter) readEnd(d *definition, c *CardKind) {
	var deeds []deed
	c.onFightEnd, deeds = in.readHook(d, momentKind{when: onFightEnd, nobody: true}, aKept)
	in.promise(d, deeds)
	c.Lasts = slices.ContainsFunc(deeds, func(do deed) bool { return do.keeps })
}

// readNegative reads how a card gets in your way, and what clears it, if anything does.
func (in *interpreter) readNegative(d *definition, c *CardKind) {
	d.need("text")
	c.Text, c.stuck, c.beforeBreath = d.text("text"), !d.has("clear"), in.howMuch(d, string(beforeBreath))
	c.Keywords = inOrder(append(c.Keywords, Unplayable))
	var deeds []deed
	c.onClear, deeds = in.readHook(d, momentKind{when: onClear, nobody: true}, aCard)
	in.promise(d, deeds)
	deeds = in.readWait(d, c)
	for _, clear := range d.tables("clear", "clear") {
		c.clearCards, c.clearAttacks = clear.number("cards", 1), clear.number("attacks", 1)
		ways := min(c.clearCards, 1) + min(c.clearAttacks, 1)
		if clear.finish(); ways != 1 {
			d.fail("clear needs one of cards or attacks")
		}
	}
	c.Signs = slices.Concat(in.signing().when(means(SignEnding), deeds), d.signsIn("signs").at(1), c.inTheWay())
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
	if c.stuck {
		return []Signs{means(SignCamping, SignThen, SignClearing)}
	}
	cost := Sign{Means: SignAnyCard, N: c.clearCards}
	if c.clearAttacks > 0 {
		cost = Sign{Means: SignAttackCard, N: c.clearAttacks}
	}
	return []Signs{slices.Concat(Signs{cost}, means(SignThen, SignClearing))}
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

// Items and abilities share the movement requirement with cards. Hand and deck
// keywords would have no effect on an activation, so reject those here.
func (in *interpreter) readQuickUse(d *definition, c *CardKind) {
	c.Keywords = readKeywords(d)
	c.Role = readRole(d)
	for _, word := range c.Keywords {
		if word != Movement {
			d.fail("something you use can't have the keyword %s", word)
		}
	}
	in.readUse(d, c)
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
		c.hits = shows(c.Signs, SignDamaging) // a script can't be looked into, but its signs can
		return
	}
	if !d.has(onUse) {
		d.fail("does nothing")
	}
	if d.text("text") != "" {
		d.fail("doesn't need text, because it's written from what it does")
	}
	u := use{deeds: in.onCard(d, in.readDeeds(d, onUse)), near: near}
	in.sortOut(u, c)
	c.Text = u.describe(d, &in.content, *c)
	c.Signs = in.signing().linesOf(u.deeds)
	c.Play = u.happen
}

const onUse = "on_use"

// shows is whether any of these lines has a sign that means something.
func shows(lines []Signs, means string) bool {
	return slices.ContainsFunc(slices.Concat(lines...), func(s Sign) bool { return s.Means == means })
}

// sortOut works out what kind of card it is, from what it does.
func (in *interpreter) sortOut(u use, c *CardKind) {
	c.Targeted = slices.ContainsFunc(u.deeds, func(do deed) bool { return do.to == toThem })
	for _, do := range u.deeds {
		c.step += do.step
		c.deals = cmp.Or(c.deals, do.deals)
	}
	c.dynamic = u.any(func(d deed) bool { return d.custom })
	c.wide = u.any(deed.hitsRanks)
	c.draws = u.any(func(do deed) bool { return do.draws })
	c.hits = u.any(func(do deed) bool { return do.blow })
	c.reach = u.reach()
	c.swaps = u.any(func(do deed) bool { return do.name == "swap" || do.passes })
	// A swap alone is neutral. Protection gained during the swap is
	// what makes a guarded manoeuvre defensive.
	c.guards = u.any(func(do deed) bool {
		a := in.auras[do.gives]
		return do.guards || a.answers(beforeDodgeCost) || c.swaps && do.name == "gain" && a.adds(DamageStopped) > 0
	})
	c.passes = u.any(func(do deed) bool { return do.passes })
	c.timed = u.any(func(do deed) bool { return do.timed != nil && do.timed(&in.content) })
}

func (in *interpreter) checkCards() error {
	for _, id := range slices.Sorted(maps.Keys(in.cards)) {
		if c := in.cards[id]; c.yours() && !c.taught && !c.handed && !c.debug && c.suits == nil && c.Class == "" {
			return in.wrong("card", string(id), " isn't in anyone's deck, because it has no class, no class starts with it, nothing puts it in your hand, no chain earns it, and it has no suits, so you can't find it")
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
