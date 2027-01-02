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
	Carve   = model.Carve
	Camp    = model.Camp
	Pick    = model.Pick
	Victory = model.Victory
	Defeat  = model.Defeat
)

type copyID = model.Copy
type die = model.Die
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
	history *history
	skipped []Skip
}

// Skip is an effect that went wrong and was left out.
type Skip = fight.Skip

// Skipped is what the last move left out, for authors. It can name something
// that players shouldn’t know about, so never show it in the game.
func (r *Run) Skipped() []Skip { return slices.Clone(r.skipped) }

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
func (s *state) deal(p *core.Pack, chapter string) error {
	b, err := dungeon.Deal(p, chapter, s.Board.Phase, s.Board.Threat, &s.Layout, s.Copy)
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
	s.Hero.Places = maps.Clone(s.Hero.Places)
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
	s.Hero.Places = make(map[ID]model.Place)
	for _, id := range class.Deck {
		s.Hero.Deck = append(s.Hero.Deck, s.Copy(id))
	}
	for _, id := range class.Dice {
		s.Hero.Dice = append(s.Hero.Dice, s.Die(c.p, id))
	}
	for _, id := range class.Gear {
		s.gain(c.p, start.Class, id)
	}
	if err := s.deal(c.p, start.Chapter); err != nil {
		return nil, err
	}
	return &Run{content: c, start: start, live: s}, nil
}

// A transaction owns one disposable copy. Effects record already-filtered
// frames as they land, so playback never rewinds or edits the final view.
type transaction struct {
	*state
	pack         *core.Pack
	start        Start
	steps        []Step
	skipped      []Skip
	preview      bool
	impact       Forecast
	ended        *battle         // the last look at a fight that a forecast finished
	fighterState *fight.Resolver // lazily bound to this copy
}

func (r *Run) begin(preview bool) *transaction {
	draft := r.live.clone()
	t := &transaction{state: &draft, pack: r.content.p, start: r.start, preview: preview}
	if !preview {
		return t
	}
	// Preview combat and visible services without private inputs. Resolving
	// an offer cannot inspect what the room would uncover.
	t.start.Seed = 0
	t.Layout, t.Draws, t.Rolls, t.Offers = 0, 0, 0, 0
	for i, pile := range t.Board.Stacks {
		if len(pile) > 0 {
			t.Board.Stacks[i] = slices.Clip(pile[:1])
		}
	}
	if t.Combat != nil {
		t.Combat.Draw = make([]copyID, len(t.Combat.Draw)) // the player knows how many, and nothing else
	}
	return t
}

var ErrInvalid = errors.New("stale or illegal command")

// A Fault is a mistake in the content that only shows during play. Its
// detail can name a hidden aura, so a client that prints the error gives
// nothing away. Unwrap it to help an author.
type Fault struct{ detail error }

func (f *Fault) Error() string {
	return "This didn’t work because of a mistake in the game. Nothing has changed."
}
func (f *Fault) Unwrap() error { return f.detail }

func fault(err error) error {
	if err == nil || errors.Is(err, ErrInvalid) {
		return err
	}
	return &Fault{err}
}

// Play validates against the same exact choices the client was given. A
// rejected move, including a late script failure, cannot advance live luck.
func (r *Run) Play(c Command) ([]Step, error) {
	return r.commit(c, nil)
}

// PlayRecorded offers all durable results together before publishing a move.
func (r *Run) PlayRecorded(c Command, record func(Snapshot) error) ([]Step, error) {
	if record == nil {
		return r.Play(c)
	}
	return r.commit(c, func(next *Run) error {
		data, err := next.snapshot()
		if err != nil {
			return err
		}
		return record(data)
	})
}

// PlayLogged offers a command and its resulting fingerprint. Logs need no
// hidden state or copy of the full command history on every line.
func (r *Run) PlayLogged(c Command, record func(Command, string) error) ([]Step, error) {
	if record == nil {
		return r.Play(c)
	}
	return r.commit(c, func(next *Run) error {
		after, err := next.Fingerprint()
		if err != nil {
			return err
		}
		return record(c, after)
	})
}

// Commit prepares the entire decision privately. Only this package sees the
// candidate run. A refusal leaves live luck, history and skipped effects intact.
func (r *Run) commit(c Command, accept func(*Run) error) ([]Step, error) {
	if !r.legal(c) {
		return nil, ErrInvalid
	}
	t := r.begin(false)
	if err := t.resolve(c); err != nil {
		return nil, fault(err)
	}
	t.Number++
	next := Run{content: r.content, start: r.start, live: *t.state, history: r.history, skipped: t.skipped}
	next.remember(c)
	if accept != nil {
		if err := accept(&next); err != nil {
			return nil, err
		}
	}
	*r = next
	return t.steps, nil
}

// Emit shows the player what just happened, and how everything looks now.
// A forecast only notes what it would do. The result is the number of the
// step, so that a reaction can name its cause.
func (t *transaction) emit(e Event) int {
	if t.preview {
		t.noteImpact(e)
		return 0
	}
	e.Parts = slices.Clone(e.Parts)
	t.steps = append(t.steps, Step{Event: e, Then: t.view(t.pack, t.start)})
	return len(t.steps)
}

// Skip keeps each mistake once, however often it happens in one move.
func (t *transaction) skip(s Skip) {
	if !slices.Contains(t.skipped, s) {
		t.skipped = append(t.skipped, s)
	}
}

// Rules are all that a fight knows about the run, for playing it and for
// working out a warning.
func (s *state) rules(p *core.Pack, start Start) fight.Resolver {
	return fight.Resolver{Field: &s.Field, Pack: p, Class: start.Class, Threat: s.Board.Threat, Step: s.danger(p, start, s.Board.Top().ID)}
}

// A fight gets no handle on the board. Its only exits return control to the run.
func (t *transaction) fighter() *fight.Resolver {
	if t.fighterState == nil {
		f := t.rules(t.pack, t.start)
		if t.preview {
			f.Preview = fight.NewPreview(t.open)
		}
		f.Emit, f.Skip, f.Finish, f.Wait = t.emit, t.skip, t.finish, t.wait
		t.fighterState = &f
	}
	return t.fighterState
}
func (t *transaction) wait(picking bool) {
	t.Decision = Fight
	if picking {
		t.Decision = Pick
	}
}
func (t *transaction) open() { t.impact.Open = true }
func (t *transaction) finish(won bool) {
	t.ended, t.Combat = t.Combat, nil
	t.Decision = Defeat
	if won {
		t.Wins++
		t.Decision = Decision(core.KindOf(t.pack.Rooms[t.Board.Top().Key].Kind).Opens)
	}
}
