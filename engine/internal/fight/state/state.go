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
type die = model.Die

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

// Die makes a new die, with what its kind starts with.
func (s *Field) Die(p *core.Pack, key string) model.Die {
	kind := p.Dice[key]
	d := die{Copy: s.Copy(key), Binding: kind.Binding}
	copy(d.Marks[:], kind.Marks)
	copy(d.Enchants[:], kind.Enchants)
	for i, mark := range d.Marks {
		d.Marks[i] = cmp.Or(mark, kind.Mark)
	}
	return d
}

// Battle is discarded as a unit on every exit. Pool holds the persistent
// dice by identity plus any temporary dice. Spending a roll affects neither.
type Battle struct {
	Charges             map[ID][]Result
	Tallies             []Tally
	Auras               []Aura
	AbilityUses         int
	Redrawn             bool
	Borrowed, Resting   ID // the die that you rolled again, and the one that sits out for it
	Pending             *Pending
	Turn, Block         int
	Lasting             int // block that stays until damage uses it up
	Hand, Draw, Discard []copyID
	Gone                []copyID // played, and not coming back in this fight
	Pool                []die
	Lent                map[ID]int // turns left for dice that leave before the end
	Waiting             []ID       // dice that joined since you ended your turn
	Ended               bool       // you ended your turn, and the next one hasn’t begun
	Rolled              []Result
	Foes                []Foe
}

// Loanable is which of your own dice you can borrow. That's none of them until
// you've paid back the last loan, and never one that you're holding.
func (b *Battle) Loanable(yours []die) []die {
	if b.Borrowed != 0 || b.Resting != 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(yours), b.Holding)
}

// AbilityValue shares targeting between the decision list and the preview.
// Zero cannot be rolled and marks an ineligible target.
func (b *Battle) AbilityValue(r Result, p *core.Pack, ability core.Ability) int {
	if b.AbilityUses >= ability.Charges || !ability.Accepts(r.Value(p), r.Mark()) {
		return 0
	}
	return r.Turned(ability).Value(p)
}

// Lend adds a die to the fight, for a number of turns if it has one.
func (b *Battle) Lend(d die, turns int) {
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
		b.Pool = slices.DeleteFunc(b.Pool, func(d die) bool { return d.ID == id })
	}
}

// Spent says if you've used every result of this die. One that sits out, or
// hasn't been rolled yet, never had any.
func (b *Battle) Spent(d die) bool {
	if d.ID == b.Resting || slices.Contains(b.Waiting, d.ID) {
		return false
	}
	return !slices.ContainsFunc(b.Rolled, func(r Result) bool { return r.Die == d })
}

// Returning is the dice that you'll have at the start of your next turn. That
// leaves out one that you borrowed, and any on loan that leave before then.
func (b *Battle) Returning() []die {
	return slices.DeleteFunc(slices.Clone(b.Pool), func(d die) bool {
		return d.ID == b.Borrowed || b.Lent[d.ID] == 1 && !b.Ended
	})
}

// Rolling is the ones of those that you'll roll, because you aren't holding
// them.
func (b *Battle) Rolling() []die { return slices.DeleteFunc(b.Returning(), b.Holding) }

// Holding says if you're keeping this die for your next turn.
func (b *Battle) Holding(d die) bool {
	return slices.ContainsFunc(b.Rolled, func(r Result) bool { return r.Held && r.Die == d })
}

// Holdable says if you could keep this roll for your next turn. The face that's
// up has to allow it, and the die has to come back at all.
func (b *Battle) Holdable(r Result, p *core.Pack) bool {
	return p.Enchants[r.Enchant()].Holds && slices.Contains(b.Returning(), r.Die)
}

// A result points back to the rolled die. Only the face index changes
// during a flip. The number, the mark and the enchant follow
// from the face. What it gained while you held it goes wherever the result does.
type Result struct {
	Cover  string // a mark from a card, which hides the one on the face
	ID     ID
	Die    die
	Face   int
	Held   bool // you're keeping it for your next turn
	Growth int  // on top of the number on its face
}

// Turned is the same roll after the class ability turns the die over. Holding
// it and what that gave were about the other face.
func (r Result) Turned(ability core.Ability) Result {
	r.Face, r.Held, r.Growth = ability.NextFace(r.Face), false, 0
	return r
}

func (r Result) Value(p *core.Pack) int {
	return p.Dice[r.Die.Key].Faces[r.Face-1] + r.Growth
}

func (r Result) Mark() string    { return cmp.Or(r.Cover, r.Die.Marks[r.Face-1]) }
func (r Result) Enchant() string { return r.Die.Enchants[r.Face-1] }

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
	Opening string // a first move from threat, which comes before its own
	Guard   Link
	model.Copy
	HP, Taken      int
	Plan, Move     int  // which plan it follows, or 0 for its usual moves, and how far along
	Stays          int  // the last plan it was in that stays, so it never goes back past that
	Undecided      bool // its last move is over, and it hasn't chosen another yet
	Due            int  // turns until its move lands, and 0 while it does
	Late           int  // turns that delays add to its next move
	Setback        int  // turns that it loses because its last move was stopped
	Block, Lasting int
	Auras          []Aura
	Told           *Warning // what you ended the turn with, until the move is over
}

// A Warning is what players know about a move before it lands.
type Warning struct {
	Hits    []int // the size of each, before block
	Stopped bool  // it's due, but something gets in its way first
}

func (b Battle) Clone() *Battle {
	b.Charges = maps.Clone(b.Charges)
	for id, paid := range b.Charges {
		b.Charges[id] = slices.Clone(paid)
	}
	b.Auras = slices.Clone(b.Auras)
	b.Tallies = slices.Clone(b.Tallies)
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
		if told := b.Foes[i].Told; told != nil {
			b.Foes[i].Told = &Warning{slices.Clone(told.Hits), told.Stopped}
		}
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

// Pending is the continuation for a keep-one effect. The remaining grant
// is data. The interpreter that authored the card can already be gone.
type Pending struct {
	Source ID
	Cards  []copyID
	Block  int
}

// Intent is the move that an enemy prepares, or the one that it's in the middle
// of. It's empty while the enemy is undecided.
func (e Foe) Intent(p *core.Pack) core.Move { return p.Moves[e.Moving(p)] }

// Moving is the key of that move.
func (e Foe) Moving(p *core.Pack) string {
	if e.Undecided {
		return ""
	}
	return cmp.Or(e.Opening, e.Moves(p)[e.Move])
}

// Moves are the ones that it goes through now.
func (e Foe) Moves(p *core.Pack) []string {
	def := p.Enemies[e.Key]
	if e.Plan == 0 {
		return def.Moves
	}
	return def.Plans[e.Plan-1].Moves
}

// Broken says that the damage so far is enough to stop the move.
func (e Foe) Broken(p *core.Pack) bool {
	n := e.Intent(p).Threshold
	return n > 0 && e.Taken >= n
}

// Preparing says that the enemy has a move coming, which something can still
// stop. Once the move has begun, nothing can, and an answer to it can't stop
// the move after it.
func (e Foe) Preparing() bool { return e.Due > 0 }

// Landing says that the enemy is in the middle of its move.
func (e Foe) Landing() bool { return e.Due == 0 && !e.Undecided }

// Finish puts a move behind it, whether or not it landed. The enemy has nothing
// to prepare until it chooses again.
func (e *Foe) Finish() {
	if e.Opening != "" {
		e.Opening = ""
	} else {
		e.Move++
	}
	e.Undecided, e.Due, e.Taken, e.Told = true, 0, 0, nil
}

// Rank counts places from the front. A dead enemy still has one, and nobody has
// rank 0.
func (b *Battle) Rank(id ID) int {
	return slices.IndexFunc(b.Foes, func(e Foe) bool { return e.ID == id }) + 1
}

// Stands says if a living enemy is at a rank.
func (b *Battle) Stands(rank int) bool {
	return rank >= 1 && rank <= len(b.Foes) && b.Foes[rank-1].HP > 0
}

func (b *Battle) Health(id ID) int {
	if e := b.Foe(id); e != nil {
		return e.HP
	}
	return 0
}

// Foe finds an enemy by identity. Keep the ID while effects run, because a push
// or a summon can put someone else in the same place.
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
