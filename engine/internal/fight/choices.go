package fight

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/model"
)

type options struct {
	add  func(Command)
	pack *core.Pack
}

// Choices enumerates exact payments and targets, preserving lookalike identities.
func Choices(b *battle, h model.Hero, p *core.Pack, class string, add func(Command)) {
	o := options{add, p}
	o.add(Command{Action: "end"})
	o.luck(b, h, p, p.AbilityFor(class))
	for _, card := range b.Hand {
		def := h.Card(card, p)
		o.payments(card.ID, def, b, p)
	}
}

func (o *options) targets(cmd Command, c core.Card, foes []foe) {
	if !o.pack.Targeted(c) {
		o.add(cmd)
		return
	}
	for i, e := range foes {
		if e.HP > 0 && c.Reaches(i+1) {
			cmd.Target = e.ID
			o.add(cmd)
		}
	}
}

// A class action selects one roll, including a matching temporary mark.
// Keep hand redraws and borrowing independent of its charge budget.
func (o *options) luck(b *battle, h model.Hero, p *core.Pack, ability core.Ability) {
	for _, r := range b.Rolled {
		if b.AbilityValue(r, p, ability) != 0 {
			o.add(Command{Action: "ability", Roll: r.ID})
		}
	}
	o.holds(b)
	o.loans(b, h)
	if !b.Redrawn {
		o.redraws(b.Hand)
	}
}

// Holding and letting go are separate moves, so that the same move twice never
// undoes itself.
func (o *options) holds(b *battle) {
	for _, r := range b.Rolled {
		if r.Held {
			o.add(Command{Action: "release", Roll: r.ID})
		} else if b.Holdable(r, o.pack) {
			o.add(Command{Action: "hold", Roll: r.ID})
		}
	}
}

func (o *options) loans(b *battle, h model.Hero) {
	for _, d := range b.Loanable(h.Dice) {
		o.add(Command{Action: "borrow", Source: d.ID})
	}
}

// The largest hand keeps this list to a few hundred. Store IDs in hand
// order so selecting the same copies in another order is still one move.
func (o *options) redraws(hand []copyID) {
	for mask := 1; mask < 1<<len(hand); mask++ {
		c := Command{Action: "redraw"}
		for i, x := range hand {
			if mask&(1<<i) != 0 {
				c.Redraw[i] = x.ID
			}
		}
		o.add(c)
	}
}
