package state

import (
	"maps"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"knifedrop/engine/internal/model"
)

type ID = model.ID
type copyID = model.Copy

// Field owns the mutable values a battle can affect. It cannot see a
// stack, a service, a chapter unlock or the run's command journal.
type Field struct {
	LastEnemy            string
	Next                 ID
	Draws, Rolls, Offers luck.Stream
	Hero                 model.Hero
	Combat               *Battle
}

func (s *Field) Copy(key string) copyID {
	s.Next++
	return copyID{ID: s.Next, Key: key}
}

// Battle is discarded as a unit on every exit. Pool holds the persistent
// dice by identity plus any temporary dice. Spending a roll affects neither.
type Battle struct {
	Charges             map[ID][]Result
	Auras               []Aura
	AbilityUses         int
	Repaying, Redrawn   bool
	Borrowed            ID
	Pending             *Pending
	Turn, Block         int
	Hand, Draw, Discard []copyID
	Pool                []copyID
	Rolled              []Result
	Foes                []Foe
}

// LoanOpen keeps the visible tray slot in step with the legal choices,
// including during playback when the input queue is suspended.
func (b *Battle) LoanOpen() bool {
	return b.Borrowed == 0 && !b.Repaying
}

// AbilityValue shares targeting between the decision list and the preview.
// Zero cannot be rolled and marks an ineligible target.
func (b *Battle) AbilityValue(r Result, p *core.Pack, ability core.Ability) int {
	if b.AbilityUses >= ability.Charges || !ability.Accepts(r.Value(p), r.Mark(p)) {
		return 0
	}
	r.Face = ability.NextFace(r.Face)
	return r.Value(p)
}

// A result points back to the rolled die. Only the face index changes
// during a flip. The printed number and mark follow from its definition.
type Result struct {
	Enchantment string
	ID          ID
	Die         copyID
	Face        int
}

func (r Result) Value(p *core.Pack) int {
	return p.Dice[r.Die.Key].Faces[r.Face-1]
}

// A roll-local enchantment covers a carving for this result only.
func (r Result) Mark(p *core.Pack) string {
	if r.Enchantment != "" {
		return r.Enchantment
	}
	d := p.Dice[r.Die.Key]
	if len(d.Carvings) > 0 && d.Carvings[r.Face-1] != "" {
		return d.Carvings[r.Face-1]
	}
	return d.Mark
}

func (b *Battle) Charged(id ID, p *core.Pack) int {
	n := 0
	for _, r := range b.Charges[id] {
		n += r.Value(p)
	}
	return n
}

type Aura struct {
	model.Copy
	Stacks, Turns int
}

// Links point to a physical foe. Reusing a vacant rank never inherits protection.
type Link struct {
	Target         ID
	Percent, Turns int
	Removable      bool
}

type Foe struct {
	Opening string
	Guard   Link
	model.Copy
	HP, Move, Due, Taken int
}

func (b Battle) Clone() *Battle {
	b.Charges = maps.Clone(b.Charges)
	for id, list := range b.Charges {
		b.Charges[id] = slices.Clone(list)
	}
	b.Auras = slices.Clone(b.Auras)
	b.Hand = slices.Clone(b.Hand)
	b.Draw = slices.Clone(b.Draw)
	b.Discard = slices.Clone(b.Discard)
	b.Pool = slices.Clone(b.Pool)
	b.Rolled = slices.Clone(b.Rolled)
	b.Foes = slices.Clone(b.Foes)
	if b.Pending != nil {
		p := *b.Pending
		p.Cards = slices.Clone(p.Cards)
		b.Pending = &p
	}
	return &b
}

// Pending is the continuation for a keep-one effect. The remaining grant
// is data. The interpreter that authored the card can already be gone.
type Pending struct {
	Source ID
	Cards  []copyID
	Block  int
}

func (e Foe) Plan(p *core.Pack) core.Move {
	if e.Opening != "" {
		return p.Moves[e.Opening]
	}
	return p.Moves[p.Enemies[e.Key].Moves[e.Move]]
}
func (e *Foe) Advance(p *core.Pack) {
	if e.Opening != "" {
		e.Opening = ""
	} else {
		e.Move = (e.Move + 1) % len(p.Enemies[e.Key].Moves)
	}
	e.Due = e.Plan(p).Turns
	e.Taken = 0
}

func (b *Battle) Health(id ID) int {
	if b == nil {
		return 0
	}
	for _, e := range b.Foes {
		if e.ID == id {
			return e.HP
		}
	}
	return 0
}
