package run

import (
	"slices"

	core "knifedrop/content"
)

func (t *transaction) clearRoom() {
	b := &t.Board
	b.Stacks[b.Active] = b.Stacks[b.Active][1:]
	b.Expose()
	t.Decision = Table
}

func (t *transaction) enter(c Command) error {
	b := &t.Board
	b.Active = b.Position(c.Source)
	pile := b.Stacks[b.Active]
	switch c.Action {
	case "peek":
		b.Seen[b.Active] = pile[1].ID
		b.Lantern = false
	case "swap":
		b.Seen[b.Active] = pile[0].ID
		pile[1], pile[0] = pile[0], pile[1]
		b.Hook = false
		b.Expose()
	case "pass":
		t.clearRoom()
	case "enter":
		return t.visit(t.pack.Rooms[pile[0].Key])
	}
	return nil
}

func (t *transaction) visit(room core.Room) error {
	switch room.Kind {
	case "portal":
		t.Board.Phase++
		return t.deal(t.pack, t.start.Chapter, &t.random)
	case "smith", "shop", "bargain":
		t.Decision = Visit
	case "camp":
		t.Decision = Camp
	case "fight", "boss":
		return t.fighter().Engage(t.pack.Encounters[room.Encounter], t.danger(t.pack, t.start, t.Board.Top().ID))
	default:
		t.Decision = Reward
	}
	return nil
}

func (s *state) recovery() int {
	hp := s.Hero.MaxHP
	return min(hp-s.Hero.HP, max(1, hp*40/100))
}

// A player can browse, take one service, or pass up the opportunity.
func (t *transaction) camp(c Command) {
	switch c.Action {
	case "leave":
		t.Decision = Table
		return
	case "rest":
		t.Hero.HP += t.recovery()
	case "forget":
		delete(t.Hero.Branches, c.Source)
		t.Hero.Deck = slices.DeleteFunc(t.Hero.Deck, func(x copyID) bool { return x.ID == c.Source })
	}
	t.clearRoom()
}

func reward(p *core.Pack, room core.Room) core.Reward {
	if room.Encounter != "" {
		return p.Rewards[p.Encounters[room.Encounter].Reward]
	}
	return p.Rewards[room.Reward]
}

func (t *transaction) claim() {
	prize := reward(t.pack, t.pack.Rooms[t.Board.Top().Key])
	t.Hero.Upgrades += prize.Upgrades
	t.Hero.Coins += prize.Coins
	if id := prize.Cards[t.start.Class]; id != "" {
		t.Hero.Deck = append(t.Hero.Deck, t.Copy(id))
	}
	if prize.Gear != "" {
		t.Hero.Gear = append(t.Hero.Gear, t.Copy(prize.Gear))
	}
	t.clearRoom()
}

// Charge once, then update the owned copy. Combat piles carry only IDs.
func (t *transaction) upgrade(c Command) {
	t.Hero.Upgrades--
	t.Hero.Branches[c.Source] = c.Branch
}

func (o *options) camp(s *state) {
	o.add(Command{Action: "leave"})
	o.add(Command{Action: "rest", Source: s.Board.Top().ID})
	if len(s.Hero.Deck) > 1 {
		for _, c := range s.Hero.Deck {
			o.add(Command{Action: "forget", Source: c.ID})
		}
	}
}

func (o *options) upgrades(s *state, p *core.Pack) {
	if s.Hero.Upgrades == 0 {
		return
	}
	for _, c := range s.Hero.Deck {
		if s.Hero.Branches[c.ID] != 0 {
			continue
		}
		for i := range p.Cards[c.Key].Branches {
			o.add(Command{Action: "upgrade", Source: c.ID, Branch: i + 1})
		}
	}
}
