// Package engine advances one decision at a time. It has no dependency on
// the window, a clock or a save directory. Only a Run owns live state.
package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	"knifedrop/engine/internal/core"
)

// Content is an immutable edition of Core. Changing the files affects the next
// load, never the interpretation of a command already in flight.
type Content struct{ p *core.Pack }

func Load(dir fs.FS) (*Content, error) {
	p, err := core.Load(dir)
	if err != nil {
		return nil, err
	}
	return &Content{p}, nil
}

type Start struct {
	Seed           uint64
	Class, Chapter string
}

type ID int
type Decision string

const (
	Table   Decision = "table"
	Fight   Decision = "fight"
	Reward  Decision = "reward"
	Camp    Decision = "camp"
	Pick    Decision = "pick"
	Victory Decision = "victory"
	Defeat  Decision = "defeat"
)

// Command is also the recording format. Source names the copy, not a slot or
// a definition. A roll is a distinct payment even when the same die rolls twice.
type Command struct {
	Redraw               [5]ID
	Number               int
	Action               string
	Source, Roll, Target ID
	Branch               int
}

type Run struct {
	content *Content
	start   Start
	live    state
	history []Command
}

// Finished distinguishes summary checkpoints from resumable runs.
func (r *Run) Finished() bool { return r.live.Decision == Defeat || r.live.Decision == Victory }

type state struct {
	LastEnemy                    string
	Number                       int
	Decision                     Decision
	Next                         ID
	Layout, Draws, Rolls, Offers stream
	Hero                         hero
	Board                        board
	Combat                       *battle
	Wins                         int
}

type copyID struct {
	ID  ID
	Key string
}

type hero struct {
	Branches         map[ID]int // the single upgrade record for each permanent card
	HP               int
	Deck, Dice, Gear []copyID
	Upgrades         int
}

// clone isolates speculative writes, including the backing arrays of every
// nested slice. Immutable definitions live in Content and need no copying.
func (s state) clone() state {
	s.Hero.Branches = maps.Clone(s.Hero.Branches)
	s.Hero.Deck = slices.Clone(s.Hero.Deck)
	s.Hero.Dice = slices.Clone(s.Hero.Dice)
	s.Hero.Gear = slices.Clone(s.Hero.Gear)
	for i, pile := range s.Board.Stacks {
		s.Board.Stacks[i] = slices.Clone(pile)
	}
	if s.Combat != nil {
		s.Combat = s.Combat.clone()
	}
	return s
}

// References in the hand and draw piles stay valid through an upgrade.
func (h hero) card(x copyID, p *core.Pack) core.Card {
	return p.Cards[x.Key].With(h.Branches[x.ID])
}

func (s *state) copy(key string) copyID {
	s.Next++
	return copyID{ID: s.Next, Key: key}
}

// First returns a reproducible default for the single-class sample.
func (c *Content) First(seed uint64) Start {
	return Start{seed, slices.Sorted(maps.Keys(c.p.Classes))[0], slices.Sorted(maps.Keys(c.p.Chapters))[0]}
}

// Portrait uses the same authored class the title will start.
func (c *Content) Portrait(start Start) string { return c.p.Classes[start.Class].Art }

// New creates all physical copies before the first deal. Separate streams keep
// a change in the number of candidate deals from altering a combat roll.
func (c *Content) New(start Start) (*Run, error) {
	class, ok := c.p.Classes[start.Class]
	if !ok {
		return nil, errors.New("unknown class")
	}
	if _, ok := c.p.Chapters[start.Chapter]; !ok {
		return nil, errors.New("unknown chapter")
	}
	seed := stream(start.Seed)
	s := state{Number: 1, Decision: Table, Layout: stream(seed.next()), Draws: stream(seed.next()), Rolls: stream(seed.next()), Offers: stream(seed.next())}
	s.Hero.HP = class.Health
	s.Hero.Branches = make(map[ID]int)
	for _, id := range class.Deck {
		s.Hero.Deck = append(s.Hero.Deck, s.copy(id))
	}
	for _, id := range class.Dice {
		s.Hero.Dice = append(s.Hero.Dice, s.copy(id))
	}
	s.deal(c.p, start.Chapter)
	return &Run{content: c, start: start, live: s}, nil
}

// A transaction owns one disposable copy. Effects record already-filtered
// frames as they land, so playback never rewinds or edits the final view.
type transaction struct {
	*state
	pack    *core.Pack
	start   Start
	steps   []Step
	preview bool
	broke   bool // a hit cancelled the target's current move
}

func (r *Run) begin(preview bool) *transaction {
	copy := r.live.clone()
	return &transaction{state: &copy, pack: r.content.p, start: r.start, preview: preview}
}

var ErrInvalid = errors.New("stale or illegal command")

// Play validates against the same exact choices the client was given. A
// rejected move, including a late script failure, cannot advance live luck.
func (r *Run) Play(c Command) ([]Step, error) {
	if !slices.Contains(r.Choices(), c) {
		return nil, ErrInvalid
	}
	t := r.begin(false)
	if err := t.resolve(c); err != nil {
		return nil, err
	}
	t.Number++
	r.live = *t.state
	r.history = append(r.history, c)
	return t.steps, nil
}

func (t *transaction) resolve(c Command) error {
	if c.Action == "upgrade" {
		t.upgrade(c)
		return nil
	}
	switch t.Decision {
	case Reward:
		t.claim()
	case Camp:
		t.camp(c)
	case Fight:
		return t.fight(c)
	case Pick:
		t.keep(c.Source)
	case Table:
		t.enter(c)
	default:
		return fmt.Errorf("unsupported decision: %s", t.Decision)
	}
	return nil
}

// SplitMix64 makes each stream a plain value in the checkpoint. The algorithm
// and stream assignment are part of the recording version.
type stream uint64

func (s *stream) next() uint64 {
	*s += 0x9e3779b97f4a7c15
	x := uint64(*s)
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func (s *stream) index(n int) int { return int(s.next() % uint64(n)) }
func shuffle[T any](s *stream, all []T) {
	for i := len(all) - 1; i > 0; i-- {
		j := s.index(i + 1)
		all[i], all[j] = all[j], all[i]
	}
}
