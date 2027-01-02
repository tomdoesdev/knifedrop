package run

import (
	"cmp"
	"slices"

	core "knifedrop/content"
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
	kind := core.KindOf(room.Kind)
	switch {
	case kind.Fights:
		return t.fighter().Engage(t.pack.Encounters[room.Encounter])
	case kind.Exit:
		t.Board.Phase++
		return t.deal(t.pack, t.start.Chapter)
	}
	t.Decision = Decision(kind.Opens)
	return nil
}

func (s *state) recovery() int {
	hp := s.Hero.MaxHP
	return min(max(1, hp*40/100), hp-s.Hero.HP)
}

// Browsing leaves a service available. Rest and removal each consume it.
type leave struct{}
type rest struct{}
type forget struct{ card ID }
type claim struct{ card int } // one-based, or zero to leave the cards

func (leave) apply(t *transaction) error { t.Decision = Table; return nil }
func (rest) apply(t *transaction) error {
	t.Hero.HP += t.recovery()
	t.clearRoom()
	return nil
}
func (c forget) apply(t *transaction) error {
	delete(t.Hero.Branches, c.card)
	t.Hero.Deck = slices.DeleteFunc(t.Hero.Deck, func(x copyID) bool { return x.ID == c.card })
	t.clearRoom()
	return nil
}
func (c claim) apply(t *transaction) error { t.claim(c.card); return nil }

// Taken says if you've paid for a room and have all it gives, apart from what
// you're about to carve.
func (s *state) taken(room copyID) bool { return s.Decision == Carve && room == s.Board.Top() }

// Prize is what a room still has to give.
func (s *state) prize(p *core.Pack, room copyID) core.Reward {
	def := p.Rooms[room.Key]
	all := p.Rewards[cmp.Or(p.Encounters[def.Encounter].Reward, def.Reward)]
	if s.taken(room) {
		return core.Reward{Name: all.Name, Carving: all.Carving}
	}
	return all
}

// The cards on offer in the active room, for this class.
func (s *state) offers(p *core.Pack, class string) []string {
	return s.prize(p, s.Board.Top()).Cards[class]
}

// A shop or a bargain has at most one card. Paying takes it.
func (t *transaction) sold() { t.claim(len(t.offers(t.pack, t.start.Class))) }

func (t *transaction) claim(card int) {
	all := t.prize(t.pack, t.Board.Top())
	t.Hero.Upgrades += all.Upgrades
	t.Hero.Coins += all.Coins
	if card > 0 {
		t.Hero.Deck = append(t.Hero.Deck, t.Copy(all.Cards[t.start.Class][card-1]))
	}
	if all.Gear != "" {
		t.state.gain(t.pack, t.start.Class, all.Gear)
	}
	if all.Carving != (core.Carving{}) {
		t.Decision = Carve // the room stays until you've chosen where
		return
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

func (o *options) claims(room ID, cards int) {
	for i := range cards {
		o.add(Command{Action: "claim", Source: room, Branch: i + 1})
	}
	o.add(Command{Action: "claim", Source: room})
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
