package play

import (
	"errors"
	"fmt"
	"strings"

	"knifedrop/engine"
)

// A Table is one run that's being played by text.
type Table struct {
	run    *engine.Run
	test   bool // it can check things
	checks int
	began  []string      // what happened as a scene's fight began
	missed []engine.Skip // left out, and no check has expected it yet
}

func New(r *engine.Run) *Table { return &Table{run: r, missed: r.Skipped()} }

// A Reply is what came of one line. After a move, it also has what a window
// needs to show it.
type Reply struct {
	Text    string
	Command engine.Command // empty if nobody moved
	Steps   []engine.Step
}

func (r Reply) Moved() bool { return r.Command != engine.Command{} }

// Run is for looking at. Only a move changes it.
func (t *Table) Run() *engine.Run { return t.run }

// A Recorder can refuse a command before it becomes visible. The fingerprint
// belongs to the candidate run, so the recorder never needs the live table.
type Recorder func(c engine.Command, after string) error

// Do is one line. Keep gets the exact move before anyone sees the result. If
// it can't keep the move, the move never happened.
func (t *Table) Do(text []byte, keep Recorder) (Reply, error) {
	r, err := t.reply(text, keep)
	return r, explained(err)
}

// Explained says what's wrong in a script. The game never shows this, because
// it can name something hidden. Whoever plays by text has to be able to fix it.
func explained(err error) error {
	if f, ok := errors.AsType[*engine.Fault](err); ok {
		return f.Unwrap()
	}
	return err
}

func (t *Table) reply(text []byte, keep Recorder) (Reply, error) {
	l, err := read(text)
	if err != nil {
		return Reply{}, err
	}
	if t.test {
		return Reply{}, t.check(l)
	}
	if l.has("expect") || l.has("fails") {
		return Reply{}, errors.New("only a test can check something")
	}
	if l.moves() {
		return t.move(l, keep)
	}
	said, err := t.ask(l)
	return Reply{Text: said}, err
}

func (t *Table) ask(l line) (string, error) {
	switch l.verb {
	case "look":
		return t.look(l)
	case "try":
		return t.try(l.words["try"])
	case "close":
		return "There’s no window to close.", nil
	}
	return "", errNoWindow
}

var errNoWindow = errors.New("there’s no window, so no picture. To open one, add -log and a name, and -window")

// Resolve names against the same decision that will be committed.
func (t *Table) move(l line, keep Recorder) (Reply, error) {
	before := t.run.View()
	c, err := t.question(before, l).choice()
	if err != nil {
		return Reply{}, err
	}
	return t.make(before, c, keep)
}

// Make is the only way to make a move, whoever wants it. The move counts once
// keep has it, and nobody sees or hears anything before that.
func (t *Table) make(before engine.View, c engine.Command, keep Recorder) (Reply, error) {
	steps, err := t.run.PlayLogged(c, keep)
	if err != nil {
		return Reply{}, err
	}
	said := append([]string{told(before, c, steps)}, faulty(t.run.Skipped())...)
	return Reply{strings.Join(said, "\n"), c, steps}, nil
}

// Try asks the engine for its forecast. Without one, playing ahead would
// show what the player can't know yet.
func (t *Table) try(x any) (string, error) {
	v := t.run.View()
	c, f, err := t.forecast(v, x)
	if err != nil {
		return "", err
	}
	return foretold(v, c, f), nil
}

func (t *Table) forecast(v engine.View, x any) (engine.Command, engine.Forecast, error) {
	words, ok := x.(map[string]any)
	if !ok {
		return engine.Command{}, engine.Forecast{}, errors.New(`try takes a move, such as {"try":{"end":true}}`)
	}
	l := line{words: words}
	if err := l.sort(); err != nil {
		return engine.Command{}, engine.Forecast{}, err
	}
	if !l.moves() {
		return engine.Command{}, engine.Forecast{}, fmt.Errorf("try takes a move, and %q isn’t one", l.verb)
	}
	if l.has("expect") || l.has("fails") {
		return engine.Command{}, engine.Forecast{}, errors.New("put the check next to try, not inside it")
	}
	c, err := t.question(v, l).choice()
	if err != nil {
		return c, engine.Forecast{}, err
	}
	if !t.run.Foresees(c) {
		return c, engine.Forecast{}, fmt.Errorf("the game can’t show what %q would do. Play it to find out", c.Action)
	}
	f, err := t.run.Forecast(c)
	return c, f, err
}
