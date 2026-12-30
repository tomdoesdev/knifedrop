package fight

import (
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
		if def.Cost == "free" {
			o.targets(card.ID, 0, def, b.Foes)
			continue
		}
		o.payments(card.ID, def, b, p)
	}
}

func (o *options) payments(id ID, c core.Card, b *battle, p *core.Pack) {
	for _, r := range b.Rolled {
		if pays(r.Value(p), c.Cost) {
			o.targets(id, r.ID, c, b.Foes)
		}
	}
}

func (o *options) targets(id, roll ID, c core.Card, foes []foe) {
	cmd := Command{Action: "play", Source: id, Roll: roll}
	if c.Damage == 0 {
		o.add(cmd)
		return
	}
	for _, enemy := range foes {
		if enemy.HP > 0 {
			cmd.Target = enemy.ID
			o.add(cmd)
		}
	}
}

func pays(value int, cost string) bool {
	switch cost {
	case "odd":
		return value%2 == 1
	case "even":
		return value%2 == 0
	case "high":
		return value >= 4
	default:
		return cost == "any"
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
