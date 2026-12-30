// Package session is a run someone is playing: recording it, saving it, and
// carrying on with it. It also finds the files that ship with the game.
package session

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"knifedrop/headless"
	"knifedrop/internal/checkpoint"
	"knifedrop/player"
	"knifedrop/sim"
)

// Session is a run someone is playing. Everything they do is recorded in a file
// that headless.Run can play back.
type Session struct {
	Run     *sim.Run
	Opening []sim.Event // what happened as it began
	File    string      // where it's being recorded
	Crashed error       // set if the rules broke. Nothing more can be done with it

	Seed   uint64
	Choice headless.Choice // what it was started with, if it was a choice

	file   *os.File
	record *json.Encoder
	saves  string // where it's saved, to carry on later, or nothing

	revision string // last checkpoint this session actually read or wrote
	pending  bool

	guard player.Guard
	shown player.View // the last one that could be worked out
}

// savedRun is a whole run, waiting to be carried on.
type savedRun struct {
	Generation string          `json:"generation,omitempty"`
	Choice     headless.Choice `json:"choice"`
	Run        sim.Save        `json:"run"`
}

const saveFile = "save.json"

// ErrUnsaved is for a command that worked, when keeping a record of it didn't. The run has moved
// on, so show how it stands now. Any other error means nothing changed.
var ErrUnsaved = errors.New("that might not be saved")

// errNoRecording is for a session that's only there to be looked at.
var errNoRecording = errors.New("this run went wrong as it was played back, so you can't carry on with it")

// New starts a run, and records it in dir.
func New(cat *sim.Catalog, dir string, setup headless.RunSetup) (*Session, error) {
	var r *sim.Run
	var opening []sim.Event
	if err := attempt(func() (err error) { r, opening, err = headless.StartRun(cat, setup); return err }); err != nil {
		return nil, err
	}
	if r.Delve != nil {
		setup.Version, setup.Content = sim.RulesVersion, cat.Version()
	}
	s := newSession(r, opening, setup.Seed)
	return s, s.begin(dir, headless.Line{Run: &setup})
}

// Replay carries on from wherever a file ends, such as a recording or a scenario.
// The new recording starts with everything in that file. If the file goes wrong,
// the session is still returned, as things stood just before that. You can only look at it.
func Replay(cat *sim.Catalog, dir, name string, file io.Reader) (*Session, error) {
	var text bytes.Buffer
	var p headless.Playing
	wrong := attempt(func() (err error) { p, err = headless.Play(cat, name, io.TeeReader(file, &text)); return err })
	if p.Run == nil {
		return nil, wrong
	}
	s := newSession(p.Run, p.Said, p.Seed)
	if wrong != nil {
		return s, wrong // there's no recording, because it wouldn't play back
	}
	err := s.open(dir, func(w io.Writer) error {
		_, err := w.Write(append(bytes.TrimRight(text.Bytes(), "\n"), '\n'))
		return err
	})
	if s.Crashed != nil {
		return nil, err // there's nothing to look at
	}
	return s, err
}

func newSession(r *sim.Run, opening []sim.Event, seed uint64) *Session {
	return &Session{Run: r, Opening: opening, Seed: seed, guard: player.Guard{Report: func(why any) {
		fmt.Fprintf(os.Stderr, "part of a preview is unknown, because a rule broke: %v\n%s", why, debug.Stack())
	}}}
}

var errBroke = errors.New("the game broke in the middle of that")

// attempt is for anything that runs the rules, because a broken one panics.
func attempt(do func() error) (err error) {
	defer func() {
		if why := recover(); why != nil {
			err = fmt.Errorf("%w: %v", errBroke, why)
			fmt.Fprintf(os.Stderr, "%v\n%s", err, debug.Stack())
		}
	}()
	return do()
}

// Start begins what was chosen. Only replace the exact checkpoint inspected,
// preserving an incompatible run even if the player never tries Continue.
func Start(cat *sim.Catalog, dir string, seed uint64, choice headless.Choice) (*Session, error) {
	setup, err := choice.Setup(cat, seed)
	if err != nil {
		return nil, err
	}
	s, err := New(cat, dir, setup)
	if err != nil {
		return nil, err
	}
	s.Choice = headless.Choice{Delve: setup.Delve.ID, Adventurer: setup.Adventurer}
	s.saves = filepath.Join(dir, saveFile)
	if err := s.replaceSlot(); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// Treat unreadable or incompatible saves as opaque data. Starting a new run
// must not destroy the old one, nor execute a previous game's Lua commands.
func (s *Session) replaceSlot() error {
	data, err := os.ReadFile(s.saves)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && !currentSave(data, s.Catalog()) {
		if _, err := preserve(filepath.Dir(s.saves), data); err != nil {
			return fmt.Errorf("keeping the previous save: %w", err)
		}
	}
	was := checkpoint.Revision(data)
	return s.save(&was)
}

func currentSave(data []byte, cat *sim.Catalog) bool {
	var saved savedRun
	return json.Unmarshal(data, &saved) == nil && saved.Run.Delve != nil &&
		saved.Run.Version == sim.SaveVersion && cat.CheckReplay(saved.Run.Rules, saved.Run.Content) == nil
}

// CanContinue says whether there's a run to carry on with.
func CanContinue(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, saveFile))
	return err == nil
}

// Only a rejected snapshot can authorize removal. An I/O failure has no
// snapshot and must never cause us to quarantine a readable file later.
type rejectedSave struct {
	dir   string
	data  []byte
	cause error
}

func (s *rejectedSave) Error() string { return filepath.Join(s.dir, saveFile) + ": " + s.cause.Error() }
func (s *rejectedSave) Unwrap() error { return s.cause }

// SetAside preserves the exact bytes Continue rejected. The locked revision
// check protects a new run even if a second window saved before this call.
func SetAside(failure error) (string, error) {
	var rejected *rejectedSave
	if !errors.As(failure, &rejected) {
		return "", errors.New("no rejected save")
	}
	aside, err := preserve(rejected.dir, rejected.data)
	if err != nil {
		return "", err
	}
	was := checkpoint.Revision(rejected.data)
	return aside, checkpoint.Update(filepath.Join(rejected.dir, saveFile), &was, nil)
}

// Use a unique path even for two restarts within the same millisecond.
func preserve(dir string, data []byte) (string, error) {
	out, err := os.CreateTemp(dir, "save-from-"+time.Now().Format("2006-01-02-150405")+"-*.json")
	if err != nil {
		return "", err
	}
	if _, err = out.Write(data); err == nil {
		err = out.Sync()
	}
	return out.Name(), errors.Join(err, out.Close())
}

// Continue carries on with the run that was saved.
func Continue(cat *sim.Catalog, dir string) (*Session, error) {
	path := filepath.Join(dir, saveFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var saved savedRun
	if err := json.Unmarshal(b, &saved); err != nil {
		return nil, &rejectedSave{dir, b, err}
	}
	var r *sim.Run
	var opening []sim.Event
	if err := attempt(func() (err error) { r, opening, err = saved.Run.Continue(cat); return err }); err != nil {
		return nil, &rejectedSave{dir, b, err}
	}
	// The cards can have changed since it was saved. What happens from here, and the
	// recording of it, belongs to the ones there are now.
	saved.Run.Content = cat.Version()
	s := newSession(r, opening, saved.Run.Seed)
	s.Choice, s.saves = saved.Choice, path
	s.revision = checkpoint.Revision(b)
	return s, s.begin(dir, headless.Line{Load: &saved.Run})
}

// begin records how the run started.
func (s *Session) begin(dir string, first headless.Line) error {
	return s.open(dir, func(w io.Writer) error { return json.NewEncoder(w).Encode(first) })
}

// open starts the recording, as long as there's something to show.
func (s *Session) open(dir string, write func(io.Writer) error) error {
	if s.Frame(); s.Crashed != nil {
		return s.Crashed
	}
	file, err := newFile(dir, s.Seed)
	if err != nil {
		return err
	}
	s.file, s.File, s.record = file, file.Name(), json.NewEncoder(file)
	if err := write(file); err != nil {
		return errors.Join(err, file.Close())
	}
	return nil
}

// Catalog lets clients resolve the names and effects referenced by this session.
func (s *Session) Catalog() *sim.Catalog { return s.Run.Catalog }

// View keeps both clients on the same projection of the live run.
func (s *Session) View() player.View { return s.show(s.guard.Look) }

// Began is who you met at the start of this fight, even if they've died since.
func (s *Session) Began() []player.Enemy { return player.Began(s.Run) }

// Frame leaves detailed aiming previews to the card under the pointer.
func (s *Session) Frame() player.View { return s.show(s.guard.Frame) }

// PaidWith is a card in your hand as it would be with these dice on it.
func (s *Session) PaidWith(num int, dice []int) (player.Card, bool) {
	return s.guard.PaidWith(s.Run, num, dice)
}

// show stays on the last view if the rules break in a way that the guard can't
// show as unknown. Nothing you did after that could be trusted.
func (s *Session) show(look func(*sim.Run) player.View) player.View {
	if s.Crashed == nil {
		s.crash(attempt(func() error { s.shown = look(s.Run); return nil }))
	}
	return s.shown
}

// Can is whether a command would be allowed now.
func (s *Session) Can(c sim.Command) bool { return s.check(c) == nil }

func (s *Session) check(c sim.Command) (err error) {
	if s.Crashed != nil {
		return s.Crashed
	}
	if s.guard.Try(func() { err = s.Run.Check(c) }) {
		return errBroke
	}
	return err
}

// read works out which command a line means, for this run.
func (s *Session) read(l headless.Line) (c sim.Command, err error) {
	if s.Crashed != nil {
		return c, s.Crashed
	}
	if s.guard.Try(func() { c, err = l.Command(s.Run) }) {
		return c, errBroke
	}
	return c, err
}

func (s *Session) Ongoing() bool { return s.Run.Outcome == sim.Ongoing }

// Resolve checks typed input and scripts without committing the command.
// Only legal commands may index a slot in the current view.
func (s *Session) Resolve(l headless.Line) (sim.Command, error) {
	c, err := s.read(l)
	if err != nil {
		return c, err
	}
	return c, s.check(c)
}

// Play does what a line says.
func (s *Session) Play(l headless.Line) ([]sim.Event, error) {
	c, err := s.read(l)
	if err != nil {
		return nil, err
	}
	return s.Do(c)
}

// Do applies a command. A refused command changes nothing, and isn't recorded. If the error is
// ErrUnsaved, it wasn't refused.
func (s *Session) Do(c sim.Command) (events []sim.Event, err error) {
	if s.Crashed != nil {
		return nil, s.Crashed
	}
	if s.record == nil {
		return nil, errNoRecording
	}
	err = attempt(func() (err error) { events, err = s.apply(c); return err })
	if errors.Is(err, errBroke) {
		s.crash(err)
		return nil, s.Crashed
	}
	return events, err
}

func (s *Session) apply(c sim.Command) ([]sim.Event, error) {
	events, err := s.Run.ApplyRecording(c, func() error {
		if err := s.record.Encode(headless.Record(s.Run, c)); err != nil {
			return fmt.Errorf("recording the run: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := s.keep(); err != nil {
		return events, fmt.Errorf("%w: %w", ErrUnsaved, err)
	}
	return events, nil
}

// keep ends the recording with the final outcome before retiring the save.
func (s *Session) keep() error {
	if s.Run.Outcome != sim.Ongoing {
		return errors.Join(s.record.Encode(headless.Line{Expect: ending(s.Run)}), s.save(&s.revision))
	}
	return s.save(&s.revision)
}

// crash is for when the rules break. The turn could be half finished, so nothing after that
// can be trusted.
func (s *Session) crash(broke error) {
	switch {
	case broke == nil:
	case s.File == "":
		s.Crashed = broke
	default:
		s.Crashed = fmt.Errorf("%w. It's recorded in %s", broke, s.File)
	}
}

// ending is how the run finished, so a recording can tell if it ever goes
// differently.
func ending(r *sim.Run) *headless.Expect {
	return &headless.Expect{Round: &r.Fight.Round, Run: &headless.ExpectRun{
		Outcome: r.Outcome, Fight: &r.Number, Health: &r.Health, Threat: &r.Threat,
	}}
}

// Unsaved stays true across a failed checkpoint even after a UI toast expires.
func (s *Session) Unsaved() bool { return s.pending }

// RetrySave never repeats a move or writes a duplicate ending to the replay.
func (s *Session) RetrySave() error {
	if !s.pending {
		return nil
	}
	if s.Crashed != nil {
		return s.Crashed
	}
	return attempt(func() error { return s.save(&s.revision) })
}

func (s *Session) CanSaveCopy() bool {
	return s.pending && s.Crashed == nil && s.Run.Outcome == sim.Ongoing
}

// SaveCopy writes a normal Continue slot in a new folder. It leaves both
// the shared game and the current recording alone, even on failure.
func (s *Session) SaveCopy() (string, error) {
	if !s.CanSaveCopy() {
		return "", errors.New("no pending game to copy")
	}
	dir, err := os.MkdirTemp(filepath.Dir(s.saves), "recovered-")
	if err != nil {
		return "", err
	}
	copy := &Session{Run: s.Run, Choice: s.Choice, saves: filepath.Join(dir, saveFile)}
	if err := attempt(func() error { return copy.save(&copy.revision) }); err != nil {
		return "", err
	}
	return dir, nil
}

func (s *Session) save(expected *string) (err error) {
	if s.saves == "" {
		return nil
	}
	s.pending = true
	var data []byte
	if s.Run.Outcome == sim.Ongoing {
		run, err := s.Run.Save()
		if err != nil {
			return err
		}
		// Even a restart with the same seed and board is a new slot owner.
		data, err = json.Marshal(savedRun{Generation: rand.Text(), Choice: s.Choice, Run: run})
		if err != nil {
			return err
		}
	}
	if err = checkpoint.Update(s.saves, expected, data); err != nil {
		return fmt.Errorf("saving the run: %w", err)
	}
	s.pending = false
	s.revision = checkpoint.Revision(data)
	return nil
}

func (s *Session) Close() error { return s.file.Close() }

// newFile never reuses a file, so one fight can't wipe the recording of another.
func newFile(dir string, seed uint64) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	base := fmt.Sprintf("%s-seed-%d", time.Now().Format("2006-01-02-150405"), seed)
	for n := 1; ; n++ {
		name := base + ".jsonl"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.jsonl", base, n)
		}
		file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if !errors.Is(err, os.ErrExist) {
			return file, err
		}
	}
}
