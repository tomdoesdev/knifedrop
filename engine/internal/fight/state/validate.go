package state

import (
	"errors"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
)

func (b *Battle) Validate(c *core.Pack, decision model.Decision, ability core.Ability) error {
	if !b.validSize(c, ability) {
		return errors.New("invalid fight")
	}
	if !validAuras(c, b.Auras) {
		return errors.New("invalid aura")
	}
	if !b.validTallies() {
		return errors.New("invalid count")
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

func (b *Battle) validSize(c *core.Pack, ability core.Ability) bool {
	return b.AbilityUses >= 0 && b.AbilityUses <= ability.Charges && len(b.Hand) <= c.Rules.MaxHand && len(b.Pool) <= c.Rules.MaxDice && b.Turn >= 1 && min(b.Block, b.Lasting) >= 0 && len(b.Foes) > 0 && len(b.Foes) <= core.MaxFoes
}

func (b *Battle) validFoe(c *core.Pack, e Foe) bool {
	def := c.Enemies[e.Key]
	if e.Due < 1 || e.Late != 0 || e.Told != nil || e.Move < 0 || e.Move >= len(def.Moves) || e.HP < 0 || e.HP > def.HP {
		return false
	}
	if min(e.Block, e.Lasting) < 0 || !validAuras(c, e.Auras) {
		return false
	}
	if _, ok := c.Moves[e.Opening]; e.Opening != "" && !ok {
		return false
	}
	return e.Guard.Target == 0 || b.Health(e.Guard.Target) > 0
}

func validAuras(c *core.Pack, list []Aura) bool {
	return !slices.ContainsFunc(list, func(a Aura) bool { return !a.valid(c) })
}

func (a Aura) valid(c *core.Pack) bool {
	def, ok := c.Auras[a.Key]
	if !ok || a.Stacks < 1 || a.Stacks > def.Limit() {
		return false
	}
	return a.Turns > 0 || a.Turns == 0 && def.Turns == 0
}

// A charge keeps the physical payment after the die leaves the tray. Check
// spent faces before a view or a later payment can index them.
func (b *Battle) validateDice(p *core.Pack) error {
	for _, d := range b.Pool {
		if _, ok := p.Dice[d.Key]; !ok {
			return errors.New("missing die")
		}
	}
	if b.Ended || len(b.Waiting) > 0 || !b.validLoans() {
		return errors.New("invalid extra die")
	}
	if !b.validResults(p, b.Rolled) {
		return errors.New("invalid die result")
	}
	return b.validateCharges(p)
}

func (b *Battle) validLoans() bool {
	for id, turns := range b.Lent {
		if turns < 1 || !slices.ContainsFunc(b.Pool, func(d copyID) bool { return d.ID == id }) {
			return false
		}
	}
	return true
}

// A die can leave while a card still holds its result.
func (b *Battle) validateCharges(p *core.Pack) error {
	for _, paid := range b.Charges {
		if len(paid) == 0 || !validFaces(p, paid) {
			return errors.New("invalid stored payment")
		}
	}
	return nil
}

func (b *Battle) validResults(p *core.Pack, rolls []Result) bool {
	return validFaces(p, rolls) && !slices.ContainsFunc(rolls, func(r Result) bool { return !slices.Contains(b.Pool, r.Die) })
}

func validFaces(p *core.Pack, rolls []Result) bool {
	for _, r := range rolls {
		if r.Face < 1 || r.Face > len(p.Dice[r.Die.Key].Faces) {
			return false
		}
		if _, ok := p.Marks[r.Enchantment]; r.Enchantment != "" && !ok {
			return false
		}
	}
	return true
}

// Played finds a card that has been played, even one that's gone.
func (b *Battle) Played(id ID) (copyID, bool) {
	for _, x := range slices.Concat(b.Discard, b.Gone) {
		if x.ID == id {
			return x, true
		}
	}
	return copyID{}, false
}

func (b *Battle) checkOffers(c *core.Pack) error {
	pick := b.Pending
	if pick == nil || len(pick.Cards) != c.Rules.Reveal {
		return errors.New("missing offers")
	}
	if _, ok := b.Played(pick.Source); !ok {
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
