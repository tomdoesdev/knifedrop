package fight

import core "knifedrop/content"

// Hide does work that a forecast must leave out, such as a draw or a roll.
// What a script does after that can depend on it. So nothing is refused from
// here on, because that would say what was drawn or rolled.
func (t *Resolver) hide(work func()) {
	seen := false
	t.Disclose(func() {
		seen = true
		work()
	})
	t.dark = t.dark || !seen
	t.forced = true
}

// Sight copies what a script may look at.
func (t *Resolver) sight(at trigger, l listener) core.Sight {
	b := t.Combat
	see := core.Sight{
		Stacks: l.stacks, Turn: b.Turn, Coins: t.Hero.Coins, Threat: t.Threat,
		Draw: len(b.Draw), Discard: len(b.Discard), Gone: len(b.Gone),
		Self: t.person(l.owner), Player: t.person(you),
		Hand: t.faces(b.Hand), Deck: t.faces(t.Hero.Deck), Dice: results(b.Rolled, t.Pack), Paid: results(at.dice, t.Pack),
		Peek: t.peek,
	}
	if at.card.ID != 0 {
		see.Card = t.faces([]copyID{at.card})[0]
	}
	for _, g := range t.Hero.Working(t.Pack.Classes[t.Class]) {
		see.Items = append(see.Items, g.Key)
	}
	for _, id := range t.opposite(at, l) {
		see.Target = t.person(id)
	}
	for _, id := range t.living() {
		see.Enemies = append(see.Enemies, t.person(id))
	}
	return see
}

// Peek is a script looking at cards or dice. A forecast can't see the ones
// that a draw or a roll has just changed, so it says that it isn't sure.
func (t *Resolver) peek() {
	if t.dark {
		t.Open()
	}
}

func (t *Resolver) faces(cards []copyID) []string {
	out := make([]string, len(cards))
	for i, x := range cards {
		out[i] = t.Hero.Face(x, t.Pack)
	}
	return out
}

// A die that nobody has seen land shows nothing yet.
func results(rolled []result, p *core.Pack) (out []core.Shown) {
	for _, r := range rolled {
		if r.Face > 0 {
			out = append(out, core.Shown{Value: r.Value(p), Mark: r.Mark(p)})
		}
	}
	return out
}

func (t *Resolver) person(id ID) core.Person {
	e := t.Combat.Foe(id)
	if e == nil && id != you {
		return core.Person{} // it died, and another enemy took its place
	}
	hp, full := t.health(id)
	block, lasting := t.shields(id)
	who := core.Person{Health: *hp, Full: full, Block: *block, Lasting: *lasting, Auras: t.seen(id)}
	if e != nil {
		who.Key, who.Rank = e.Key, t.rank(id)
		t.plan(&who, *e)
	}
	return who
}

// Plan is the move that the player can see, before anything changes its size.
func (t *Resolver) plan(who *core.Person, e foe) {
	m := e.Plan(t.Pack)
	who.Due, who.Move, who.Break = e.Due, e.Moving(t.Pack), max(0, m.Threshold-e.Taken)
	for _, x := range m.All() {
		if x.Damage > 0 {
			who.Damage, who.Hits = x.Damage, x.Strikes()
			return
		}
	}
}

func (t *Resolver) seen(id ID) core.Auras {
	out := core.Auras{}
	list := t.auras(id)
	if list == nil {
		return out
	}
	for _, a := range *list {
		h, more := out[a.Key]
		turns := max(h.Turns, a.Turns)
		if more && min(h.Turns, a.Turns) == 0 {
			turns = 0 // one of them has no limit
		}
		out[a.Key] = core.Held{Stacks: h.Stacks + a.Stacks, Turns: turns}
	}
	return out
}
