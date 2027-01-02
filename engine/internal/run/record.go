package run

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	core "knifedrop/content"
)

// Bump when the rules, stream assignment or checkpoint layout changes.
// A recording describes exact decisions; a checkpoint also contains what
// is waiting. Loading it never plays or pays for an earlier command. Saves
// live in a folder with this number, so a new one starts a new folder.
const Format = 16

type Recording struct {
	Version  int
	Core     string
	Start    Start
	Commands []Command
}

// History is immutable. A candidate or a copy of a run can share every
// earlier decision without either branch overwriting the other's next move.
type history struct {
	previous *history
	command  Command
	count    int
}

// Remember adds one private entry. Only saves and recordings need the
// complete sequence in play order.
func (r *Run) remember(c Command) {
	r.history = &history{previous: r.history, command: c, count: r.MoveCount() + 1}
}

// MoveCount reports committed moves without walking the history.
func (r *Run) MoveCount() int {
	if r.history == nil {
		return 0
	}
	return r.history.count
}

// Recording gives callers their own copy, preserving nil for a new run
// so that the first save still has the same representation.
func (r *Run) Recording() Recording {
	var commands []Command
	if r.history != nil {
		commands = make([]Command, r.MoveCount())
		for h := r.history; h != nil; h = h.previous {
			commands[h.count-1] = h.command
		}
	}
	return Recording{Format, r.content.p.Revision(), r.start, commands}
}

// ErrOther means that nothing is wrong with a run, but it isn't from this
// game. Any other error from Restore means that the save is damaged.
var ErrOther = errors.New("this run needs a different engine or Core pack")

func (c *Content) compatible(rec Recording) error {
	if rec.Version != Format || rec.Core != c.p.Revision() {
		return ErrOther
	}
	return nil
}

// Fingerprint is the same for two runs only if everything about them is, with
// what's hidden and the luck to come. It gives away none of that, and it says
// nothing about which content the run is from.
func (r *Run) Fingerprint() (string, error) {
	data, err := json.Marshal(r.live)
	return fingerprint(data), err
}

func fingerprint(state []byte) string {
	sum := sha256.Sum256(state)
	return fmt.Sprintf("%x", sum[:6])
}

// Recorded reads how a run was played, from a save or from the recording of a
// finished run. A save also has the fingerprint of where the run was. The
// rules and the content can be others than today's, so check both.
func Recorded(data []byte) (rec Recording, print string, err error) {
	var file envelope
	if err := json.Unmarshal(data, &file); err != nil {
		return rec, "", err
	}
	if file.Data == nil {
		err = json.Unmarshal(data, &rec)
		return rec, "", err
	}
	if sha256.Sum256(file.Data) != file.Sum {
		return rec, "", errDamaged
	}
	var saved struct {
		Recording
		State json.RawMessage
	}
	err = json.Unmarshal(file.Data, &saved)
	return saved.Recording, fingerprint(saved.State), err
}

var errDamaged = errors.New("damaged checkpoint")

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

// Snapshot contains the exact state to publish for one decision. Only a
// finished run also supplies a recording and possible chapter unlock.
type Snapshot struct {
	Data, Recording []byte
	Unlock          string
}

// Prepare both documents from the same immutable command sequence.
// A rejected write never needs to roll back an already visible decision.
func (r *Run) snapshot() (Snapshot, error) {
	rec := r.Recording()
	data, err := r.encode(rec)
	if err != nil {
		return Snapshot{}, err
	}
	s := Snapshot{Data: data}
	if r.Finished() {
		s.Recording, err = json.Marshal(rec)
		s.Unlock = r.Unlock()
	}
	return s, err
}

// Save returns independent bytes suitable for atomic replacement. The checksum
// detects accidental corruption of local files. It is not authentication.
func (r *Run) Save() ([]byte, error) {
	return r.encode(r.Recording())
}

func (r *Run) encode(rec Recording) ([]byte, error) {
	payload, err := json.Marshal(checkpoint{rec, r.live})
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
		return nil, errDamaged
	}
	// Another version can have another layout, so look at the version first.
	var from struct {
		Version int
		Core    string
	}
	if err := json.Unmarshal(file.Data, &from); err != nil {
		return nil, err
	}
	if err := c.compatible(Recording{Version: from.Version, Core: from.Core}); err != nil {
		return nil, err
	}
	var saved checkpoint
	if err := json.Unmarshal(file.Data, &saved); err != nil {
		return nil, err
	}
	r := &Run{content: c, start: saved.Start, live: saved.State}
	for _, cmd := range saved.Commands {
		r.remember(cmd)
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// Validate references without executing hooks or rerunning the reveal. A
// pending choice must still refer to the paid card and distinct offers.
func (r *Run) validate() error {
	p, s := r.content.p, r.live
	if s.Number != r.MoveCount()+1 || s.Board.Phase < 0 || s.Board.Phase >= len(p.Chapters[r.start.Chapter].Phases) {
		return errors.New("invalid decision or phase")
	}
	if _, ok := p.Classes[r.start.Class]; !ok {
		return errors.New("missing class")
	}
	if err := s.validateDanger(p.Chapters[r.start.Chapter]); err != nil {
		return err
	}
	return r.validateState(p, &s)
}
func (r *Run) validateState(p *core.Pack, s *state) error {
	if err := s.validateDecision(); err != nil {
		return err
	}
	if err := s.validateCopies(p); err != nil {
		return err
	}

	if s.Combat != nil {
		if err := s.Combat.Validate(p, s.Decision, p.AbilityFor(r.start.Class)); err != nil {
			return err
		}
	}
	return r.integrity()
}

func (s *state) validateDanger(ch core.Chapter) error {
	if s.Board.Threat < 0 || s.Board.Threat > len(ch.Danger) || s.Board.Exposed == nil {
		return errors.New("invalid threat")
	}
	for _, n := range s.Board.Exposed {
		if n < 0 || n > len(ch.Danger) {
			return errors.New("invalid exposure")
		}
	}
	return nil
}

func (s *state) validateDecision() error {
	switch s.Decision {
	case Table, Camp, Visit, Reward, Carve, Victory, Defeat:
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

func valid(h hero, p *core.Pack) bool {
	return h.Branches != nil && h.Places != nil && len(h.Dice) > 0 && len(h.Deck) > 0 && !slices.ContainsFunc(h.Dice, func(d die) bool { return !d.Known(p) }) && known(h.Gear, p.Gear)
}

// Reject dangling references before a restored view can index a face,
// branch, room or intent. Checks here don't spend any game randomness.
func (s *state) validateCopies(p *core.Pack) error {
	if !valid(s.Hero, p) {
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
