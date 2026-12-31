package state

import (
	"errors"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
)

func (b *Battle) Validate(c *core.Pack, decision model.Decision, ability core.Ability) error {
	if !b.validSize(ability) {
		return errors.New("invalid fight")
	}
	if err := b.conditions(c); err != nil {
		return err
	}
	if err := b.validateDice(c); err != nil {
		return err
	}
	for _, e := range b.Foes {
		if !b.validFoe(c, e) {
			return errors.New("invalid enemy plan")
		}
	}
	return b.validatePending(c, decision)
}
func (b *Battle) validatePending(c *core.Pack, decision model.Decision) error {
	if decision == model.Pick {
		return b.checkOffers(c)
	}
	if b.Pending != nil {
		return errors.New("unexpected continuation")
	}
	return nil
}

func (b *Battle) validSize(ability core.Ability) bool {
	return b.AbilityUses >= 0 && b.AbilityUses <= ability.Charges && len(b.Hand) <= 5 && b.Turn >= 1 && b.Block >= 0 && len(b.Foes) > 0 && len(b.Foes) <= 6
}

func (b *Battle) validFoe(c *core.Pack, e Foe) bool {
	def := c.Enemies[e.Key]
	if e.Due < 1 || e.Move < 0 || e.Move >= len(def.Moves) || e.HP < 0 || e.HP > def.HP {
		return false
	}
	if _, ok := c.Moves[e.Opening]; e.Opening != "" && !ok {
		return false
	}
	return e.Guard.Target == 0 || b.Health(e.Guard.Target) > 0
}
func (b *Battle) conditions(c *core.Pack) error {
	for _, a := range b.Auras {
		if a.Stacks <= 0 || a.Turns < 1 || a.Turns > c.Auras[a.Key].Turns {
			return errors.New("invalid condition")
		}
	}
	return nil
}

// A charge keeps the physical payment after the die leaves the tray. Check
// spent faces before a view or a later payment can index them.
func (b *Battle) validateDice(p *core.Pack) error {
	for _, d := range b.Pool {
		if _, ok := p.Dice[d.Key]; !ok {
			return errors.New("missing die")
		}
	}
	if !b.validResults(p, b.Rolled) {
		return errors.New("invalid die result")
	}
	return b.validateCharges(p)
}
func (b *Battle) validateCharges(p *core.Pack) error {
	for _, paid := range b.Charges {
		if len(paid) == 0 || !b.validResults(p, paid) {
			return errors.New("invalid stored payment")
		}
	}
	return nil
}

func (b *Battle) validResults(p *core.Pack, rolls []Result) bool {
	for _, r := range rolls {
		if r.Face < 1 || r.Face > len(p.Dice[r.Die.Key].Faces) || !slices.Contains(b.Pool, r.Die) {
			return false
		}
		if _, ok := p.Marks[r.Enchantment]; r.Enchantment != "" && !ok {
			return false
		}
	}
	return true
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
