package engine

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"knifedrop/engine/internal/core"
)

// Bump when the rules, stream assignment or checkpoint layout changes.
// A recording describes exact decisions; a checkpoint also contains what
// is waiting. Loading it never plays or pays for an earlier command.
const format = 2

type Recording struct {
	Version  int
	Core     string
	Start    Start
	Commands []Command
}

func (r *Run) Recording() Recording {
	return Recording{format, r.content.p.Revision(), r.start, slices.Clone(r.history)}
}

func (c *Content) compatible(rec Recording) error {
	if rec.Version != format || rec.Core != c.p.Revision() {
		return errors.New("this run needs a different engine or Core pack")
	}
	return nil
}

// Replay deliberately goes through Play to check legality and future draws.
// It is independent of storage and has no authority to unlock anything.
func (c *Content) Replay(rec Recording) (*Run, error) {
	if err := c.compatible(rec); err != nil {
		return nil, err
	}
	r, err := c.New(rec.Start)
	if err != nil {
		return nil, err
	}
	for i, cmd := range rec.Commands {
		if _, err := r.Play(cmd); err != nil {
			return nil, fmt.Errorf("decision %d: %w", i+1, err)
		}
	}
	return r, nil
}

type checkpoint struct {
	Recording
	State state
}

type envelope struct {
	Data json.RawMessage
	Sum  [32]byte
}

// Save returns independent bytes suitable for atomic replacement. The checksum
// detects accidental corruption of local files. It is not authentication.
func (r *Run) Save() ([]byte, error) {
	payload, err := json.Marshal(checkpoint{r.Recording(), r.live})
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{payload, sha256.Sum256(payload)})
}

func (c *Content) Restore(data []byte) (*Run, error) {
	var file envelope
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if sha256.Sum256(file.Data) != file.Sum {
		return nil, errors.New("damaged checkpoint")
	}
	var saved checkpoint
	if err := json.Unmarshal(file.Data, &saved); err != nil {
		return nil, err
	}
	if err := c.compatible(saved.Recording); err != nil {
		return nil, err
	}
	r := &Run{content: c, start: saved.Start, live: saved.State, history: saved.Commands}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// Validate references without executing hooks or rerunning the reveal. A
// pending choice must still refer to the paid card and three distinct offers.
func (r *Run) validate() error {
	p, s := r.content.p, r.live
	if s.Number != len(r.history)+1 || s.Board.Phase < 0 || s.Board.Phase >= len(p.Chapters[r.start.Chapter].Phases) {
		return errors.New("invalid decision or phase")
	}
	if _, ok := p.Classes[r.start.Class]; !ok {
		return errors.New("missing class")
	}
	if err := s.validateDecision(); err != nil {
		return err
	}
	if err := s.validateCopies(p); err != nil {
		return err
	}

	if s.Combat != nil {
		return s.Combat.validate(r.content, s.Decision)
	}
	return nil
}

func (s *state) validateDecision() error {
	switch s.Decision {
	case Table, Camp, Reward, Victory, Defeat:
		if s.Combat != nil {
			return errors.New("unexpected combat")
		}
	case Fight, Pick:
		if s.Combat == nil {
			return errors.New("missing combat")
		}
	default:
		return errors.New("unknown decision")
	}
	return nil
}

func (h hero) valid(p *core.Pack) bool {
	return h.Branches != nil && len(h.Dice) > 0 && len(h.Deck) > 0 && known(h.Dice, p.Dice) && known(h.Gear, p.Gear)
}

// Reject dangling references before a restored view can index a face,
// branch, room or intent. Checks here don't spend any game randomness.
func (s *state) validateCopies(p *core.Pack) error {
	if !s.Hero.valid(p) {
		return errors.New("missing build")
	}
	for _, x := range s.Hero.Deck {
		card, ok := p.Cards[x.Key]
		n := s.Hero.Branches[x.ID]
		if !ok || n < 0 || n > len(card.Branches) {
			return errors.New("invalid card copy")
		}
	}
	return s.validateBoard(p)
}

func (s *state) validateBoard(p *core.Pack) error {
	if s.Board.Active < 0 || s.Board.Active >= len(s.Board.Stacks) {
		return errors.New("invalid pile")
	}
	if s.Decision != Table && len(s.Board.Stacks[s.Board.Active]) == 0 {
		return errors.New("missing room")
	}
	for _, pile := range s.Board.Stacks {
		if !known(pile, p.Rooms) {
			return errors.New("unknown room")
		}
	}
	return nil
}

func known[T any](list []copyID, defs map[string]T) bool {
	for _, x := range list {
		if _, ok := defs[x.Key]; !ok {
			return false
		}
	}
	return true
}

func (b *battle) validate(c *Content, decision Decision) error {
	if err := b.validateDice(c.p); err != nil {
		return err
	}
	for _, e := range b.Foes {
		if e.Due < 1 || e.Move < 0 || e.Move >= len(c.p.Enemies[e.Key].Moves) {
			return errors.New("invalid enemy plan")
		}
	}
	if decision == Pick {
		return b.checkOffers(c)
	}
	if b.Pending != nil {
		return errors.New("unexpected continuation")
	}
	return nil
}

func (b *battle) validateDice(p *core.Pack) error {
	for _, r := range b.Rolled {
		if r.Face < 1 || r.Face > len(p.Dice[r.Die.Key].Faces) || !slices.Contains(b.Pool, r.Die) {
			return errors.New("invalid die result")
		}
	}
	return nil
}

func (b *battle) checkOffers(c *Content) error {
	pick := b.Pending
	if pick == nil || len(pick.Cards) != 3 {
		return errors.New("missing offers")
	}
	if !slices.ContainsFunc(b.Discard, func(x copyID) bool { return x.ID == pick.Source }) {
		return errors.New("missing source")
	}
	seen := map[ID]bool{}
	for _, card := range pick.Cards {
		if _, ok := c.p.Cards[card.Key]; !ok || seen[card.ID] {
			return errors.New("invalid offers")
		}
		seen[card.ID] = true
	}
	return nil
}
