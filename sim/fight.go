// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// The exact rules are in docs/combat-prototype.md.
package sim

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	handSize = 5
	minDraw  = 2 // however many Fumbles you're holding
)

type Outcome string

const (
	Ongoing Outcome = "ongoing"
	Won     Outcome = "won"
	Lost    Outcome = "lost"
)

// Fight is the whole state of one fight. The piles hold card IDs, so
// everything except the random source is plain data.
type Fight struct {
	Round     int
	Health    int
	MaxHealth int
	Block     int
	Enemies   []Enemy // only the living ones, in the order they act
	Outcome   Outcome

	Hand      []CardID
	Draw      []CardID // the top is the end of the slice
	Discard   []CardID
	Graveyard []CardID

	rng    *rand.Rand
	events []Event // what the current command has done so far
}

type CommandKind int

const (
	PlayCard CommandKind = iota
	EndTurn
)

type Command struct {
	Kind   CommandKind
	Index  int    // which card in your hand
	Target Square // where it's aimed, if the card needs a target
}

var (
	ErrFightOver  = errors.New("the fight is over")
	ErrNoCard     = errors.New("there's no card there")
	ErrUnplayable = errors.New("that card can't be played")
	ErrNoTarget   = errors.New("there's no enemy there")
)

// NewFight shuffles the deck and starts your first turn. The same seed, setup,
// and commands always give the same fight.
func NewFight(seed uint64, deck []CardID, health, maxHealth int, enemies []Enemy) (*Fight, []Event) {
	f := &Fight{
		Health:    health,
		MaxHealth: maxHealth,
		Draw:      slices.Clone(deck),
		Enemies:   slices.Clone(enemies),
		Outcome:   Ongoing,
		rng:       rand.New(rand.NewPCG(seed, 0)),
	}
	f.shuffle(f.Draw)
	for i := range f.Enemies {
		f.Enemies[i].step = f.rng.IntN(len(f.Enemies[i].kind().plan))
	}
	f.startTurn()
	return f, f.takeEvents()
}

// Apply checks the command, changes the fight, and reports what happened.
// If the command isn't allowed, it returns an error and changes nothing.
func (f *Fight) Apply(c Command) ([]Event, error) {
	if err := f.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case PlayCard:
		f.play(c)
	case EndTurn:
		f.endTurn()
	}
	return f.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (f *Fight) Check(c Command) error {
	if f.Outcome != Ongoing {
		return ErrFightOver
	}
	switch c.Kind {
	case PlayCard:
		return f.canPlay(c)
	case EndTurn:
		return nil
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) canPlay(c Command) error {
	if c.Index < 0 || c.Index >= len(f.Hand) {
		return ErrNoCard
	}
	card := f.Hand[c.Index].Card()
	if card.Play == nil {
		return ErrUnplayable
	}
	if card.Targeted && f.enemyAt(c.Target) < 0 {
		return ErrNoTarget
	}
	return nil
}

func (f *Fight) play(c Command) {
	id := f.Hand[c.Index]
	f.Hand = slices.Delete(f.Hand, c.Index, c.Index+1)
	f.emit(Event{Kind: CardPlayed, Name: id.Card().Name})
	id.Card().Play(f, c.Target)
	// Discarded last, so a card that draws can't shuffle itself back in.
	f.Discard = append(f.Discard, id)
	if len(f.Enemies) == 0 {
		f.finish(Won)
	}
}

func (f *Fight) startTurn() {
	f.Round++
	f.Block = 0
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	fumbles := 0
	for _, id := range f.Hand {
		if id == Fumble {
			fumbles++
		}
	}
	f.draw(max(minDraw, handSize-fumbles))
}

func (f *Fight) endTurn() {
	var kept []CardID
	for _, id := range f.Hand {
		if id == Fumble {
			kept = append(kept, id)
		} else {
			f.Discard = append(f.Discard, id)
		}
	}
	f.Hand = kept

	for i := range f.Enemies {
		f.enemyActs(&f.Enemies[i])
		if f.Health <= 0 {
			f.finish(Lost)
			return
		}
	}
	f.startTurn()
}

func (f *Fight) enemyActs(e *Enemy) {
	move := e.Next()
	hurt := f.hurtPlayer(e.Name(), move.Damage)
	if move.Daze && hurt > 0 {
		f.Discard = append(f.Discard, Daze)
		f.emit(Event{Kind: CardAdded, Name: Daze.Card().Name})
	}
	e.step = (e.step + 1) % len(e.kind().plan)
}

func (f *Fight) finish(o Outcome) {
	f.Outcome = o
	f.emit(Event{Kind: FightEnded})
}

// The helpers below are the only way cards change the fight.
// They'll become the list of actions Lua cards can use.

func (f *Fight) gainBlock(n int) {
	f.Block += n
	f.emit(Event{Kind: BlockGained, Amount: n})
}

func (f *Fight) damage(target Square, n int) {
	i := f.enemyAt(target)
	if i < 0 {
		return // it died earlier in the same card
	}
	e := &f.Enemies[i]
	e.Health -= n
	f.emit(Event{Kind: EnemyHurt, Name: e.Name(), Target: target, Amount: n})
	if e.Health <= 0 {
		f.emit(Event{Kind: EnemyDied, Name: e.Name(), Target: target})
		f.Enemies = slices.Delete(f.Enemies, i, i+1)
	}
}

func (f *Fight) damageRow(row, n int) {
	var hit []Square // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		if e.At.Row == row {
			hit = append(hit, e.At)
		}
	}
	for _, at := range hit {
		f.damage(at, n)
	}
}

func (f *Fight) draw(n int) {
	for range n {
		if len(f.Draw) == 0 {
			if len(f.Discard) == 0 {
				return
			}
			f.Draw, f.Discard = f.Discard, nil
			f.shuffle(f.Draw)
			f.emit(Event{Kind: Reshuffled})
		}
		top := len(f.Draw) - 1
		f.Hand = append(f.Hand, f.Draw[top])
		f.Draw = f.Draw[:top]
	}
}

// hurtPlayer takes block off first, and returns how much got through.
func (f *Fight) hurtPlayer(by string, n int) int {
	blocked := min(f.Block, n)
	f.Block -= blocked
	f.Health -= n - blocked
	f.emit(Event{Kind: PlayerAttacked, Name: by, Amount: n - blocked, Blocked: blocked})
	return n - blocked
}

func (f *Fight) enemyAt(s Square) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.At == s })
}

// shuffle sorts first, so the result depends on which cards are in the pile and
// not their order. Otherwise, playing one Slash instead of an identical one
// would change what you draw later.
func (f *Fight) shuffle(pile []CardID) {
	slices.Sort(pile)
	f.rng.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
}
