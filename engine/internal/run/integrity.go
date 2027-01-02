package run

import (
	"errors"
	"slices"

	core "knifedrop/content"
)

// Validate the decision directly. Re-executing history would rerun scripts
// and random draws just to display a previously paid choice.
func (r *Run) integrity() error {
	s := &r.live
	if s.Hero.MaxHP <= 0 || s.Hero.HP < 0 || s.Hero.HP > s.Hero.MaxHP || s.Hero.Coins < 0 || s.Hero.Upgrades < 0 {
		return errors.New("invalid resources")
	}
	for _, check := range []func() error{r.checkRoom, r.validateIdentities, r.checkCards, r.checkPlaces} {
		if err := check(); err != nil {
			return err
		}
	}
	if !r.Finished() && len(r.Choices()) == 0 {
		return errors.New("no legal choice")
	}
	return nil
}

func (r *Run) checkPlaces() error {
	if !r.bag().valid() {
		return errors.New("invalid item place")
	}
	return nil
}

func (r *Run) checkRoom() error {
	s := &r.live
	for _, pile := range s.Board.Stacks {
		if len(pile) == 0 {
			continue
		}
		if _, ok := s.Board.Exposed[pile[0].ID]; !ok {
			return errors.New("missing exposure")
		}
	}
	if s.Decision == Table {
		return nil
	}
	if !s.allowed(r.content.p) {
		return errors.New("wrong active room")
	}
	return nil
}

// Allowed says if the active room can lead to this decision.
func (s *state) allowed(p *core.Pack) bool {
	top := s.Board.Top()
	kind := core.KindOf(p.Rooms[top.Key].Kind)
	switch s.Decision {
	case Visit, Camp, Reward, Victory:
		return kind.Opens == string(s.Decision)
	case Carve:
		return s.prize(p, top).Carving != core.Carving{} // only a room that gives its reward has one
	}
	return kind.Fights // anything else is part of one
}

func (r *Run) checkCards() error {
	seen := map[ID]bool{}
	if !r.allowed(r.live.Hero.Deck, seen) {
		return errors.New("invalid deck ownership")
	}
	b := r.live.Combat
	if b == nil {
		return nil
	}
	seen = map[ID]bool{}
	for _, list := range [][]copyID{b.Draw, b.Discard, b.Hand, b.Gone} {
		if !r.allowed(list, seen) {
			return errors.New("invalid pile or ownership")
		}
	}
	if b.Pending != nil {
		return r.checkPick(seen)
	}
	return nil
}
func (r *Run) allowed(list []copyID, seen map[ID]bool) bool {
	for _, x := range list {
		card, ok := r.content.p.Cards[x.Key]
		if !ok || x.ID <= 0 || x.ID > r.live.Next || seen[x.ID] {
			return false
		}
		if card.Class != "" && card.Class != r.start.Class {
			return false
		}
		seen[x.ID] = true
	}
	return true
}

func (r *Run) checkPick(seen map[ID]bool) error {
	b := r.live.Combat
	pick := b.Pending
	source, _ := b.Played(pick.Source)
	card := r.live.Hero.Card(source, r.content.p)
	if pick.Block != card.ThenBlock || !r.allowed(pick.Cards, seen) {
		return errors.New("invalid continuation")
	}
	for _, offer := range pick.Cards {
		if !slices.Contains(card.Reveal, offer.Key) {
			return errors.New("invalid offer")
		}
	}
	return nil
}
