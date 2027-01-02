package play

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"knifedrop/engine"
	"knifedrop/internal/checkpoint"
)

// A Log keeps one run going from one command to the next. It holds exact
// moves, with a fingerprint of the run after each of them. So a log can't
// turn into a different run when someone changes the rules.
type Log struct {
	*Table
	path, revision string
	text           []byte
	release        func() error
	publish        func(path, expected string, data []byte) error
}

// Logs is where kdh keeps them, from the project's folder. They're disposable,
// and never near a player's saves.
const Logs = "dist/kdh"

var simple = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func logPath(dir, name string) (string, error) {
	if !simple.MatchString(name) {
		return "", fmt.Errorf("%q can’t be the name of a log. Use letters, numbers, - and _", name)
	}
	return filepath.Join(dir, name+".jsonl"), nil
}

// Create starts a log, and never replaces one. The past is what was already
// played somewhere else, such as in a save.
func Create(files fs.FS, dir, name string, s Setup, past ...engine.Command) (*Log, error) {
	path, err := logPath(dir, name)
	if err != nil {
		return nil, err
	}
	t, err := s.Open(files)
	if err != nil {
		return nil, err
	}
	text, err := t.written(s, past)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(path); err == nil {
		return nil, fmt.Errorf("there’s already a log called %q. Leave out -new to go on with it, or use another name to start again", name)
	}
	release, err := hold(dir, name)
	if err != nil {
		return nil, err
	}
	l := &Log{Table: t, path: path, release: release, publish: checkpoint.Update}
	return l.or(l.write(text))
}

// Busy means that another program is playing this run.
type Busy struct {
	Log     string
	Program int
}

func (b *Busy) Error() string {
	if b.Program == 0 { // it hasn't said yet
		return fmt.Sprintf("another program is playing %q", b.Log)
	}
	return fmt.Sprintf("another program is playing %q. Its number is %d", b.Log, b.Program)
}

// Hold makes this the only program that plays a log, from before it reads the
// log until it's done. Each write has its own lock too, for a moment.
func hold(dir, name string) (func() error, error) {
	release, err := checkpoint.Hold(filepath.Join(dir, name+".lock"))
	if h, ok := errors.AsType[*checkpoint.Holder](err); ok {
		return nil, &Busy{name, h.Program}
	}
	return release, err
}

// Folder has whatever belongs to this log and isn't a move.
func (l *Log) Folder() string { return strings.TrimSuffix(l.path, filepath.Ext(l.path)) }

// Close lets another program play this log.
func (l *Log) Close() error {
	if l.release == nil {
		return nil
	}
	release := l.release
	l.release = nil
	return release()
}

// Or is the log, unless something went wrong with it. Then it's closed.
func (l *Log) or(err error) (*Log, error) {
	if err != nil {
		return nil, errors.Join(err, l.Close())
	}
	return l, nil
}

// Make is a move that somebody chose in the window.
func (l *Log) Make(c engine.Command) (Reply, error) { return l.make(l.run.View(), c, l.Keep) }

// Line is one typed line.
func (l *Log) Line(text []byte) (Reply, error) { return l.Do(text, l.Keep) }

// Written is a whole log up to now, so that a long past is saved only once.
func (t *Table) written(s Setup, past []engine.Command) ([]byte, error) {
	h, err := t.made(s)
	if err != nil {
		return nil, err
	}
	text, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	text = append(text, '\n')
	err = t.Follow(past, func(c engine.Command, after string) error {
		text = append(text, stamped(c, after)+"\n"...)
		return nil
	})
	return text, err
}

// Made is the first line of a log. It has what everything after it relies on.
func (t *Table) made(s Setup) (Header, error) {
	rec := t.run.Recording()
	start, err := t.run.Fingerprint()
	content := checkpoint.Revision([]byte(rec.Core + "\n" + s.Lua))
	return Header{Language: language, Kind: "log", Setup: s, Rules: rec.Version, Content: content, Start: start}, err
}

// Write saves the log with one more move. If it can't say that it worked, the
// file can. But if something else got there first, the move isn't this one,
// even if it looks the same.
func (l *Log) write(text []byte) error {
	if l.release == nil {
		return os.ErrClosed
	}
	err := l.publish(l.path, l.revision, text)
	if errors.Is(err, checkpoint.ErrChanged) {
		return errors.New("something else has used this log since you opened it, so this move wasn’t made. Look at it again")
	}
	if err != nil && !l.Same(text) {
		return fmt.Errorf("this move wasn’t made, because the log can’t be saved: %w", err)
	}
	l.text, l.revision = text, checkpoint.Revision(text)
	return nil
}

// Same says if the file is this text now, and nothing else.
func (l *Log) Same(text []byte) bool {
	now, err := os.ReadFile(l.path)
	return err == nil && bytes.Equal(now, text)
}

// Current says if the file is still what this program has read and written.
func (l *Log) Current() bool { return l.Same(l.text) }

// Keep appends beyond the committed prefix. Only write advances the
// length on success, so a failed candidate can be overwritten on retry.
func (l *Log) Keep(c engine.Command, after string) error {
	return l.write(append(l.text, stamped(c, after)+"\n"...))
}

// Stamped records where this exact choice led, for checking every replay.
func stamped(c engine.Command, after string) string {
	move := Exact(c)
	return fmt.Sprintf("%s,%s}", move[:len(move)-1], pair("after", after))
}

// Continue opens a log to play on. The rules and the content have to be the
// ones that it was made with.
func Continue(files fs.FS, dir, name string) (*Log, error) {
	path, err := logPath(dir, name)
	if err != nil {
		return nil, err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, missing(name)
	}
	release, err := hold(dir, name)
	if err != nil {
		return nil, err
	}
	snapshot, err := compatible(files, dir, name)
	if err == nil {
		err = snapshot.again(name, func(string) {})
	}
	if err != nil {
		return nil, errors.Join(err, release())
	}
	// No publisher exists until replay has reached the locked revision.
	return &Log{
		Table: snapshot.Table, path: path, text: snapshot.text,
		revision: checkpoint.Revision(snapshot.text), release: release, publish: checkpoint.Update,
	}, nil
}

// LogOpening gives a joining window only what it needs to print. The
// header and presence of a first move come from one read of the log.
func LogOpening(files fs.FS, dir, name string) (string, error) {
	snapshot, err := compatible(files, dir, name)
	if err != nil {
		return "", err
	}
	if snapshot.hasMoves {
		return "", nil
	}
	return snapshot.Opening(), nil
}

// Inspection and replay can simulate the recorded decisions privately.
// They have neither a publisher nor a lock to release.
type logSnapshot struct {
	*Table
	text     []byte
	hasMoves bool
}

func compatible(files fs.FS, dir, name string) (*logSnapshot, error) {
	l, changed, err := open(files, dir, name)
	if err != nil {
		return nil, err
	}
	if changed != "" {
		return nil, fmt.Errorf("%s since this log was made, so you can’t go on with it. To see it as it plays now, use -replay", changed)
	}
	return l, nil
}

// Moves are the lines of a log, without the first one. It only reads the file.
func Moves(dir, name string) ([]string, error) {
	path, err := logPath(dir, name)
	if err != nil {
		return nil, err
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")[1:], nil
}

// Free says if nobody is playing this log now.
func Free(dir, name string) error {
	if _, err := logPath(dir, name); err != nil {
		return err
	}
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	release, err := hold(dir, name)
	if err != nil {
		return err
	}
	return release()
}

func missing(name string) error {
	return fmt.Errorf("there’s no log called %q. To start one, add -new", name)
}

// Replay shows a log again and changes nothing. After a change to the rules
// or the content, it says where the run is no longer the same.
func Replay(files fs.FS, dir, name string, out io.Writer) error {
	l, changed, err := open(files, dir, name)
	if err != nil {
		return err
	}
	if changed != "" {
		fmt.Fprintf(out, "Warning: %s since this log was made.\n", changed)
	}
	err = l.again(name, func(reply string) { fmt.Fprintln(out, reply) })
	fmt.Fprintln(out, l.Position())
	return err
}

func open(files fs.FS, dir, name string) (*logSnapshot, string, error) {
	path, err := logPath(dir, name)
	if err != nil {
		return nil, "", err
	}
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, "", missing(name)
	}
	if err != nil {
		return nil, "", err
	}
	h, moves, err := header(text)
	if err != nil {
		return nil, "", err
	}
	if h.Kind != "log" || h.LuaFile != "" {
		return nil, "", fmt.Errorf("this is a %q, not a log", h.Kind)
	}
	t, err := h.Open(files)
	if err != nil {
		return nil, "", err
	}
	now, err := t.made(h.Setup)
	l := &logSnapshot{Table: t, text: text, hasMoves: len(moves) > 0}
	return l, h.changed(now), err
}

func (h Header) changed(now Header) string {
	switch {
	case h.Rules != now.Rules:
		return "the rules have changed"
	case h.Content != now.Content:
		return "the content or the scene has changed"
	case h.Start != now.Start:
		return "the way a run starts has changed"
	}
	return ""
}

// Again makes every move of a log. Each has to lead where it did before.
func (l *logSnapshot) again(name string, tell func(string)) error {
	if l.text[len(l.text)-1] != '\n' {
		return fmt.Errorf("%s: the last line is cut off", name)
	}
	lines := bytes.Split(l.text[:len(l.text)-1], []byte("\n"))
	for i, text := range lines[1:] {
		reply, err := l.repeat(text)
		if err != nil {
			return &Mistake{name, i + 2, len(lines) - i - 2, err}
		}
		tell(reply.Text)
	}
	return nil
}

func (l *logSnapshot) repeat(text []byte) (Reply, error) {
	var words map[string]any
	if err := json.Unmarshal(text, &words); err != nil {
		return Reply{}, errors.New("this isn’t a move from a log")
	}
	after := words["after"]
	delete(words, "after")
	move := line{words: words}
	if err := move.sort(); err != nil {
		return Reply{}, err
	}
	if !move.moves() {
		return Reply{}, errors.New("a log only has moves")
	}
	return l.move(move, func(c engine.Command, now string) error {
		if now != after {
			return errors.New("from this move on, the run isn’t the one in the log")
		}
		if want := stamped(c, now); want != string(text) {
			return fmt.Errorf("someone has edited this line. It should be %s", want)
		}
		return nil
	})
}
