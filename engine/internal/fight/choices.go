package fight

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
)

type options struct{ add func(Command) }

// Choices enumerates exact payments and targets, preserving lookalike identities.
func Choices(b *battle, h model.Hero, p *core.Pack, add func(Command)) {
	o := options{add}
	o.fight(b, h, p)
}
func (o *options) fight(b *battle, h model.Hero, p *core.Pack) {
	o.add(Command{Action: "end"})
	o.luck(b)
	for _, card := range b.Hand {
		def := h.Card(card, p)
		o.payments(card.ID, def, b, p)
	}
}

func (o *options) targets(cmd Command, c core.Card, foes []foe) {
	if !c.Targeted() {
		o.add(cmd)
		return
	}
	for i, e := range foes {
		if e.HP > 0 && (len(c.Ranks) == 0 || slices.Contains(c.Ranks, i+1)) {
			cmd.Target = e.ID
			o.add(cmd)
		}
	}
}

// One class action per turn, a loan against the next roll, and one redraw
// per fight solve distinct problems. The selected roll has its own ID.
func (o *options) luck(b *battle) {
	if !b.UsedAbility {
		for _, r := range b.Rolled {
			o.add(Command{Action: "ability", Roll: r.ID})
		}
	}
	if !b.Borrowed {
		o.add(Command{Action: "borrow"})
	}
	if !b.Redrawn {
		o.redraws(b.Hand)
	}
}

// With a five-card hand all subsets fit comfortably. Store IDs in hand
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
