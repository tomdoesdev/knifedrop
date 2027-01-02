package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/link"
	"knifedrop/internal/play"
	"knifedrop/session"
)

// A remote is what a window has if kdh opened it. It shows the one run of a
// log, and writes each move there, also those with the mouse. Nothing here
// opens a save. Everything happens on the game's own thread, between two
// drawings.
type remote struct {
	log  *play.Log
	door door
	fast bool
	sleeper

	line    *link.Line // being shown, and answered once it has settled
	reply   link.Answer
	shot    string
	moved   bool     // this command has made a move
	clicks  []string // moves in the window that kdh hasn't heard of
	quiet   float64  // when something last ended
	undrawn float64  // updates since then without a drawing
}

// A door is where typed lines come in.
type door interface {
	Say(link.Status)
	Next() *link.Line
}

// Follow opens the window. It takes its fingerprints before it loads anything,
// so a change after that always shows.
func follow(name string, w int, fast bool) error {
	hello, err := marks(fast)
	if err != nil {
		return err
	}
	l, err := play.Continue(os.DirFS("."), play.Logs, name)
	if err != nil {
		return err
	}
	a, err := furnished(w)
	if err == nil {
		err = a.attach(l, nil, fast)
	}
	if err != nil {
		return errors.Join(err, l.Close())
	}
	s, err := link.Listen(filepath.Join(play.Logs, name), hello)
	if err != nil {
		return errors.Join(err, l.Close())
	}
	a.remote.door = s
	if !fast {
		a.connect()
	}
	window("Knifedrop · "+name, w)
	err = ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{InitUnfocused: true})
	return errors.Join(err, s.Close(l.Close))
}

func marks(fast bool) (h link.Hello, err error) {
	h = link.Hello{Fast: fast, Program: os.Getpid()}
	program, err := os.Executable()
	if err != nil {
		return h, err
	}
	if h.Game, err = link.FileMark(program); err != nil {
		return h, err
	}
	files, err := session.Assets("look")
	if err != nil {
		return h, err
	}
	h.Look, err = link.Mark(files)
	return h, err
}

// Attach shows the run as it is now. A scene can have its own class, so this
// asks the run what it needs, and not the content.
func (a *app) attach(l *play.Log, d door, fast bool) error {
	if v := l.Run().View(); v.Inventory != "" {
		need := engine.Inventory{Class: v.Name, Window: v.Inventory, Containers: v.Containers}
		if err := checkInventories([]engine.Inventory{need}, a.kit.dialogues); err != nil {
			return err
		}
	}
	a.remote = &remote{log: l, door: d, fast: fast}
	a.lone, a.calm = true, fast
	a.queue.line = a.hearLine
	a.run = l.Run()
	a.kit.prepareTable(a.run.View())
	a.refresh()
	if a.view.Combat != nil {
		a.actors()
	}
	return nil
}

// Clicked makes a move from the mouse or the keys.
func (a *app) clicked(c engine.Command) {
	reply, err := a.remote.log.Make(c)
	a.failure = err
	if err == nil {
		a.remote.clicks = append(a.remote.clicks, reply.Text)
		a.show(c, reply.Steps)
	}
}

// Accompany is one update of a window that kdh opened. With -fast, a typed line
// runs the same ticks as always, and only leaves out the drawings in between.
func (a *app) accompany(in input) error {
	r := a.remote
	err := a.pace(in)
	ended := slices.Clone(a.ended)
	for n := 0; n < 600 && r.fast && r.line != nil && a.busy() && err == nil; n++ {
		a.now += frame
		err = a.pace(input{x: nowhere, y: nowhere})
		ended = append(ended, a.ended...)
	}
	a.ended = ended // of the whole update, so that nobody misses one
	a.blind()
	r.door.Say(a.status())
	return err
}

// Limit is how long something may move without anything ending. [Example] It
// counts the game's own time, so that it's the same with -fast.
const limit = 10000.

func (a *app) pace(in input) error {
	err := a.tick(in)
	r := a.remote
	if len(a.ended) > 0 || len(a.running) == 0 {
		r.quiet = a.now
	}
	if r.line != nil && a.now-r.quiet > limit {
		a.cut()
	}
	return err
}

// Cut puts an end to whatever got stuck. The move is in the log, so it counts.
func (a *app) cut() {
	var names []string
	for _, m := range a.running {
		names = append(names, a.describe(m))
	}
	a.skip()
	a.changed, a.since = a.now-fadeTime, a.now-walkTime
	a.finish()
	a.remote.quiet = a.now
	a.remote.fail(fmt.Sprintf("the log has %s, but the window got stuck while it showed the last one. After %.0f seconds this was still moving: %s",
		engine.Count(a.remote.moves(), "move"), limit/1000, strings.Join(names, ", ")))
}

func (a *app) describe(m animation) string {
	if a.view.Combat != nil {
		for i, e := range a.view.Combat.Foes {
			if e.ID == m.who {
				return fmt.Sprintf("%s (%s, %d in the line)", m.kind, e.Name, i+1)
			}
		}
	}
	return m.kind
}

// Blind gives up if nobody can see the window, so that it's never drawn.
func (a *app) blind() {
	r := a.remote
	if r.line == nil || a.busy() {
		r.undrawn = 0
		return
	}
	if r.undrawn++; r.undrawn*frame > limit {
		r.fail("the window can’t draw this. Is it minimised? If it was a move, it’s in the log")
	}
}

func (a *app) status() link.Status {
	s := link.Status{Moves: a.remote.moves()}
	switch {
	case a.remote.line != nil || a.busy():
		s.Waiting = "something is still moving in the window"
	case a.failure != nil:
		s.Waiting, s.Player = "a notice is open in the window", true
	case a.holding():
		s.Waiting, s.Player = "you’re holding something in the window", true
	default:
		s.Ready = true
	}
	return s
}

func (r *remote) moves() int { return len(r.log.Run().Recording().Commands) }

// HearLine gets its chance on each tick, and may not be able to take a line.
// Then it says so and forgets it. Nobody plays a line that's waited here.
func (a *app) hearLine(ready bool) {
	r := a.remote
	l := r.door.Next()
	switch {
	case l == nil:
	case l.Close:
		a.err = ebiten.Termination
	case !ready || r.line != nil:
		l.NotNow()
	case l.There():
		a.settled = false // until this is on the screen
		r.line, r.quiet = l, a.now
		a.doze()
		text, err := a.playLine(l)
		r.reply = link.Answer{Text: text}
		if err != nil {
			r.reply.Error = err.Error()
		}
	}
}

// PlayLine does what the line says, and shows it if it's a move.
func (a *app) playLine(l *link.Line) (string, error) {
	r := a.remote
	if err := r.still(l); err != nil {
		return "", err
	}
	if l.Text == "" {
		return r.where(), nil
	}
	if err := r.allows([]byte(l.Text)); err != nil || r.shot != "" {
		return "", err
	}
	reply, err := r.log.Line([]byte(l.Text))
	if err == nil && reply.Moved() {
		r.moved = true
		a.show(reply.Command, reply.Steps)
	}
	return reply.Text, err
}

// Still checks that the file is what this window has shown, once for each
// command.
func (r *remote) still(l *link.Line) error {
	if !l.First {
		return nil
	}
	r.clicks, r.moved = nil, false
	if !r.log.Current() {
		return errors.New("the file of this log has changed or is gone, so nothing was played. Close this window first: {\"close\":true}")
	}
	return nil
}

func (r *remote) where() string {
	text := r.log.Position()
	if len(r.clicks) > 0 {
		text = "Somebody has played in the window since:\n" + strings.Join(r.clicks, "\n") + "\n" + text
		r.clicks = nil
	}
	return text
}

// Between stops a command if somebody has played since its last line. Whatever
// it says next was meant for another moment, and so is a picture.
func (r *remote) between() error {
	did := strings.Join(r.clicks, "\n")
	r.clicks = nil
	return fmt.Errorf("somebody has played in the window since your last line, so this one wasn’t played. They did this:\n%s", did)
}

// Allows is what a window checks before it plays a line.
func (r *remote) allows(text []byte) error {
	w, err := play.Read(text)
	switch {
	case len(r.clicks) > 0:
		return r.between()
	case err != nil:
		return err
	case w.Close:
		return errors.New(`{"close":true} goes alone, in its own command`)
	case w.Move && !w.At && !r.moved:
		return fmt.Errorf(`the first move to a window needs the number of the decision. Add "at":%d if that’s what you’ve seen`, r.log.Run().View().Number)
	}
	r.shot = w.Shot
	return nil
}

// Shown answers the line, now that the picture of it is on the screen.
func (a *app) shown(screen *ebiten.Image) {
	r := a.remote
	r.undrawn = 0
	if r.line == nil || !a.settled {
		return
	}
	if r.shot != "" {
		a.photograph(screen)
	}
	r.answer()
}

// Photograph saves the window as it is. If someone is in the wrong place, the
// picture has to show it.
func (a *app) photograph(screen *ebiten.Image) {
	r := a.remote
	path, err := keepPicture(r.log.Folder(), r.shot, screen)
	if err != nil {
		r.reply.Error = fmt.Sprintf("the picture can’t be saved: %v", err)
		return
	}
	r.reply.Text = fmt.Sprintf("Picture of decision %d%s: %s", a.view.Number, pick(a.panel == "", "", ", with "+panelNames[a.panel]+" open"), path)
}

var panelNames = map[string]string{
	"menu": "the menu", "deck": "the deck", "dice": "your dice", "gear": "the inventory", "redraw": "the cards to redraw",
	"forgetting": "the cards to forget", "loan": "the dice to borrow", "below": "the card below",
}

func (r *remote) answer() {
	if r.line != nil {
		r.line.Answer(r.reply)
	}
	r.line, r.reply, r.shot = nil, link.Answer{}, ""
}

func (r *remote) fail(why string) {
	r.reply.Error = why
	r.answer()
}
