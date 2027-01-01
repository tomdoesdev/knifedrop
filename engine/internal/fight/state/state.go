package state

import (
	"cmp"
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
	Tallies             map[ID][]Tally // by what has the effects, whatever that is
	Auras               []Aura
	AbilityUses         int
	Redrawn             bool
	Borrowed, Resting   ID // the die that you rolled again, and the one that sits out for it
	Pending             *Pending
	Turn, Block         int
	Lasting             int // block that stays until damage uses it up
	Hand, Draw, Discard []copyID
	Gone                []copyID // played, and not coming back in this fight
	Pool                []copyID
	Lent                map[ID]int // turns left for dice that leave before the end
	Waiting             []ID       // dice that joined since you ended your turn
	Ended               bool       // you ended your turn, and the next one hasn’t begun
	Rolled              []Result
	Foes                []Foe
}

// LoanOpen keeps the visible tray slot in step with the legal choices,
// including during playback when the input queue is suspended.
func (b *Battle) LoanOpen() bool {
	return b.Borrowed == 0 && b.Resting == 0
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

// Lend adds a die to the fight, for a number of turns if it has one.
func (b *Battle) Lend(d copyID, turns int) {
	b.Pool = append(b.Pool, d)
	if b.Ended {
		b.Waiting = append(b.Waiting, d.ID)
	}
	if turns == 0 {
		return
	}
	if b.Lent == nil {
		b.Lent = map[ID]int{}
	}
	b.Lent[d.ID] = turns
}

// Expire ends the turn for dice on loan, and takes back those with none left.
func (b *Battle) Expire() {
	b.Ended = true
	for id, turns := range b.Lent {
		b.Lent[id] = turns - 1
		if turns > 1 {
			continue
		}
		delete(b.Lent, id)
		b.Pool = slices.DeleteFunc(b.Pool, func(d copyID) bool { return d.ID == id })
	}
}

// Spent says if you've used every result of this die. One that sits out, or
// hasn't been rolled yet, never had any.
func (b *Battle) Spent(d copyID) bool {
	if d.ID == b.Resting || slices.Contains(b.Waiting, d.ID) {
		return false
	}
	return !slices.ContainsFunc(b.Rolled, func(r Result) bool { return r.Die == d })
}

// Next is how many dice you'll roll at the start of your next turn.
func (b *Battle) Next() int {
	n := len(b.Pool)
	if b.Borrowed != 0 {
		n--
	}
	for _, turns := range b.Lent {
		if turns == 1 && !b.Ended {
			n--
		}
	}
	return n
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

// An aura counts down at the start of your turn if it's From you, and after
// the enemies act if it isn't. Fresh is one given since that last happened,
// which skips the first time.
type Aura struct {
	model.Copy
	Stacks, Turns int // no turns means no limit
	From          ID
	Fresh         bool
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
	HP, Move, Taken int
	Due             int // turns until its move lands, and 0 while it does
	Late            int // turns that answers to this move add to the next
	Block, Lasting  int
	Auras           []Aura
	Told            []int // the size of each hit that you were told about, until the move is over
}

func (b Battle) Clone() *Battle {
	b.Charges = cloneLists(b.Charges)
	b.Auras = slices.Clone(b.Auras)
	b.Tallies = cloneLists(b.Tallies)
	b.Hand = slices.Clone(b.Hand)
	b.Draw = slices.Clone(b.Draw)
	b.Discard = slices.Clone(b.Discard)
	b.Gone = slices.Clone(b.Gone)
	b.Lent = maps.Clone(b.Lent)
	b.Pool = slices.Clone(b.Pool)
	b.Waiting = slices.Clone(b.Waiting)
	b.Rolled = slices.Clone(b.Rolled)
	b.Foes = slices.Clone(b.Foes)
	for i := range b.Foes {
		b.Foes[i].Auras = slices.Clone(b.Foes[i].Auras)
		b.Foes[i].Told = slices.Clone(b.Foes[i].Told)
	}
	if b.Pending != nil {
		p := *b.Pending
		p.Cards = slices.Clone(p.Cards)
		b.Pending = &p
	}
	return &b
}

// New is an aura that nobody has yet.
func New(def core.Aura, stacks, turns int, from ID) Aura {
	return Aura{Stacks: def.Fit(stacks), Turns: turns, From: from}
}

func cloneLists[T any](all map[ID][]T) map[ID][]T {
	all = maps.Clone(all)
	for id, list := range all {
		all[id] = slices.Clone(list)
	}
	return all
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

// Moving is the key of the move in Plan.
func (e Foe) Moving(p *core.Pack) string {
	return cmp.Or(e.Opening, p.Enemies[e.Key].Moves[e.Move])
}

// Broken says that the damage so far is enough to stop the move.
func (e Foe) Broken(p *core.Pack) bool {
	n := e.Plan(p).Threshold
	return n > 0 && e.Taken >= n
}

// Landing says that the enemy is in the middle of its move. That one can't be
// stopped any more, and an answer to it can't stop the move after it.
func (e Foe) Landing() bool { return e.Due == 0 }

// Ahead is the move that getting in the way would be about.
func (e Foe) Ahead(p *core.Pack) core.Move {
	if e.Landing() {
		e.Advance(p)
	}
	return e.Plan(p)
}

func (e *Foe) Advance(p *core.Pack) {
	if e.Opening != "" {
		e.Opening = ""
	} else {
		e.Move = (e.Move + 1) % len(p.Enemies[e.Key].Moves)
	}
	e.Due = e.Plan(p).Turns + e.Late
	e.Taken, e.Late, e.Told = 0, 0, nil
}

func (b *Battle) Health(id ID) int {
	if e := b.Foe(id); e != nil {
		return e.HP
	}
	return 0
}

// Foe finds an enemy by identity. Keep the ID while effects run, because a
// summon can move the whole line or put someone else in the same place.
func (b *Battle) Foe(id ID) *Foe {
	if b == nil {
		return nil
	}
	for i := range b.Foes {
		if b.Foes[i].ID == id {
			return &b.Foes[i]
		}
	}
	return nil
}

// Absorb spends ordinary block first, because the other kind stays. It gives
// what each one stopped.
func Absorb(damage int, block, lasting *int) (byBlock, byLasting int) {
	byBlock = min(damage, *block)
	byLasting = min(damage-byBlock, *lasting)
	*block -= byBlock
	*lasting -= byLasting
	return byBlock, byLasting
}
