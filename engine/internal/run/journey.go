package run

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/player"
)

func (t *transaction) clearRoom() {
	b := &t.Board
	b.Stacks[b.Active] = b.Stacks[b.Active][1:]
	b.Expose()
	t.Decision = Table
}

// Pile commands name the exposed copy. Choose the pile only after
// validating that the same card is still there.
type pass struct{ room ID }
type enterRoom struct{ room ID }

func (t *transaction) selectPile(id ID) []copyID {
	t.Board.Active = t.Board.Position(id)
	return t.Board.Stacks[t.Board.Active]
}

// The exact item, operation and exposed target were offered together by
// Choices. Spend only that copy, in the same transaction as the effect.
type useTool struct {
	id, room ID
	effect   func(*board)
}

func (c useTool) apply(t *transaction) error {
	for i, item := range t.Board.Belt {
		if item.ID == c.id {
			t.selectPile(c.room)
			t.Board.Belt[i].Remaining--
			c.effect(&t.Board)
			return nil
		}
	}
	return ErrInvalid
}

func (c pass) apply(t *transaction) error { t.selectPile(c.room); t.clearRoom(); return nil }
func (c enterRoom) apply(t *transaction) error {
	pile := t.selectPile(c.room)
	return t.visit(t.pack.Rooms[pile[0].Key])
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

func (s *state) recovery() player.Sum {
	hp := s.Hero.MaxHP
	gain := player.Base(0, "camp", max(1, hp*40/100))
	gain.Limit(hp-s.Hero.HP, "missing health")
	return gain
}

// Browsing leaves a service available. Rest and removal each consume it.
type leave struct{}
type rest struct{}
type forget struct{ card ID }
type claim struct{}

func (leave) apply(t *transaction) error { t.Decision = Table; return nil }
func (rest) apply(t *transaction) error {
	gain := t.recovery()
	t.Hero.HP += gain.Total()
	t.private(Event{Kind: "rest", Source: t.Board.Top().ID, Amount: gain.Total(), Parts: gain})
	t.clearRoom()
	return nil
}
func (c forget) apply(t *transaction) error {
	delete(t.Hero.Branches, c.card)
	t.Hero.Deck = slices.DeleteFunc(t.Hero.Deck, func(x copyID) bool { return x.ID == c.card })
	t.clearRoom()
	return nil
}
func (claim) apply(t *transaction) error { t.claim(); return nil }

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
type upgrade struct {
	card   ID
	branch int
}

func (c upgrade) apply(t *transaction) error {
	t.Hero.Upgrades--
	t.Hero.Branches[c.card] = c.branch
	return nil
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
