package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"slices"
)

type Redraw [core.MaxHand]ID

func (c Redraw) Apply(t *Resolver) error {
	b := t.Combat
	b.Redrawn = true
	t.hide(func() { t.replaceCards(c) })
	return nil
}

// Hold the rejected copies aside until every alternative has been dealt.
// A short deck can return some of them only to fill the remaining gaps.
func (t *Resolver) replaceCards(c Redraw) {
	b := t.Combat
	kept := b.Hand[:0]
	var back []copyID
	for i, card := range b.Hand {
		if c[i] != 0 {
			back = append(back, card)
			continue
		}
		kept = append(kept, card)
	}
	b.Hand = kept
	other := min(len(back), len(b.Draw)+len(b.Discard))
	for range other {
		t.draw()
	}
	b.Draw = slices.Concat(b.Draw, back)
	luck.Shuffle(&t.Draws, b.Draw)
	for range len(back) - other {
		t.draw()
	}
	t.Emit(Event{Kind: "redraw", Amount: len(back)})
}

// A loan rerolls one owned die without replacing it. Sit that die out
// next turn, then discharge the debt. Extra combat dice are independent.
func (t *Resolver) borrow(id ID) error {
	b := t.Combat
	b.Borrowed = id
	d := t.Hero.Dice[slices.IndexFunc(t.Hero.Dice, func(d die) bool { return d.ID == id })]
	return t.rollOne(d, Event{Kind: "borrow", Source: id})
}

// RollOne announces an extra or borrowed roll immediately. Turn-start rolls
// wait for auras to wake before their bindings can answer.
func (t *Resolver) rollOne(d die, event Event) error {
	r := t.roll(d)
	parent := event.Parent
	if r.Face != 0 {
		event.Target = r.ID
		parent = t.Emit(event)
	}
	return t.rolled(r, parent)
}

// Roll returns the exact result that landed. A forecast knows which die
// rolled but leaves its face and ID undisclosed and the tray untouched.
func (t *Resolver) roll(d die) result {
	r := result{Die: d}
	t.hide(func() { r = t.put(d, t.side()) })
	return r
}

// Put also handles dice that enter the tray without being rolled.
func (t *Resolver) put(d die, face int) result {
	t.Next++
	r := result{ID: t.Next, Die: d, Face: face}
	t.Combat.Rolled = append(t.Combat.Rolled, r)
	return r
}

// Give listeners a complete snapshot. A borrowed die can have two results
// in the tray, each with its own mark. Only a real roll can run scripts.
func (t *Resolver) rolled(r result, parent int) error {
	if t.over() {
		return nil
	}
	at := trigger{when: "rolled", parent: parent, dice: []result{r}, as: haveLanded}
	if r.Face == 0 {
		return t.dispatch(at, t.certain(t.listeners(at)))
	}
	at.amount = r.Value(t.Pack)
	return t.react(at)
}

func (t *Resolver) certain(list []listener) []listener {
	n := len(list)
	list = slices.DeleteFunc(list, func(l listener) bool { return t.Pack.Meaning(l.effect).Script != "" })
	if len(list) < n {
		t.Preview.open()
	}
	return list
}

// Hold keeps a die for your next turn with the same face up, or changes your
// mind about that.
type Hold struct {
	Roll ID
	On   bool
}

func (c Hold) Apply(t *Resolver) error {
	t.inTray(c.Roll).Held = c.On
	kind := "release"
	if c.On {
		kind = "hold"
	}
	t.Emit(Event{Kind: kind, Target: c.Roll})
	return nil
}

// InTray is a result that you can still spend.
func (t *Resolver) inTray(id ID) *result {
	rolled := t.Combat.Rolled
	return &rolled[slices.IndexFunc(rolled, func(r result) bool { return r.ID == id })]
}

// Grow raises the number on a die that you held. Past the highest, the rest
// becomes another die for this turn, if there's room. Nobody rolled that one,
// so nothing answers it.
func (t *Resolver) grow(l listener, req core.Request, parent int) {
	r := t.inTray(l.roll.ID)
	more := min(req.Amount, core.Highest-r.Value(t.Pack))
	if more > 0 {
		r.Growth += more
		t.Emit(Event{Kind: "grow", Source: l.source, Target: r.ID, Amount: more, Parent: parent})
	}
	rest := req.Amount - more
	if rest == 0 || t.diceLeft() <= 0 {
		return
	}
	d := t.Die(t.Pack, req.Die)
	t.Combat.Lend(d, 1)
	split := t.put(d, t.Pack.Dice[req.Die].Showing(rest))
	t.Emit(Event{Kind: "split", Source: l.roll.ID, Target: split.ID, Amount: rest, Parent: parent})
}

// DiceLeft is how many more dice there's room for.
func (t *Resolver) diceLeft() int { return t.Pack.Rules.MaxDice - len(t.Combat.Pool) }

// Held lets a die that you held answer the start of your turn.
func (t *Resolver) held(roll ID, parent int) error {
	if t.over() {
		return nil
	}
	return t.react(t.stillHeld(roll, parent))
}

// StillHeld is that moment, with the number that the die shows by now.
func (t *Resolver) stillHeld(roll ID, parent int) trigger {
	r := *t.inTray(roll)
	return trigger{when: "held", parent: parent, amount: r.Value(t.Pack), dice: []result{r}, as: wereHeld}
}

// ClearTray gets everything about your dice ready for a new turn. Nothing here
// is secret, so a forecast does it too.
func (t *Resolver) clearTray() {
	b := t.Combat
	if t.Pack.AbilityFor(t.Class).Refresh == "turn" {
		b.AbilityUses = 0
	}
	b.Rolled, b.Waiting = slices.DeleteFunc(b.Rolled, func(r result) bool { return !r.Held }), nil
	for i := range b.Rolled {
		b.Rolled[i].Held = false // you choose again each turn
	}
	b.Resting, b.Borrowed = b.Borrowed, 0
}

// Flip the physical face even if the die has two sides with the same
// value. This is an intentional change to the roll, not a new die.
func (t *Resolver) ability(id ID) {
	b := t.Combat
	b.AbilityUses++
	r := t.inTray(id)
	*r = r.Turned(t.Pack.AbilityFor(t.Class))
	t.Emit(Event{Kind: "ability", Source: id, Amount: r.Value(t.Pack)})
}
