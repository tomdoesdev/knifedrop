package run

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/fight"
)

// Choices is the source of legal actions for both validation and input.
// Moving equipment is the one exception: Moves lists that, an item at a time.
// No client needs to solve a payment or guess whether a target is still alive.
func (r *Run) Choices() []Command {
	out := options{number: r.live.Number}
	switch r.live.Decision {
	case Reward:
		out.claims(r.live.Board.Top().ID, len(r.live.offers(r.content.p, r.start.Class)))
	case Carve:
		out.carvings(&r.live, r.content.p)
	case Visit:
		out.service(&r.live, r.content.p, r.start)
	case Camp:
		out.camp(&r.live)
	case Pick:
		for _, card := range r.live.Combat.Pending.Cards {
			out.add(Command{Action: "keep", Source: card.ID})
		}
	case Table:
		out.table(r.live.Board, r.content.p)
	case Fight:
		fight.Choices(r.live.Combat, r.live.Hero, r.content.p, r.start.Class, out.add)
	}
	// Outside combat, spending is immediate. The deck stays read-only
	// during both the fight and a paused card selection.
	if !r.Finished() && r.live.Combat == nil {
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
		if passable(core.KindOf(p.Rooms[pile[0].Key].Kind)) {
			o.add(Command{Action: "pass", Source: id})
		}
		if len(pile) > 1 {
			o.tools(&b, i, p)
		}
	}
}

func passable(kind core.RoomKind) bool { return !kind.Fights && !kind.Exit }

// Generate an exact item and room pair. Neither the UI nor a replay can
// substitute a different copy just because it has the same effect.
func (o *options) tools(b *board, i int, p *core.Pack) {
	pile := b.Stacks[i]
	known := b.Seen[i] == pile[1].ID
	for _, tool := range b.Belt {
		def := p.Tools[tool.Key]
		if tool.Remaining > 0 && def.Accepts(known) {
			o.add(Command{Action: def.Action, Source: tool.ID, Target: pile[0].ID})
		}
	}
}
