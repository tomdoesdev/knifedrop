package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"knifedrop/internal/link"
	"knifedrop/internal/play"
)

// How long to wait for a window that has the log already, and for a new one.
// The system can take a while over a program that it hasn't seen before.
// [Example]
const soon, opening = 5 * time.Second, time.Minute

// A game is the real game as its code is now.
type game struct{ path, mark, look string }

// Kept plays a run that has a log. Whoever has the log's lock decides if it
// goes through a window, and that stays so until the end of this command.
func (o options) kept(files fs.FS, text []byte, out io.Writer) error {
	if play.Closes(text) {
		return o.shut(out)
	}
	g, err := o.game(files)
	if err != nil {
		return err
	}
	l, err := o.open(files)
	if _, busy := errors.AsType[*play.Busy](err); busy && !o.fresh {
		return o.join(files, g, text, out)
	}
	if err != nil {
		return err
	}
	if o.window {
		return o.show(l, g, text, out)
	}
	return errors.Join(l.Play("stdin", text, out, l.Keep), l.Close())
}

// Game is only there with -window. By text, nobody has to wait for it.
func (o options) game(files fs.FS) (game, error) {
	if !o.window {
		return game{}, nil
	}
	return o.ready(files)
}

func (o options) folder() string { return filepath.Join(play.Logs, o.log) }

// Ready finds out what could go wrong before there's a new log.
func (o options) ready(files fs.FS) (game, error) {
	if !link.Works {
		return game{}, link.ErrSystem
	}
	if _, err := link.Place(o.folder()); err != nil {
		return game{}, err
	}
	return built(files)
}

// Built compiles the game. That's quick if nothing has changed. Git's details
// stay out, or each commit would look like a change.
func built(files fs.FS) (g game, err error) {
	g.path = filepath.Join(play.Logs, ".game", "game") // no log can have this name
	if runtime.GOOS == "windows" {
		g.path += ".exe"
	}
	text, err := exec.Command("go", "build", "-buildvcs=false", "-o", g.path, "./cmd/game").CombinedOutput()
	if err != nil {
		return g, fmt.Errorf("the game doesn’t build, so nothing was played:\n%s", text)
	}
	if g.mark, err = link.FileMark(g.path); err != nil {
		return g, err
	}
	look, err := fs.Sub(files, "assets/look")
	if err != nil {
		return g, err
	}
	g.look, err = link.Mark(look)
	return g, err
}

// Show opens a window for this log, which has to be free first.
func (o options) show(l *play.Log, g game, text []byte, out io.Writer) error {
	if err := l.Close(); err != nil {
		return err
	}
	c, err := o.launch(g)
	if errors.Is(err, link.ErrBusy) { // somebody else was first
		return err
	}
	if err == nil {
		err = o.appears(c)
	}
	if err != nil {
		return fmt.Errorf("the window didn’t open: %w\nThe log is there. To go on by text, use -log %s without -window", err, o.log)
	}
	return o.talk(c, g, l.Opening(), text, out)
}

// Appears waits for the first picture. A window listens before it draws, so it
// can still stop in between.
func (o options) appears(c *link.Client) error {
	a, err := c.Ask("")
	if err == nil && a.Error == "" {
		return nil
	}
	switch {
	case err == nil:
		err = errors.New(a.Error)
	case errors.Is(err, link.ErrGone) || errors.Is(err, link.ErrLost):
		err = fmt.Errorf("it stopped before its first picture, and said: %s", o.lastWords())
	}
	return errors.Join(err, c.Close())
}

// Launch starts the game apart from this command. Its messages go in a file.
// Otherwise whoever reads the output of this command would wait for the window
// to close.
func (o options) launch(g game) (*link.Client, error) {
	if err := link.Private(o.folder()); err != nil {
		return nil, err
	}
	said, err := os.Create(filepath.Join(o.folder(), "window.log"))
	if err != nil {
		return nil, err
	}
	path, err := filepath.Abs(g.path)
	if err != nil {
		return nil, errors.Join(err, said.Close())
	}
	cmd := exec.Command(path, "-kdh", o.log, fmt.Sprintf("-fast=%t", o.fast))
	cmd.Stdout, cmd.Stderr, cmd.SysProcAttr = said, said, apart()
	err = errors.Join(cmd.Start(), said.Close())
	if err != nil {
		return nil, err
	}
	stopped := make(chan error, 1)
	go func() {
		_ = cmd.Wait()
		stopped <- fmt.Errorf("it stopped, and said: %s", o.lastWords())
	}()
	return link.Dial(o.folder(), opening, stopped)
}

func (o options) lastWords() string {
	text, _ := os.ReadFile(filepath.Join(o.folder(), "window.log"))
	return last(string(text))
}

// Last is the end of what a window had to say. If it crashed, the reason comes
// first, and then a long list of where.
func last(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	crash := slices.IndexFunc(lines, func(s string) bool {
		return strings.HasPrefix(s, "panic: ") || strings.HasPrefix(s, "fatal error: ")
	})
	from := max(0, len(lines)-5)
	if crash >= 0 {
		from = crash
	}
	return cmp.Or(strings.Join(lines[from:min(len(lines), from+5)], "\n"), "nothing")
}

// Join uses the window that's open. Everything has to be as it was when the
// window opened, or you'd change something and still see the old one.
func (o options) join(files fs.FS, g game, text []byte, out io.Writer) error {
	l, err := play.Fits(files, play.Logs, o.log)
	if err != nil {
		return err
	}
	if g.path == "" {
		if g, err = o.ready(files); err != nil {
			return err
		}
	}
	c, err := o.reach()
	if err != nil {
		return err
	}
	moves, err := play.Moves(play.Logs, o.log)
	if err != nil {
		return errors.Join(err, c.Close())
	}
	begins := ""
	if len(moves) == 0 {
		begins = l.Opening()
	}
	return o.talk(c, g, begins, text, out)
}

func (o options) reach() (*link.Client, error) {
	c, err := link.Dial(o.folder(), soon, nil)
	if err == nil || errors.Is(err, link.ErrBusy) {
		return c, err
	}
	// Look again. That program may be done, or it's another one now.
	if err := play.Free(play.Logs, o.log); err != nil {
		return nil, fmt.Errorf("%w, and no window answers, so nothing was played", err)
	}
	return nil, errors.New("another program was playing this log, so nothing was played. It’s done now, so try again")
}

// Talk sends the lines one by one, and then asks where the run is, as by text.
func (o options) talk(c *link.Client, g game, begins string, text []byte, out io.Writer) error {
	if err := o.same(c.Hello, g); err != nil {
		return errors.Join(err, c.Close())
	}
	if begins != "" {
		fmt.Fprintln(out, begins)
	}
	lost := false
	send := func(line []byte) error {
		a, err := c.Ask(string(line))
		if lost = err != nil; lost {
			return o.after(c, err)
		}
		return told(a, out)
	}
	err := play.Lines("stdin", text, send)
	if !lost {
		err = errors.Join(err, send(nil))
	}
	if lost { // and hung up
		return err
	}
	return errors.Join(err, c.Close())
}

func told(a link.Answer, out io.Writer) error {
	if a.Text != "" {
		fmt.Fprintln(out, a.Text)
	}
	if a.Error != "" {
		return errors.New(a.Error)
	}
	return nil
}

func (o options) same(h link.Hello, g game) error {
	what := ""
	switch {
	case h.Game != g.mark:
		what = "the game’s code has changed since this window opened"
	case h.Look != g.look:
		what = "something in assets/look has changed since this window opened"
	case o.fast && !h.Fast:
		what = "this window is already open without -fast"
	default:
		return nil
	}
	return fmt.Errorf("%s, so nothing was played. Close it with {\"close\":true}, then open it again with -window", what)
}

// After looks in the log for a line that nobody answered. It hangs up first, so
// that the window can't still play it.
func (o options) after(c *link.Client, err error) error {
	sent := c.Moves()
	err = errors.Join(err, c.Close())
	if errors.Is(err, link.ErrGone) {
		return fmt.Errorf("%w. The window said: %s", err, o.lastWords())
	}
	if !errors.Is(err, link.ErrLost) {
		return err
	}
	moves, problem := play.Moves(play.Logs, o.log)
	switch {
	case problem != nil:
		return fmt.Errorf("%w, and the log can’t say either: %w", err, problem)
	case len(moves) > sent:
		return fmt.Errorf("%w. The log has the move now: %s\nThe window said: %s", err, strings.Join(moves[sent:], "\n"), o.lastWords())
	}
	return fmt.Errorf("%w. The log has no new move now. The window said: %s", err, o.lastWords())
}

// Shut closes the window, even if something has changed since it opened.
func (o options) shut(out io.Writer) error {
	err := play.Free(play.Logs, o.log)
	_, busy := errors.AsType[*play.Busy](err)
	if err == nil {
		fmt.Fprintln(out, "There’s no window to close.")
	}
	if !busy {
		return err
	}
	c, err := o.reach()
	if err != nil {
		return err
	}
	if err := c.Shut(); err != nil {
		return fmt.Errorf("%w. Its number is %d", err, c.Hello.Program)
	}
	fmt.Fprintln(out, "The window is closed.")
	return c.Close()
}
