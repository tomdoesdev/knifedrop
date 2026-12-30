package run

import (
	core "knifedrop/content"
	"knifedrop/engine/player"
	"slices"
)

// The same list drives legal commands and the outcome shown before merging.
func merges(s *state, p *core.Pack) []player.Merge {
	var out []player.Merge
	for i, a := range s.Hero.Gear {
		for _, b := range s.Hero.Gear[i+1:] {
			key := p.Combination(a.Key, b.Key)
			if key == "" {
				continue
			}
			gear := p.Gear[key]
			out = append(out, player.Merge{Left: a.ID, Right: b.ID, Name: gear.Name, Text: gear.Text})
		}
	}
	return out
}

func (o *options) service(s *state, p *core.Pack, start Start) {
	room := p.Rooms[s.Board.Top().Key]
	o.add(Command{Action: "leave"})
	switch room.Kind {
	case "bargain":
		if affordable(s, p.Chapters[start.Chapter], room) {
			o.add(Command{Action: "accept", Source: s.Board.Top().ID})
		}
	case "shop":
		if price(s.Board.Top(), p).Total() <= s.Hero.Coins {
			o.add(Command{Action: "buy", Source: s.Board.Top().ID})
		}
	case "smith":
		for _, m := range merges(s, p) {
			o.add(Command{Action: "combine", Source: m.Left, Target: m.Right})
		}
	}
}

func affordable(s *state, ch core.Chapter, room core.Room) bool {
	return s.Board.Threat < len(ch.Danger) || s.Hero.MaxHP > room.MaxCost
}

// One stock lot per shop. Browsing leaves it available. A forge remains
// available after a merge and never sees the deck or its upgrade records.
type buy struct{}
type accept struct{}
type combine struct{ left, right ID }

func price(room copyID, p *core.Pack) player.Sum {
	return player.Base(room.ID, "shop", p.Rooms[room.Key].Price)
}
func (buy) apply(t *transaction) error {
	bill := price(t.Board.Top(), t.pack)
	t.Hero.Coins -= bill.Total()
	t.private(Event{Kind: "price", Source: t.Board.Top().ID, Amount: bill.Total(), Parts: bill})
	t.claim()
	return nil
}
func (accept) apply(t *transaction) error { t.bargain(); return nil }
func (c combine) apply(t *transaction) error {
	a, b := "", ""
	t.Hero.Gear = slices.DeleteFunc(t.Hero.Gear, func(g copyID) bool {
		switch g.ID {
		case c.left:
			a = g.Key
		case c.right:
			b = g.Key
		default:
			return false
		}
		return true
	})
	t.Hero.Gear = append(t.Hero.Gear, t.Copy(t.pack.Combination(a, b)))
	return nil
}
