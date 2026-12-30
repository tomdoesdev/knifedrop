package run

import (
	"errors"
	"slices"
)

// Validate the decision directly. Re-executing history would rerun scripts
// and random draws just to display a previously paid choice.
func (r *Run) integrity() error {
	s := &r.live
	if s.Hero.MaxHP <= 0 || s.Hero.HP < 0 || s.Hero.HP > s.Hero.MaxHP || s.Hero.Coins < 0 || s.Hero.Upgrades < 0 {
		return errors.New("invalid resources")
	}
	if err := r.checkRoom(); err != nil {
		return err
	}
	if err := r.validateIdentities(); err != nil {
		return err
	}
	if err := r.checkCards(); err != nil {
		return err
	}
	if !r.Finished() && len(r.Choices()) == 0 {
		return errors.New("no legal choice")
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
	kind := r.content.p.Rooms[s.Board.Top().Key].Kind
	if !allows(s.Decision, kind) {
		return errors.New("wrong active room")
	}
	return nil
}

func allows(d Decision, kind string) bool {
	switch d {
	case Visit:
		return kind == "smith" || kind == "shop" || kind == "bargain"
	case Camp:
		return kind == "camp"
	case Reward:
		return kind == "event" || kind == "chest" || kind == "fight"
	case Victory:
		return kind == "boss"
	default:
		return kind == "boss" || kind == "fight"
	}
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
	for _, list := range [][]copyID{b.Draw, b.Discard, b.Hand} {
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
	source := slices.IndexFunc(b.Discard, func(x copyID) bool { return x.ID == pick.Source })
	card := r.content.p.Cards[b.Discard[source].Key]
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
