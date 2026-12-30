package sim

import (
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// MostStars is how good one card can get. Every card starts with 1.
const MostStars = 3

// Growth is what you've done to one copy of a card. Another copy of the same card doesn't have it.
type Growth struct {
	Upgrades int        `json:"upgrades,omitempty"` // stars on top of the first
	Fragment FragmentID `json:"fragment,omitempty"` // the memory you've imbued it with
}

// Grown is what you've already done to one copy of a card as you start.
type Grown struct {
	Card CardID `json:"card"`
	Growth
}

// Stars is how many it has, from 1.
func (g Growth) Stars() int { return 1 + g.Upgrades }

// of is what a card is, once you've done this to it.
func (g Growth) of(cat *Catalog, id CardID) CardKind {
	k := id.kind(cat).atStars(g.Stars())
	if g.Fragment != "" {
		k.Keywords = inOrder(slices.Concat(k.Keywords, g.Fragment.kind(cat).Keywords))
	}
	return k
}

// whileUsed is every aura you have only while you're using this copy.
func (g Growth) whileUsed(cat *Catalog, id CardID) []AuraID {
	var all []AuraID
	if own := g.of(cat, id).own; own != "" {
		all = append(all, own)
	}
	if g.Fragment != "" && g.Fragment.kind(cat).helps {
		all = append(all, AuraID(g.Fragment))
	}
	return all
}

// HasRule reports effects whose price depends on combat state. A static
// budget must not treat their display icons as fixed, unconditional gains.
func (c CardKind) HasRule(cat *Catalog) bool {
	return c.dynamic || c.own != "" && c.own.Kind(cat).hasRule() ||
		c.Gear != nil && slices.ContainsFunc(c.Gear.auras, func(stack AuraStack) bool { return stack.Aura.Kind(cat).hasRule() })
}

func (a Aura) hasRule() bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.rule != nil || p.dynamicActions() })
}

func (h hooks) dynamicActions() bool {
	for _, list := range h.does {
		if slices.ContainsFunc(list, Deed.depends) {
			return true
		}
	}
	return false
}

// MostStars is how many stars this card can have, which is 1 if nobody's written any more. Equipment
// can always have them all, because you collect the copies either way.
func (c CardKind) MostStars() int {
	if c.Item() {
		return MostStars
	}
	return c.written()
}

// Changes is whether having that many stars does more than having 1 fewer. Nobody has to write every star
// for equipment.
func (c CardKind) Changes(stars int) bool { return stars > 1 && stars <= c.written() }

// written is how many stars change something about it.
func (c CardKind) written() int { return 1 + len(c.better) }

// AtStars is this card with some stars, as you'd see it before you pay for them.
func (id CardID) AtStars(cat *Catalog, stars int) CardKind { return id.kind(cat).atStars(stars).copy() }

// atStars never changes where a card comes from, only what it does.
func (c CardKind) atStars(stars int) CardKind {
	if stars < 2 || len(c.better) == 0 {
		return c
	}
	k := c.better[min(stars, c.written())-2]
	k.better, k.debug, k.handed, k.taught, k.suits, k.earned, k.Class = c.better, c.debug, c.handed, c.taught, c.suits, c.earned, c.Class
	return k
}

// readStars reads what changes with each star after the first. Each starts from the one before, so
// a file only says what's different.
func (in *interpreter) readStars(d *definition, c *CardKind, read func(*definition) CardKind) {
	t, ok := d.get("stars", lua.LTTable).(*lua.LTable)
	if !ok {
		return
	}
	if t.Len() < 1 || t.Len() > MostStars-1 {
		d.fail("stars should be a list of 1 to %d tables, for the second star and then the third", MostStars-1)
		return
	}
	d.checkList(t, "stars")
	fields := d.fields
	for i := range t.Len() {
		changes, ok := t.RawGetInt(i + 1).(*lua.LTable)
		if !ok {
			d.fail("stars should be a list of tables")
			return
		}
		fields = withChanges(d.L, fields, changes)
		stars := fmt.Sprintf("%d stars", i+2)
		better := &definition{L: d.L, fields: fields, read: map[string]lua.LValueType{"id": lua.LTString}, kind: d.kind, id: d.id + "." + stars, what: d.what + ", " + stars, where: d.where, debug: d.debug}
		c.better = append(c.better, read(better))
		better.finish()
	}
}

// withChanges is some fields, with others in place of them. A change to false takes one away.
func withChanges(l *lua.LState, fields, changes *lua.LTable) *lua.LTable {
	all := l.NewTable()
	fields.ForEach(func(k, v lua.LValue) {
		if k.String() != "stars" {
			all.RawSet(k, v)
		}
	})
	changes.ForEach(func(k, v lua.LValue) {
		if v == lua.LFalse {
			v = lua.LNil
		}
		all.RawSet(k, v)
	})
	return all
}

// readCardAura gives each star level a private aura. Equipment counts
// copies separately, while a card's aura lasts only for its play.
func (in *interpreter) readCardAura(d *definition, c *CardKind, field string) {
	// Worn equipment can supply several permanent grants. A played card
	// has only one private aura slot.
	var owners []*definition
	if field == "while_worn" {
		owners = d.records(field, field)
	} else if own := d.record(field); own != nil {
		owners = []*definition{own}
	}
	for _, own := range owners {
		a := Aura{ID: AuraID(own.id), Name: c.Name, MaxStacks: 1, Passive: true, private: true, worn: field == "while_worn"}
		in.readParts(own, &a)
		own.finish()
		switch {
		case a.worn && (len(a.parts) == 0 || a.shuffled() != nil):
			d.fail("while_worn needs a lasting effect")
			return
		case a.worn:
			a.MaxStacks = 99
		case a.parts == nil:
			d.fail("while_used does nothing")
			return
		default:
			checkUsable(d, a)
		}
		a.Text = a.words(1, youHave)
		in.auras[a.ID] = a
		c.Signs = fitted(append(c.Signs, a.signs(&in.content, 1, youHave)...))
		c.Acts = append(c.Acts, a.acts(&in.content, 1, youHave)...)
		c.attach(a)
	}
}

// A worn bonus follows the equipment's passive text, before its activation.
func (c *CardKind) attach(a Aura) {
	if a.worn {
		c.Gear.auras = append(c.Gear.auras, AuraStack{Aura: a.ID, Stacks: 1})
		if a.Text != "" {
			c.Text += " " + capital(a.Text) + "."
		}
		return
	}
	c.own = a.ID
	if a.Text == "" {
		return // A silent grant still runs while the card is in use.
	}
	if c.Text != "" {
		c.Text += ". "
	}
	c.Text += capital(a.Text)
}

// usable is every moment that can come up while you're using a card.
var usable = []When{onEnemyLoss, onHealthLoss, onAttack, onBlow, onBreak, onBlind, onBlindEarly, onKill, onHit, onPush, onCollide, onClear, onOverexert, onStrike, onAct, onPlay}

// checkUsable makes sure that everything an aura does could happen in the time you have it.
func checkUsable(d *definition, a Aura, also ...When) {
	can := slices.Concat(usable, stoppable, also)
	for _, p := range a.parts {
		for when := range p.on {
			d.reject(!slices.Contains(can, when), "%s can't happen while you use a card", when)
		}
	}
}

// UsualCost is what this copy costs before you're in a fight. It only counts what's always the same,
// such as a fragment that takes 1 off, because anything else depends on the fight.
func (g Growth) UsualCost(cat *Catalog, id CardID) int {
	k, cheaper := g.of(cat, id), 0
	for _, a := range g.whileUsed(cat, id) {
		cheaper += sumOf(a.Kind(cat).parts, func(p part) int { return p.cheaper })
	}
	return max(k.leastCost(), k.Cost-cheaper)
}

// imbuing does something with everything that one card changes in force. It's fine to be in the
// middle of using that card already.
func (f *Fight) imbuing(card Card, do func()) {
	if card.ID == "" { // nothing's being used, such as when an enemy walks into something
		do()
		return
	}
	using := card.Num + 1
	if slices.ContainsFunc(f.grants, func(g grant) bool { return g.from.using == using }) {
		do()
		return
	}
	lent := project(card.whileUsed(f.Catalog, card.ID), func(id AuraID) grant {
		return grant{on: You, aura: id, from: source{name: string(id), using: using}, stacks: 1}
	})
	for _, d := range f.onCards[card.Num] {
		lent = append(lent, d.grants(f.Catalog, using)...)
	}
	f.lending(lent, do)
}

// lending gives you some auras for exactly as long as something takes, even if that's only pricing a card or
// simulating a hit.
func (f *Fight) lending(lent []grant, do func()) {
	if len(lent) == 0 {
		do()
		return
	}
	f.grants = append(f.grants, lent...)
	f.keepUp()
	defer func() {
		f.grants = slices.DeleteFunc(f.grants, func(g grant) bool { return slices.ContainsFunc(lent, g.sameAs) })
		f.keepUp()
	}()
	do()
}
