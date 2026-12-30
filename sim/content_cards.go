package sim

import (
	"cmp"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// readCard reads a playable or negative card.
func (in *interpreter) readCard(d *definition) CardKind {
	c := in.cardRules(d)
	in.readCardAura(d, &c, "while_used")
	in.readDescription(d, &c)
	in.readStars(d, &c, in.readCard)
	return c
}

// cardRules builds the effects before any description can refer to them.
func (in *interpreter) cardRules(d *definition) CardKind {
	c := CardKind{Name: d.text("name"), Role: readRole(d), Keywords: readKeywords(d), Class: ClassID(d.text("class")), debug: d.debug}
	var deeds []Deed
	c.onFightEnd, deeds = in.readHook(d, momentKind{when: onFightEnd, nobody: true}, aKept)
	c.Lasts = slices.ContainsFunc(deeds, func(do Deed) bool { return do.kind().keeps })
	if d.has("clear") || !d.has("cost") && !d.has(onUse) && !c.Has(Unplayable) {
		in.readNegative(d, &c)
		return c
	}
	c.suits = in.memoryWeight(d)
	c.onPlay, deeds = in.readHook(d, momentKind{when: onPlay, nobody: true}, aPlay)
	c.Loud = slices.ContainsFunc(deeds, func(do Deed) bool { return do.kind().noisy })
	c.onWait, _ = in.readHook(d, momentKind{when: onWait, nobody: true}, aHeld)
	if c.Has(Unplayable) && !d.has(onUse) {
		d.reject(c.onWait == nil, "can't be played, so it needs %s", onWait)
		d.need("text")
		c.Text, c.Signs = d.text("text"), d.signsIn("signs").at(1)
		c.Acts = actsIn(c.Signs)
		return c
	}
	d.need("cost")
	in.readCost(d, &c)
	switch {
	case d.has("choose"):
		readChoices(d, &c)
	case d.has(string(onStrike)) || d.has(string(onTurn)):
		in.readPlaced(d, &c)
	default:
		in.readUse(d, &c)
	}
	return c
}

// memoryWeight keeps a declared zero distinct from a missing source.
// Only dynamic weights enter Lua. Preserve the old numeric conversion for
// callbacks, including ignoring a nonnumeric answer.
func (in *interpreter) memoryWeight(d *definition) func(*Person) int {
	if !d.has("suits") {
		return nil
	}
	if d.fields.RawGetString("suits").Type() == lua.LTFunction {
		ask := in.callback(d, "suits")
		return func(p *Person) int {
			n, _ := ask(p).(lua.LNumber)
			return int(n)
		}
	}
	n := d.number("suits", 0)
	return func(*Person) int { return n }
}

// readNegative reads how a card gets in your way, and what clears it, if anything does.
func (in *interpreter) readNegative(d *definition, c *CardKind) {
	if !d.has("description") {
		d.need("text")
	}
	c.Text, c.stuck, c.beforeBreath = d.text("text"), !d.has("clear"), in.howMuch(d, string(beforeBreath))
	c.Keywords = inOrder(append(c.Keywords, Unplayable))
	var deeds []Deed
	c.onClear, _ = in.readHook(d, momentKind{when: onClear, nobody: true}, aCard)
	c.onWait, deeds = in.readHook(d, momentKind{when: onWait, nobody: true}, aHeld)
	if clear := d.record("clear"); clear != nil {
		c.clearCards, c.clearAttacks = clear.number("cards", 1), clear.number("attacks", 1)
		ways := min(c.clearCards, 1) + min(c.clearAttacks, 1)
		if clear.finish(); ways != 1 {
			d.fail("clear needs one of cards or attacks")
		}
	}
	c.Signs = slices.Concat(in.signing().when(means(SignEnding), deeds), d.signsIn("signs").at(1), c.inTheWay())
	c.Acts = actsIn(c.Signs)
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
	if choose := d.record("choose"); choose != nil {
		c.Choose = Choices{Find: choose.number("find", 1), Heal: choose.number("heal", 1)}
		choose.finish()
	}
	d.reject(len(c.Choose.Ways()) < 2, "choose needs both find and heal")
	text := project(c.Choose.Ways(), c.Choose.Describe)
	c.Text = "choose one: " + strings.Join(text, ", or ")
	c.Signs = []Signs{slices.Concat(c.Choose.Signs(Find), means(SignOr), c.Choose.Signs(Heal))}
	c.Acts = actsIn(c.Signs)
	c.Play = func(f *Fight, _ Rank) { f.carryOutChoice(c.Choose) }
}

// Items and abilities share the movement requirement with cards. Hand and deck
// keywords would have no effect on an activation, so reject those here.
func (in *interpreter) readQuickUse(d *definition, c *CardKind) {
	c.Keywords = readKeywords(d)
	c.Role = readRole(d)
	for _, word := range c.Keywords {
		d.reject(word != Movement, "something you use can't have the keyword %s", word)
	}
	in.readUse(d, c)
}

// readUse reads what something does, and writes its text from the same deeds. A script has
// to come with its own text.
func (in *interpreter) readUse(d *definition, c *CardKind) {
	near := in.readZone(d)
	defer func() {
		in.sayZone(d, near, c)
		readOnlyRanks(d, c)
		in.readCanTarget(d, c)
	}()
	if _, ok := d.fields.RawGetString(onUse).(*lua.LFunction); ok {
		d.need("text")
		u := use{script: in.script(d, onUse, acts), near: near}
		c.Text, c.Targeted, c.Play, c.Signs = d.text("text"), d.flag("targeted"), u.happen, d.signsIn("signs").at(0)
		c.Acts = actsIn(c.Signs)
		// A declared role is authoritative even when the artwork changes.
		// Older scripts used a damage sign to choose the attack frame.
		c.hits = c.Role.includes(Offensive) || c.Role == "" && shows(c.Signs, SignDamaging)
		return
	}
	d.reject(!d.has(onUse), "does nothing")
	d.reject(d.text("text") != "", "doesn't need text, because it's written from what it does")
	u := use{deeds: in.onCard(d, in.readDeeds(d, onUse)), near: near}
	in.sortOut(u, c)
	d.reject(c.bends != nil && c.enchants != nil, "can't change one die and enchant another, because you only choose once")
	c.Text = u.describe(d, &in.content, *c)
	c.Signs, c.Acts = in.signing().linesOf(u.deeds), in.signing().acts("", u.deeds)
	c.Play = u.happen
}

const onUse = "on_use"

// shows is whether any of these lines has a sign that means something.
func shows(lines []Signs, means string) bool {
	return slices.ContainsFunc(slices.Concat(lines...), func(s Sign) bool { return s.Means == means })
}

// sortOut works out what kind of card it is, from what it does.
func (in *interpreter) sortOut(u use, c *CardKind) {
	c.Targeted = slices.ContainsFunc(u.deeds, func(do Deed) bool { return do.to() == toThem })
	for _, do := range u.deeds {
		c.step += do.kind().step
		c.deals = cmp.Or(c.deals, do.deals())
	}
	c.dynamic = u.any(Deed.depends)
	c.bends, c.enchants = u.bends(), u.enchants()
	c.wide = u.any(Deed.hitsRanks)
	c.draws = u.any(func(do Deed) bool { return do.kind().draws })
	c.hits = u.any(func(do Deed) bool { return do.kind().blow })
	c.reach = u.reach()
	c.swaps = u.any(func(do Deed) bool { return do.Do == "swap" || do.kind().passes })
	// A swap alone is neutral. Protection gained during the swap is
	// what makes a guarded manoeuvre defensive.
	c.guards = u.any(func(do Deed) bool {
		a := in.auras[do.Aura]
		return do.kind().guards || a.strengthOf(beforeDodgeCost, youHave) > 0 || c.swaps && do.Do == "gain" && a.addsFor(DamageStopped, youHave) > 0
	})
	c.passes = u.any(func(do Deed) bool { return do.kind().passes })
	c.timed = u.any(func(do Deed) bool { return do.timed(&in.content) })
}

func (in *interpreter) checkCards() error {
	for _, id := range every(in.cards) {
		if c := in.cards[id]; c.yours() && !c.taught && !c.handed && !c.debug && c.suits == nil && c.Class == "" {
			return in.wrong("card", string(id), " isn't in anyone's deck, because it has no class, no class starts with it, nothing puts it in your hand, no chain earns it, and it has no suits, so you can't find it")
		}
	}
	return nil
}

func (c content) haveItems(ids []CardID) error {
	id, missing := lacking(ids, func(id CardID) bool { return c.cards[id].Item() })
	return invalidIf(missing, "there's no item called %q", id)
}
