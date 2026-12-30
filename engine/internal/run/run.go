// Package run coordinates the table, fights, private history and numbered decisions.
package run

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/dungeon"
	"knifedrop/engine/internal/fight"
	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/luck"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

type Start = model.Start
type ID = model.ID
type Decision = model.Decision
type Command = model.Command

const (
	Visit   = model.Visit
	Table   = model.Table
	Fight   = model.Fight
	Reward  = model.Reward
	Camp    = model.Camp
	Pick    = model.Pick
	Victory = model.Victory
	Defeat  = model.Defeat
)

type copyID = model.Copy
type Item = player.Item
type View = player.View
type Room = player.Room
type Combat = player.Combat
type Condition = player.Condition
type Card = player.Card
type Enemy = player.Enemy
type Roll = player.Roll
type Event = player.Event
type Step = player.Step
type Forecast = player.Forecast
type board = dungeon.Board
type battle = combat.Battle
type hero = model.Hero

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

type Run struct {
	content *Content
	start   Start
	live    state
	history []Command
	last    []fact // only the most recent decision, never sent to the client
}

// Finished distinguishes summary checkpoints from resumable runs.
func (r *Run) Finished() bool { return r.live.Decision == Defeat || r.live.Decision == Victory }

type state struct {
	combat.Field
	Number   int
	Decision Decision
	Layout   luck.Stream
	Board    dungeon.Board
	Wins     int
}

// Phase transitions replace the table only. Issuing IDs through the run
// keeps room and combat copies unique across the entire chapter.
func (s *state) deal(p *core.Pack, chapter string, trace *luck.Tape) error {
	b, err := dungeon.Deal(p, chapter, s.Board.Phase, s.Board.Threat, luck.Source{Stream: &s.Layout, Purpose: "deal", Tape: trace}, s.Copy)
	if err != nil {
		return fmt.Errorf("%s phase %d: %w", chapter, s.Board.Phase+1, err)
	}
	s.Board = b
	return nil
}

// Copy every mutable collection before trying a command or a forecast.
func (s state) clone() state {
	s.Board.Exposed = maps.Clone(s.Board.Exposed)
	s.Hero.Branches = maps.Clone(s.Hero.Branches)
	s.Hero.Deck = slices.Clone(s.Hero.Deck)
	s.Hero.Dice = slices.Clone(s.Hero.Dice)
	s.Hero.Gear = slices.Clone(s.Hero.Gear)
	for i, pile := range s.Board.Stacks {
		s.Board.Stacks[i] = slices.Clone(pile)
	}
	if s.Combat != nil {
		s.Combat = s.Combat.Clone()
	}
	return s
}

// First is the initial unlocked chapter. References determine the root,
// so adding a chapter whose key sorts earlier cannot silently unlock it.
func (c *Content) First(seed uint64) Start {
	roots := maps.Clone(c.p.Chapters)
	for _, ch := range c.p.Chapters {
		delete(roots, ch.Next)
	}
	return Start{Seed: seed, Class: slices.Sorted(maps.Keys(c.p.Classes))[0], Chapter: slices.Sorted(maps.Keys(roots))[0]}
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
	seed := luck.Stream(start.Seed)
	s := state{Number: 1, Decision: Table, Layout: luck.Stream(seed.Next()), Field: combat.Field{Draws: luck.Stream(seed.Next()), Rolls: luck.Stream(seed.Next()), Offers: luck.Stream(seed.Next())}}
	s.Hero.HP, s.Hero.MaxHP = class.Health, class.Health
	s.Hero.Branches = make(map[ID]int)
	for _, id := range class.Deck {
		s.Hero.Deck = append(s.Hero.Deck, s.Copy(id))
	}
	for _, id := range class.Dice {
		s.Hero.Dice = append(s.Hero.Dice, s.Copy(id))
	}
	if err := s.deal(c.p, start.Chapter, nil); err != nil {
		return nil, err
	}
	return &Run{content: c, start: start, live: s}, nil
}

// A transaction owns one disposable copy. Effects record already-filtered
// frames as they land, so playback never rewinds or edits the final view.
type transaction struct {
	*state
	accepted     state
	command      Command
	facts        []fact
	random       luck.Tape
	pack         *core.Pack
	start        Start
	steps        []Step
	preview      bool
	fighterState *fight.Resolver // lazily bound to this copy
}

func (r *Run) begin(preview bool) *transaction {
	draft := r.live.clone()
	t := &transaction{state: &draft, pack: r.content.p, start: r.start, preview: preview}
	if !preview {
		t.accepted = r.live
		return t
	}
	// Only combat decisions can be previewed. Remove private inputs at the
	// boundary, even from helpers that never ask to reveal a draw.
	t.start.Seed = 0
	t.Layout, t.Draws, t.Rolls, t.Offers = 0, 0, 0, 0
	for i, pile := range t.Board.Stacks {
		if len(pile) > 0 {
			t.Board.Stacks[i] = slices.Clip(pile[:1])
		}
	}
	if t.Combat != nil {
		t.Combat.Draw = nil
	}
	return t
}

var ErrInvalid = errors.New("stale or illegal command")

// Play validates against the same exact choices the client was given. A
// rejected move, including a late script failure, cannot advance live luck.
func (r *Run) Play(c Command) ([]Step, error) {
	return r.PlayRecorded(c, nil)
}

// PlayRecorded validates and prepares an entire decision off to the side.
// The recorder can refuse publication without exposing cues or advancing
// live luck. A client with no durable progress (a trial) can omit it.
func (r *Run) PlayRecorded(c Command, record func([]byte) error) ([]Step, error) {
	if !slices.Contains(r.Choices(), c) {
		return nil, ErrInvalid
	}
	t := r.begin(false)
	t.command = c
	if err := t.resolve(c); err != nil {
		return nil, err
	}
	if err := t.seal(); err != nil {
		return nil, err
	}
	if err := r.stage(t, record); err != nil {
		return nil, err
	}
	r.live, r.last = t.accepted, t.facts
	r.history = append(r.history, c)
	return t.steps, nil
}

func (r *Run) stage(t *transaction, record func([]byte) error) error {
	if record == nil {
		return nil
	}
	next := *r
	next.live = t.accepted
	next.history = append(slices.Clone(r.history), t.command)
	data, err := next.Save()
	if err != nil {
		return err
	}
	return record(data)
}

func (t *transaction) resolve(c Command) error {
	if c.Action == "upgrade" {
		t.upgrade(c)
		return nil
	}
	switch t.Decision {
	case Reward:
		t.claim()
	case Visit:
		t.service(c)
	case Camp:
		t.camp(c)
	case Fight:
		return t.fighter().Play(c)
	case Pick:
		t.fighter().Keep(c.Source)
	case Table:
		return t.enter(c)
	default:
		return fmt.Errorf("unsupported decision: %s", t.Decision)
	}
	return nil
}

// Hidden work runs only while committing. Public consequences on either
// side of a draw still use the same rules for forecasts and real decisions.
func (t *transaction) disclose(work func()) {
	if !t.preview {
		work()
	}
}

// A fight gets no handle on the board. Its only exits return control to the run.
func (t *transaction) fighter() *fight.Resolver {
	if t.fighterState == nil {
		t.fighterState = &fight.Resolver{Field: &t.Field, Pack: t.pack, Class: t.start.Class, Disclose: t.disclose, Emit: t.emit, Private: t.private, Random: &t.random, Finish: t.finish, Wait: t.wait}
	}
	return t.fighterState
}
func (t *transaction) wait(picking bool) {
	t.Decision = Fight
	if picking {
		t.Decision = Pick
	}
}
func (t *transaction) finish(won bool) {
	t.Combat = nil
	t.Decision = Defeat
	if won {
		t.Wins++
		t.Decision = Reward
		if t.pack.Rooms[t.Board.Top().Key].Kind == "boss" {
			t.Decision = Victory
		}
	}
}
