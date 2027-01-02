package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/link"
	"knifedrop/internal/play"
	"knifedrop/look"
)

// A followed game is a window without the window. Kdh talks to it through a
// real socket, and the test runs its ticks.
type followed struct {
	*app
	t      *testing.T
	server *link.Server
	dir    string
	kinds  []string // what has ended
}

func followGame(t *testing.T, lua string, fast bool) *followed {
	t.Helper()
	// The usual place for a test's files can be too long for a socket.
	dir, err := os.MkdirTemp("/tmp", "kdh")
	check.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	a := sandboxGame(t)
	a.pixelWidth, a.slot, a.content = wide, profile{}, nil // it has neither
	l, err := play.Create(os.DirFS("../.."), dir, "try", play.Setup{Pack: "test", Seed: 7, Lua: lua})
	check.NoError(t, err)
	s, err := link.Listen(filepath.Join(dir, "try"), link.Hello{})
	check.NoError(t, err)
	t.Cleanup(func() { _ = s.Close(l.Close) })
	check.NoError(t, a.attach(l, s, fast))
	return &followed{app: a, t: t, server: s, dir: dir}
}

// Frame is one tick and its drawing.
func (f *followed) frame(in input) {
	f.t.Helper()
	f.ticks(f.t, 1, in)
	for _, m := range f.ended {
		f.kinds = append(f.kinds, m.kind)
	}
	f.drawn()
	f.shown(nil)
}

func (f *followed) connect() *link.Client {
	f.t.Helper()
	c, err := link.Dial(filepath.Join(f.dir, "try"), time.Second, nil)
	check.NoError(f.t, err)
	f.t.Cleanup(func() { _ = c.Close() })
	return c
}

// Ask runs the game until kdh has its answer. During it can do things on the
// way, and it gets the number of the tick.
func (f *followed) ask(c *link.Client, line string, during func(n int)) link.Answer {
	f.t.Helper()
	type result struct {
		link.Answer
		error
	}
	got := make(chan result, 1)
	go func() { a, err := c.Ask(line); got <- result{a, err} }()
	for n := 0; ; n++ {
		select {
		case r := <-got:
			check.NoError(f.t, r.error)
			return r.Answer
		case <-time.After(200 * time.Microsecond):
		}
		check.FatalIf(f.t, n > 20000, "%s: no answer. %+v, and moving: %v", line, f.status(), f.running)
		if during != nil {
			during(n)
		}
		f.frame(input{})
	}
}

func (f *followed) must(c *link.Client, line string) string {
	f.t.Helper()
	a := f.ask(c, line, nil)
	check.ErrorIf(f.t, a.Error != "", "%s: %s", line, a.Error)
	return a.Text
}

func (f *followed) refuses(c *link.Client, line, why string) {
	f.t.Helper()
	before := f.remote.moves()
	a := f.ask(c, line, nil)
	check.ErrorIf(f.t, !strings.Contains(a.Error, why), "%s: %+v", line, a)
	check.ErrorIf(f.t, f.remote.moves() != before, "%s was played", line)
}

const brawlScene = `{enemies={{id="warrior"},{id="bow"}},hand={"jab","guard","haymaker"},faces={6,5,1,2}}`

func TestTypedLines(t *testing.T) {
	f := followGame(t, brawlScene, false)
	c := f.connect()
	check.ErrorIf(t, !strings.Contains(f.must(c, ""), "-- Decision 1: fight"), "no position")
	f.refuses(c, `{"end":true}`, `Add "at":1`)
	f.refuses(c, `{"close":true}`, "goes alone")
	f.refuses(c, `{"at":9,"end":true}`, "decision")
	f.refuses(c, `{"play":"nobody","at":1}`, "")
	check.ErrorIf(t, !strings.Contains(f.must(c, `{"look":"choices"}`), `{"at":1`), "no choices")
	text := f.must(c, `{"at":1,"play":"jab","on":1}`)
	check.ErrorIf(t, !strings.Contains(text, "Play Jab"), "%q", text)
	check.ErrorIf(t, f.busy() || f.view.Number != 2 || !slices.Contains(f.kinds, "step hit"), "it didn’t show it: %v", f.kinds)
	f.must(c, `{"end":true}`)
	check.ErrorIf(t, !f.remote.log.Current() || f.remote.moves() != 2, "%d moves", f.remote.moves())
}

// Whoever makes the moves, and however it's shown, the log is the same and so
// is everything that ends.
func TestEveryWayGivesTheSameRun(t *testing.T) {
	scene := `{deck={"nuke","guard","jab","haymaker"},` + strong + `}`
	slow, fast, hand := followGame(t, scene, false), followGame(t, scene, true), followGame(t, scene, false)
	a, b, luck := slow.connect(), fast.connect(), rand.New(rand.NewPCG(3, 3))
	for range 30 {
		if slow.run.Finished() {
			break
		}
		move := slow.choices[luck.IntN(len(slow.choices))]
		x, y := slow.must(a, play.Exact(move)), fast.must(b, play.Exact(move))
		check.ErrorIf(t, x != y, "%q and %q", x, y)
		hand.still(t)
		hand.commit(move)
		hand.settle(t)
	}
	check.ErrorIf(t, !slices.Equal(slow.kinds, fast.kinds), "with -fast, other things ended:\n%v\n%v", slow.kinds, fast.kinds)
	texts := map[string]bool{}
	for _, f := range []*followed{slow, fast, hand} {
		text, err := os.ReadFile(filepath.Join(f.dir, "try.jsonl"))
		check.NoError(t, err)
		texts[string(text)] = true
	}
	check.ErrorIf(t, len(texts) != 1, "%d different logs", len(texts))
}

// A move in between stops the rest, also if the next line is a picture. The
// first line of the next command is fine.
func TestPlayingInBetween(t *testing.T) {
	for _, line := range []string{`{"end":true}`, `{"shot":"x"}`, `{"look":"hand"}`} {
		f := followGame(t, brawlScene, true)
		c := f.connect()
		f.must(c, `{"at":1,"play":"jab","on":1}`)
		f.commit(f.picked(t, "end"))
		f.settle(t)
		f.refuses(c, line, "somebody has played in the window since your last line")
		check.NoError(t, c.Close())
		f.commit(f.picked(t, "end"))
		f.settle(t)
		c = f.connect()
		f.must(c, fmt.Sprintf(`{"at":%d,"end":true}`, f.view.Number))
		f.commit(f.picked(t, "end"))
		f.settle(t)
		check.ErrorIf(t, !strings.Contains(f.must(c, ""), "Somebody has played"), "kdh never heard of it")
	}
}

// You pick something up right after the window said that it's ready.
func TestPickedUpBeforeTheLine(t *testing.T) {
	f := followGame(t, brawlScene, true)
	c, held, moves := f.connect(), 0, 0
	a := f.ask(c, `{"at":1,"end":true}`, func(int) {
		// Before every tick until then, the last thing kdh heard was "ready".
		if held < 40 {
			held++
			f.held = zone{kind: "die", id: 1}
			moves = f.remote.moves()
			return
		}
		f.held = zone{}
	})
	check.ErrorIf(t, a.Error != "" || held < 40 || moves != 0 || f.remote.moves() != 1, "%+v, %d", a, moves)
}

// Kdh stops while it waits. The line that it had is never played.
func TestStoppedWhileWaiting(t *testing.T) {
	f := followGame(t, brawlScene, false)
	f.commit(f.picked(t, "end"))
	c, done := f.connect(), make(chan error, 1)
	go func() { _, err := c.Ask(`{"at":2,"end":true}`); done <- err }()
	for range 10 {
		f.frame(input{})
		time.Sleep(3 * time.Millisecond)
	}
	check.ErrorIf(t, !f.busy(), "nothing to wait for")
	check.NoError(t, c.Close())
	check.ErrorIf(t, <-done == nil, "it has an answer")
	f.settle(t)
	for range 20 {
		f.frame(input{})
		time.Sleep(time.Millisecond)
	}
	check.ErrorIf(t, f.remote.moves() != 1, "%d moves", f.remote.moves())
}

// Something gets stuck. The line says what, its move counts, and the next line
// works.
func TestStuckAnimation(t *testing.T) {
	for _, fast := range []bool{false, true} {
		f := followGame(t, brawlScene, fast)
		c, foe := f.connect(), f.people[f.view.Combat.Foes[0].ID]
		foe.puppet.Moves.Clips["hurt"] = endless(foe.puppet.Moves.Clips["hurt"])
		a := f.ask(c, `{"at":1,"play":"jab","on":1}`, nil)
		check.ErrorIf(t, !strings.Contains(a.Error, "still moving: clip hurt (") || !strings.Contains(a.Error, "the log has 1 move"), "%+v", a)
		check.ErrorIf(t, f.now < limit || f.now > 2*limit, "gave up after %.0f", f.now)
		f.must(c, `{"play":"guard"}`)
	}
}

func endless(c look.Clip) look.Clip {
	c = slices.Clone(c)
	c[len(c)-1].Takes = 1e9
	return c
}

// Nobody draws the window, so nobody has seen the move.
func TestWindowThatCannotDraw(t *testing.T) {
	f := followGame(t, brawlScene, true)
	c, got := f.connect(), make(chan link.Answer, 1)
	go func() { a, _ := c.Ask(`{"at":1,"end":true}`); got <- a }()
	for n := 0; n < 5000; n++ {
		f.ticks(t, 1)
		select {
		case a := <-got:
			check.ErrorIf(t, !strings.Contains(a.Error, "minimised") || f.remote.moves() != 1, "%+v", a)
			return
		case <-time.After(100 * time.Microsecond):
		}
	}
	t.Fatal("it never gave up")
}

func TestLogChangedUnderTheWindow(t *testing.T) {
	f := followGame(t, brawlScene, true)
	path := filepath.Join(f.dir, "try.jsonl")
	good, err := os.ReadFile(path)
	check.NoError(t, err)
	for _, change := range []func() error{
		func() error { return os.WriteFile(path, append(good, good...), 0o600) },
		func() error { return os.Remove(path) },
	} {
		check.NoError(t, change())
		c := f.connect()
		f.refuses(c, `{"at":1,"end":true}`, "has changed or is gone")
		check.NoError(t, c.Close())
	}
	check.NoError(t, os.WriteFile(path, good, 0o600))
	f.must(f.connect(), `{"at":1,"end":true}`)
}

// A move that can't be saved never happened. The notice goes away by hand.
func TestMoveThatCannotBeSaved(t *testing.T) {
	f := followGame(t, brawlScene, false)
	f.settle(t)
	check.NoError(t, os.Remove(filepath.Join(f.dir, "try.jsonl")))
	before := f.view
	f.commit(f.picked(t, "end"))
	check.ErrorIf(t, f.failure == nil || f.remote.moves() != 0 || f.view.Number != before.Number, "it was played")
	check.ErrorIf(t, f.status().Ready || !f.status().Player, "%+v", f.status())
	f.frame(input{keys: []ebiten.Key{ebiten.KeyEnter}})
	check.ErrorIf(t, f.failure != nil, "the notice stays")
}

func TestCloseNeedsNothing(t *testing.T) {
	f := followGame(t, brawlScene, false)
	check.NoError(t, os.Remove(filepath.Join(f.dir, "try.jsonl")))
	f.held = zone{kind: "die", id: 1}
	c, done := f.connect(), make(chan error, 1)
	go func() { done <- c.Shut() }()
	for f.err == nil {
		f.queue.frames = []input{{}}
		_ = f.Update()
	}
	check.ErrorIf(t, f.err != ebiten.Termination, "%v", f.err)
	check.NoError(t, f.server.Close(f.remote.log.Close))
	check.NoError(t, <-done)
	check.NoError(t, play.Free(f.dir, "try"))
}

// Tidying goes on in an open inventory. Any other move closes it.
func TestTypedMovesAndPanels(t *testing.T) {
	a, slotted, _, _ := bagGame(t)
	a.still(t)
	a.openPanel("gear")
	i := slices.IndexFunc(a.run.Choices(), func(c engine.Command) bool { return c.Action == "unequip" && c.Source == slotted })
	if i < 0 {
		a.movesOf(slotted)
	}
	for _, c := range a.movesOf(slotted) {
		if c.Action == "unequip" {
			a.moved(t, c)
			break
		}
	}
	check.ErrorIf(t, a.panel != "gear", "the inventory closed")
	a.openPanel("deck")
	a.moved(t, a.choices[0])
	check.ErrorIf(t, a.panel == "deck", "the deck stayed open")
}

// The pointer counts only while you use the window.
func TestSleeper(t *testing.T) {
	f := followGame(t, brawlScene, false)
	at := func(x float64) input { return input{x: x, y: 5} }
	press, release := at(50), at(50)
	press.pressed, release.released = true, true
	sees := func(in input, focused, want bool, why string) {
		t.Helper()
		got := f.noticed(in, focused)
		check.ErrorIf(t, (got.x == in.x) != want || !want && (got.pressed || got.released), "%s: %+v", why, got)
	}
	sees(at(1), false, false, "another program is in front")
	sees(at(50), false, false, "another program is in front")
	sees(press, true, false, "this click only brings it forward")
	sees(at(50), true, false, "still down")
	sees(release, true, false, "the end of that click")
	sees(press, true, true, "the second click counts")
	sees(release, true, true, "the second click counts")
	sees(at(50), false, false, "another program is in front")
	for range 10 {
		sees(at(50), true, false, "nobody has moved it")
	}
	sees(at(60), true, true, "moved")

	// A typed line puts it to sleep, and only lets you skip.
	f.remote.line = &link.Line{}
	f.until = f.now + 100
	keys := at(60)
	keys.keys = []ebiten.Key{ebiten.KeyE, ebiten.KeySpace}
	sees(at(60), true, false, "a line is being shown")
	got := f.noticed(keys, true)
	check.ErrorIf(t, !slices.Equal(got.keys, []ebiten.Key{ebiten.KeySpace}), "%v", got.keys)
	f.until = 0
	check.ErrorIf(t, len(f.noticed(keys, true).keys) != 0, "nothing to skip")
	f.remote.line = nil
	sees(at(60), true, false, "nobody has moved it")
	sees(at(70), true, true, "moved")
}

// A line that's done in one update puts the pointer to sleep too. Otherwise
// the card under it would be up in the next picture.
func TestPointerSleepsAfterEachLine(t *testing.T) {
	for _, fast := range []bool{false, true} {
		for _, line := range []string{`{"look":"hand"}`, `{"at":1,"play":"jab","on":1}`} {
			f := followGame(t, brawlScene, fast)
			c := f.connect()
			f.rest(handCenter)
			check.FatalIf(t, f.fan.top == 0, "the pointer isn’t on a card")
			f.must(c, line)
			f.rest(handCenter)
			check.ErrorIf(t, f.fan.top != 0 || f.busy(), "fast %t, %s: a card is up", fast, line)
			f.rest(handCenter + 20)
			check.ErrorIf(t, f.remote.asleep, "moving it doesn’t wake it")
		}
	}
}

// Rest keeps the pointer on the hand for a second.
func (f *followed) rest(x float64) {
	for range 60 {
		f.frame(f.noticed(input{x: x, y: 900}, true))
	}
}

// Somebody presses the button, goes to another program and lets go there.
func TestPressThatEndsElsewhere(t *testing.T) {
	f := followGame(t, brawlScene, false)
	f.settle(t)
	f.down, f.held = true, zone{kind: "die", id: 1}
	f.carry = bagHand{id: 1, fresh: true}
	f.noticed(input{released: true}, false)
	check.ErrorIf(t, f.holding(), "still holding")
	f.carry = bagHand{id: 1}
	f.noticed(input{}, false)
	check.ErrorIf(t, f.carry.id != 1, "it put back an item picked up with a click")

	got := f.noticed(input{keys: []ebiten.Key{binding.MouseRight, ebiten.KeyE, binding.MouseMiddle}}, false)
	check.ErrorIf(t, !slices.Equal(got.keys, []ebiten.Key{ebiten.KeyE}), "%v", got.keys)
}

// Without a typed line, nobody is waiting, so nothing is cut off.
func TestOnlyCutsForALine(t *testing.T) {
	f := followGame(t, brawlScene, false)
	f.settle(t)
	f.aim.card = f.view.Combat.Hand[0].ID
	foe := f.people[f.view.Combat.Foes[0].ID]
	foe.puppet.Moves.Clips["hurt"] = endless(foe.puppet.Moves.Clips["hurt"])
	foe.play("hurt", f.now)
	for end := f.now + 2*limit; f.now < end; {
		f.frame(input{})
	}
	check.ErrorIf(t, !f.busy() || f.aim.card == 0, "it threw away what was picked")
}

// Wherever the pointer rests, the hand comes to rest too.
func TestHandComesToRest(t *testing.T) {
	a := sandboxGame(t)
	a.view.Combat = &engine.Combat{}
	for count := 1; count <= 8; count++ {
		a.view.Combat.Hand = append(a.view.Combat.Hand, engine.Card{ID: engine.ID(count)})
		restless := 0
		for i := range 122 * 34 {
			restless += a.fidgets(380+float64(i%122)*10, 740+float64(i/122)*10)
		}
		check.ErrorIf(t, restless != 0, "%d cards: %d places", count, restless)
	}
}

func (a *app) fidgets(x, y float64) int {
	a.fan, a.in = handFan{}, input{x: x, y: y}
	for range 60 {
		a.now += frame
		a.easeHand()
	}
	return pick(a.fan.moving, 1, 0)
}
