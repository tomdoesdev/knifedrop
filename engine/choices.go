package engine

import "knifedrop/engine/internal/core"

// Choices is the sole source of legal actions for both validation and input.
// No client needs to solve a payment or guess whether a target is still alive.
func (r *Run) Choices() []Command {
	out := options{number: r.live.Number}
	switch r.live.Decision {
	case Reward:
		out.add(Command{Action: "claim", Source: r.live.Board.active().ID})
	case Camp:
		out.camp(&r.live)
	case Pick:
		for _, card := range r.live.Combat.Pending.Cards {
			out.add(Command{Action: "keep", Source: card.ID})
		}
	case Table:
		out.table(r.live.Board, r.content.p)
	case Fight:
		out.fight(r.live.Combat, r.live.Hero, r.content.p)
	}
	if r.live.Decision == Table || r.live.Decision == Fight {
		out.upgrades(&r.live, r.content.p)
	}
	return out.all
}

type options struct {
	number int
	all    []Command
}

func (o *options) add(c Command) {
	c.Number = o.number
	o.all = append(o.all, c)
}

func (o *options) table(b board, p *core.Pack) {
	for i, pile := range b.Stacks {
		if len(pile) == 0 {
			continue
		}
		id := pile[0].ID
		o.add(Command{Action: "enter", Source: id})
		kind := p.Rooms[pile[0].Key].Kind
		if passable(kind) {
			o.add(Command{Action: "pass", Source: id})
		}
		if len(pile) > 1 {
			o.tools(b, i, pile)
		}
	}
}

func passable(kind string) bool { return kind != "fight" && !terminal(kind) }
func (o *options) tools(b board, i int, pile []copyID) {
	if b.Hook {
		o.add(Command{Action: "swap", Source: pile[0].ID})
	}
	if b.Lantern && b.Seen[i] != pile[1].ID {
		o.add(Command{Action: "peek", Source: pile[0].ID})
	}
}

func (o *options) fight(b *battle, h hero, p *core.Pack) {
	o.add(Command{Action: "end"})
	o.luck(b)
	for _, card := range b.Hand {
		def := h.card(card, p)
		if def.Cost == "free" {
			o.targets(card.ID, 0, def, b.Foes)
			continue
		}
		o.payments(card.ID, def, b, p)
	}
}

func (o *options) payments(id ID, c core.Card, b *battle, p *core.Pack) {
	for _, r := range b.Rolled {
		if pays(r.value(p), c.Cost) {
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
