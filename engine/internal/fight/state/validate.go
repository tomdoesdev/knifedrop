package state

import (
	"errors"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
)

func (b *Battle) Validate(c *core.Pack, decision model.Decision) error {
	if err := b.validateDice(c); err != nil {
		return err
	}
	for _, e := range b.Foes {
		if e.Due < 1 || e.Move < 0 || e.Move >= len(c.Enemies[e.Key].Moves) {
			return errors.New("invalid enemy plan")
		}
	}
	if decision == model.Pick {
		return b.checkOffers(c)
	}
	if b.Pending != nil {
		return errors.New("unexpected continuation")
	}
	return nil
}

func (b *Battle) validateDice(p *core.Pack) error {
	for _, r := range b.Rolled {
		if r.Face < 1 || r.Face > len(p.Dice[r.Die.Key].Faces) || !slices.Contains(b.Pool, r.Die) {
			return errors.New("invalid die result")
		}
	}
	return nil
}

func (b *Battle) checkOffers(c *core.Pack) error {
	pick := b.Pending
	if pick == nil || len(pick.Cards) != 3 {
		return errors.New("missing offers")
	}
	if !slices.ContainsFunc(b.Discard, func(x copyID) bool { return x.ID == pick.Source }) {
		return errors.New("missing source")
	}
	seen := map[ID]bool{}
	for _, card := range pick.Cards {
		if _, ok := c.Cards[card.Key]; !ok || seen[card.ID] {
			return errors.New("invalid offers")
		}
		seen[card.ID] = true
	}
	return nil
}
