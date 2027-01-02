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
			return errors.New("invalid enemy")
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
	if e.HP < 0 || e.HP > c.Enemies[e.Key].HP || min(e.Block, e.Lasting) < 0 || !validAuras(c, e.Auras) {
		return false
	}
	return e.validMove(c) && (e.Guard.Target == 0 || b.Health(e.Guard.Target) > 0)
}

// Between your decisions, every enemy has chosen a move that's still to come.
func (e Foe) validMove(c *core.Pack) bool {
	if e.Undecided || e.Due < 1 || e.Late+e.Setback != 0 || e.Told != nil {
		return false
	}
	if _, ok := c.Moves[e.Opening]; e.Opening != "" && !ok {
		return false
	}
	return e.Stays >= 0 && e.Plan >= e.Stays && e.Plan <= len(c.Enemies[e.Key].Plans) && e.Move >= 0 && e.Move < len(e.Moves(c))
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
	if slices.ContainsFunc(b.Pool, func(d die) bool { return !d.Known(p) }) {
		return errors.New("missing die")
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
		if turns < 1 || !slices.ContainsFunc(b.Pool, func(d die) bool { return d.ID == id }) {
			return false
		}
	}
	return true
}

// A die can leave while a card still holds its result.
func (b *Battle) validateCharges(p *core.Pack) error {
	held := func(r Result) bool { return r.Held }
	for _, paid := range b.Charges {
		if len(paid) == 0 || !validFaces(p, paid) || slices.ContainsFunc(paid, held) {
			return errors.New("invalid stored payment")
		}
	}
	return nil
}

func (b *Battle) validResults(p *core.Pack, rolls []Result) bool {
	return validFaces(p, rolls) && !slices.ContainsFunc(rolls, func(r Result) bool {
		return !slices.Contains(b.Pool, r.Die) || r.Held && !b.validHold(r, p)
	})
}

// Only a loan rolls a die twice, and you can't hold that one.
func (b *Battle) validHold(r Result, p *core.Pack) bool {
	again := slices.ContainsFunc(b.Rolled, func(x Result) bool { return x.Die == r.Die && x.ID != r.ID })
	return b.Holdable(r, p) && !again
}

func validFaces(p *core.Pack, rolls []Result) bool {
	return !slices.ContainsFunc(rolls, func(r Result) bool { return !r.valid(p) })
}

func (r Result) valid(p *core.Pack) bool {
	if !r.Die.Known(p) || r.Face < 1 || r.Face > core.Faces {
		return false
	}
	if _, ok := p.Marks[r.Cover]; r.Cover != "" && !ok {
		return false
	}
	return r.Growth == 0 || r.Growth > 0 && r.Value(p) <= core.Highest && p.Enchants[r.Enchant()].Holds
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
