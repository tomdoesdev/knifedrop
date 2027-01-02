package link

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"knifedrop/internal/check"
)

// Window is a server and its folder. A test plays the part of the game.
func window(t *testing.T) (*Server, string) {
	t.Helper()
	// The usual place for a test's files can be too long for a socket.
	dir, err := os.MkdirTemp("/tmp", "kdh")
	check.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	s, err := Listen(dir, Hello{Look: "look", Program: 5})
	check.NoError(t, err)
	t.Cleanup(func() { _ = s.Close(func() error { return nil }) })
	return s, dir
}

func dialled(t *testing.T, dir string) *Client {
	t.Helper()
	c, err := Dial(dir, time.Second, nil)
	check.NoError(t, err)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// Runs is a game that only ever does this on each tick, until the test ends.
func runs(t *testing.T, tick func()) {
	t.Helper()
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			case <-time.After(time.Millisecond):
				tick()
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-stopped })
}

func TestLinesAndAnswers(t *testing.T) {
	s, dir := window(t)
	runs(t, func() {
		s.Say(Status{Ready: true, Moves: 3})
		if l := s.Next(); l != nil {
			l.Answer(Answer{Text: l.Text, Error: map[bool]string{true: "first"}[l.First]})
		}
	})
	c := dialled(t, dir)
	check.ErrorIf(t, c.Hello.Look != "look" || c.Hello.Program != 5, "%+v", c.Hello)
	for i, text := range []string{"a", "b\nc", ""} {
		a, err := c.Ask(text)
		check.ErrorIf(t, err != nil || a.Text != text || (i == 0) != (a.Error == "first"), "%q: %+v, %v", text, a, err)
	}
	check.ErrorIf(t, c.Moves() != 3, "%d moves", c.Moves())
}

// The window can change its mind after it said it's ready. It doesn't keep the
// line, and it's still the first one.
func TestNotNow(t *testing.T) {
	s, dir := window(t)
	refused := 0
	runs(t, func() {
		s.Say(Status{Ready: true})
		switch l := s.Next(); {
		case l != nil && refused < 3:
			refused++
			l.NotNow()
		case l != nil:
			l.Answer(Answer{Text: map[bool]string{true: "first"}[l.First]})
		}
	})
	a, err := dialled(t, dir).Ask("x")
	check.ErrorIf(t, err != nil || a.Text != "first" || refused != 3, "%+v, %v, after %d", a, err, refused)
}

func TestOneCommandAtATime(t *testing.T) {
	_, dir := window(t)
	c := dialled(t, dir)
	_, err := Dial(dir, time.Second, nil)
	check.ErrorIf(t, !errors.Is(err, ErrBusy), "%v", err)
	check.NoError(t, c.Close())
	dialled(t, dir)
}

// A line whose sender has gone isn't played, even if it's all there.
func TestKnowsWhoHungUp(t *testing.T) {
	s, dir := window(t)
	runs(t, func() { s.Say(Status{Ready: true}) })
	c := dialled(t, dir)
	check.NoError(t, c.ready())
	check.NoError(t, c.send(ask{Line: "x"}))
	var l *Line
	for l == nil {
		l = s.Next()
	}
	check.ErrorIf(t, !l.There(), "still connected")
	check.NoError(t, c.Close())
	check.ErrorIf(t, l.There(), "nobody is there")

	c = dialled(t, dir)
	check.NoError(t, c.ready())
	check.NoError(t, c.send(ask{Line: "x"}))
	check.NoError(t, c.Close())
	time.Sleep(50 * time.Millisecond)
	check.ErrorIf(t, s.Next() != nil, "the line is still waiting")
}

// Each way that a window can stop has its own message. Only a line that was
// sent can have been played.
func TestWindowStops(t *testing.T) {
	quick := limits{150 * time.Millisecond, 100 * time.Millisecond}
	s, dir := window(t)
	c := dialled(t, dir)
	c.limits = quick
	_, err := c.Ask("x")
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "has stopped, so the line wasn’t played"), "%v", err)

	s.Say(Status{Ready: true})
	_, err = c.Ask("x")
	check.ErrorIf(t, !errors.Is(err, ErrLost), "%v", err)
	check.NoError(t, c.Close())

	// What it said before somebody connected doesn't count.
	c = dialled(t, dir)
	c.limits = quick
	_, err = c.Ask("x")
	check.ErrorIf(t, err == nil || errors.Is(err, ErrLost), "%v", err)
	check.NoError(t, c.Close())

	c = dialled(t, dir)
	go func() { time.Sleep(50 * time.Millisecond); _ = s.Close(func() error { return nil }) }()
	_, err = c.Ask("x")
	check.ErrorIf(t, err == nil || errors.Is(err, ErrLost), "%v", err)
}

func TestWaitsOnlySoLongForThePlayer(t *testing.T) {
	s, dir := window(t)
	start := time.Now()
	runs(t, func() {
		if time.Since(start) < 300*time.Millisecond {
			s.Say(Status{Waiting: "something moves"})
			return
		}
		s.Say(Status{Waiting: "you hold something", Player: true})
	})
	c := dialled(t, dir)
	c.limits = limits{3 * time.Second, 200 * time.Millisecond}
	_, err := c.Ask("x")
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "you hold something"), "%v", err)
	check.ErrorIf(t, time.Since(start) < 400*time.Millisecond, "gave up after %s", time.Since(start))
}

// Whoever hears that the window has closed finds the log free.
func TestShut(t *testing.T) {
	s, dir := window(t)
	var free atomic.Bool
	go func() {
		for {
			if l := s.Next(); l != nil && l.Close {
				_ = s.Close(func() error { free.Store(true); return nil })
				return
			}
		}
	}()
	check.NoError(t, dialled(t, dir).Shut())
	check.ErrorIf(t, !free.Load(), "the log is still locked")
	_, err := os.Lstat(filepath.Join(dir, "window.sock"))
	check.ErrorIf(t, err == nil, "the socket is still there")
}

// A crash leaves the socket behind. Nobody answers it, and the next window
// takes its place.
func TestOldSocket(t *testing.T) {
	_, dir := window(t)
	old := filepath.Join(dir, "old")
	check.NoError(t, Private(old))
	l, err := net.Listen("unix", filepath.Join(old, "window.sock"))
	check.NoError(t, err)
	l.(*net.UnixListener).SetUnlinkOnClose(false)
	check.NoError(t, l.Close())
	_, err = Dial(old, 50*time.Millisecond, nil)
	check.ErrorIf(t, err == nil, "someone answered")
	s, err := Listen(old, Hello{})
	check.NoError(t, err)
	dialled(t, old)
	check.NoError(t, s.Close(func() error { return nil }))
}

// A frozen window still has a socket, and the system connects to it.
func TestFrozenWindow(t *testing.T) {
	_, dir := window(t)
	frozen := filepath.Join(dir, "frozen")
	check.NoError(t, Private(frozen))
	l, err := net.Listen("unix", filepath.Join(frozen, "window.sock"))
	check.NoError(t, err)
	start := time.Now()
	_, err = Dial(frozen, 100*time.Millisecond, nil)
	check.ErrorIf(t, err == nil || time.Since(start) > 2*time.Second, "%v after %s", err, time.Since(start))
	check.NoError(t, l.Close())
}

func TestPlaces(t *testing.T) {
	_, err := Place("dist/kdh/" + strings.Repeat("x", 90))
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "8 letters shorter"), "%v", err)
	_, err = Place("dist/kdh/try")
	check.NoError(t, err)
	_, dir := window(t)
	info, err := os.Stat(dir)
	check.ErrorIf(t, err != nil || info.Mode().Perm() != 0o700, "%v", info.Mode())
}

func TestMarks(t *testing.T) {
	marks := map[string]bool{}
	for _, files := range []fstest.MapFS{
		{"a": {Data: []byte("1")}}, {"a": {Data: []byte("2")}}, {"b": {Data: []byte("1")}}, {"a": {Data: []byte("1")}, "b": {}},
	} {
		m, err := Mark(files)
		check.NoError(t, err)
		marks[m] = true
	}
	check.ErrorIf(t, len(marks) != 4, "only %d are different", len(marks))

	plain, err := Mark(fstest.MapFS{"a": {Data: []byte("1")}})
	check.NoError(t, err)
	hidden, err := Mark(fstest.MapFS{"a": {Data: []byte("1")}, ".DS_Store": {Data: []byte("x")}, ".tmp/b": {Data: []byte("x")}})
	check.ErrorIf(t, err != nil || plain != hidden, "hidden files count, %v", err)
}
