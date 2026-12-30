package engine

import (
	"fmt"
	"knifedrop/engine/internal/core"
	"slices"
)

// The same physical room stays on top while its fight, camp or prize
// is being resolved. Settlement consumes only that room.
func (b *board) active() copyID { return b.Stacks[b.Active][0] }
func (t *transaction) clearRoom() {
	b := &t.Board
	b.Stacks[b.Active] = b.Stacks[b.Active][1:]
	t.Decision = Table
}

func (t *transaction) enter(c Command) {
	b := &t.Board
	b.Active = b.position(c.Source)
	pile := b.Stacks[b.Active]
	switch c.Action {
	case "peek":
		b.Seen[b.Active] = pile[1].ID
		b.Lantern = false
	case "swap":
		b.Seen[b.Active] = pile[0].ID
		pile[1], pile[0] = pile[0], pile[1]
		b.Hook = false
	case "pass":
		t.clearRoom()
	case "enter":
		t.visit(t.pack.Rooms[pile[0].Key])
	}
}

func (t *transaction) visit(room core.Room) {
	switch room.Kind {
	case "portal":
		t.Board.Phase++
		t.deal(t.pack, t.start.Chapter)
	case "camp":
		t.Decision = Camp
	case "fight", "boss":
		t.engage(t.pack.Encounters[room.Encounter])
	default:
		t.Decision = Reward
	}
}

func (s *state) recovery(p *core.Pack, start Start) int {
	hp := p.Classes[start.Class].Health
	return min(hp-s.Hero.HP, max(1, hp*40/100))
}

// A player can browse, take one service, or pass up the opportunity.
func (t *transaction) camp(c Command) {
	switch c.Action {
	case "leave":
		t.Decision = Table
		return
	case "rest":
		t.Hero.HP += t.recovery(t.pack, t.start)
	case "forget":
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
	prize := reward(t.pack, t.pack.Rooms[t.Board.active().Key])
	t.Hero.Upgrades += prize.Upgrades
	if prize.Gear != "" {
		t.Hero.Gear = append(t.Hero.Gear, t.copy(prize.Gear))
	}
	t.clearRoom()
}

// Every combat pile refers to a deck copy by ID. Set the branch on that
// copy and keep the pile reference in sync even for a mid-fight upgrade.
func (t *transaction) upgrade(c Command) {
	t.Hero.Upgrades--
	branch(t.Hero.Deck, c)
	if b := t.Combat; b != nil {
		branch(b.Hand, c)
		branch(b.Draw, c)
		branch(b.Discard, c)
	}
}
func branch(pile []copyID, c Command) {
	for i, card := range pile {
		if card.ID == c.Source {
			pile[i].Branch = c.Branch
		}
	}
}

func (o *options) camp(s *state) {
	o.add(Command{Action: "leave"})
	o.add(Command{Action: "rest", Source: s.Board.active().ID})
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
		if c.Branch != 0 {
			continue
		}
		for i := range p.Cards[c.Key].Branches {
			o.add(Command{Action: "upgrade", Source: c.ID, Branch: i + 1})
		}
	}
}

func (v *View) journey(s *state, p *core.Pack, start Start) {
	v.Lantern, v.Hook = s.Board.Lantern, s.Board.Hook
	v.Heal = s.recovery(p, start)
	if s.Decision == Reward || s.Decision == Camp {
		v.Active = v.Stacks[s.Board.Active]
	}
	for _, piece := range s.Hero.Gear {
		def := p.Gear[piece.Key]
		v.Gear = append(v.Gear, Item{ID: piece.ID, Name: def.Name, Text: def.Text})
	}
	for i, pile := range s.Board.Stacks {
		if len(pile) > 1 && s.Board.Seen[i] == pile[1].ID {
			v.Below[i] = visibleRoom(p, pile[1:])
		}
	}
}

func (r *Room) describe(p *core.Pack, def core.Room) {
	r.Text = def.Text
	prize := reward(p, def)
	r.Prize = prize.Name
	if prize.Gear != "" {
		r.Benefit = p.Gear[prize.Gear].Text
	}
	if prize.Upgrades > 0 {
		r.Benefit = fmt.Sprintf("+%d card upgrade", prize.Upgrades)
	}
}
