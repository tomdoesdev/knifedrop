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
		if room.Price <= s.Hero.Coins {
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
func (t *transaction) service(c Command) {
	switch c.Action {
	case "leave":
		t.Decision = Table
	case "accept":
		t.bargain()
	case "buy":
		t.Hero.Coins -= t.pack.Rooms[t.Board.Top().Key].Price
		t.claim()
	case "combine":
		a, b := "", ""
		t.Hero.Gear = slices.DeleteFunc(t.Hero.Gear, func(g copyID) bool {
			switch g.ID {
			case c.Source:
				a = g.Key
			case c.Target:
				b = g.Key
			default:
				return false
			}
			return true
		})
		t.Hero.Gear = append(t.Hero.Gear, t.Copy(t.pack.Combination(a, b)))
	}
}
