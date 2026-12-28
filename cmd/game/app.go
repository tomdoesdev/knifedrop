package main

import (
	"errors"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// app is the game. The rules live in the session, and everything here is about showing them.
type app struct {
	catalog *sim.Catalog // shared by the menus, runs and animation planner in this game
	kit     *kit
	dir     string
	seed    uint64
	session *session.Session

	view player.View  // what's on the screen
	next *player.View // how things really stand, while the screen catches up

	now, dt  float64 // milliseconds
	w, h     float64 // render target, in pixels
	maxWidth int     // zero follows the display
	painted  painting
	paths    pathLayer
	script   *script
	in       input
	ptr      pointer
	shift    float64 // how far down whatever's being drawn has moved
	prefs    prefs

	scene  string // "title", "who", "doors", or "run"
	saved  bool   // there's a run to carry on with
	over   string // something open on top of it
	opened float64
	quit   bool
	fade   *fade
	choice headless.Choice

	prisoners []*prisoner // everyone you could be, while you're choosing
	escape    escape

	theatre
	picking
	intermission
	logbook
	hearing
	testMenu
}

func newApp(catalog *sim.Catalog, k *kit, dir string, seed uint64) *app {
	return &app{catalog: catalog, kit: k, dir: dir, seed: seed, prefs: readPrefs(dir), scene: "title", saved: session.CanContinue(dir)}
}

func (a *app) replay(name string) error {
	if name == "" {
		// A replay goes straight to its first scene. Don't decode the
		// title and cell pictures in competition with the first hand.
		a.soonAt("title")
		return nil
	}
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	s, wrong := session.Replay(a.catalog, a.dir, name, file)
	if err := file.Close(); err != nil {
		return err
	}
	if wrong != nil {
		return wrong // you couldn't do anything with it. The terminal shows how things stood
	}
	a.enter(s)
	return nil
}

// enter swaps to another run.
func (a *app) enter(s *session.Session) {
	if err := a.close(); err != nil {
		log.Printf("The recording of your last run might not be complete: %v", err)
	}
	a.kit.leaveEntrance()
	a.session, a.scene, a.over = s, "run", ""
	a.theatre = theatre{}
	a.picking, a.intermission = picking{}, intermission{}
	a.view, a.next = s.View(), nil
	a.soon(a.view)
	a.setTheStage()
	a.tell(s.Opening)
}

func (a *app) close() error {
	if a.session == nil {
		return nil
	}
	return a.session.Close()
}

// wakeAt goes to a screen that isn't part of a run.
func (a *app) wakeAt(scene string) {
	if a.scene == "run" {
		a.kit.forget("halls/")
		a.kit.forget("stops/")
	}
	a.scene, a.over, a.escape = scene, "", escape{}
	a.soonAt(scene)
	if scene == "who" {
		a.lockUp()
	}
	a.saved = session.CanContinue(a.dir)
}

// begin starts a new run.
func (a *app) begin() {
	a.startRun(session.Start(a.catalog, a.dir, a.seed, a.choice))
}

// Only a successful start consumes a seed, including in the test menu.
func (a *app) startRun(s *session.Session, err error) {
	if err != nil {
		a.complain(err)
		return
	}
	a.seed = a.seed*31 + 7 // so the next one's different
	a.enter(s)
}

func (a *app) carryOn() {
	s, err := session.Continue(a.catalog, a.dir)
	if err == nil {
		a.enter(s)
		return
	}
	a.complain(err)
	if aside, moved := session.SetAside(a.dir); moved == nil {
		log.Printf("Your last run can't be carried on, so it's been kept in %s", aside)
	}
	a.saved = session.CanContinue(a.dir)
}

// do sends a command, and starts playing back what came of it.
func (a *app) do(c sim.Command) {
	a.hurry()
	a.ptr.quiet = true
	events, ok := a.send(c)
	if !ok {
		return
	}
	if name := ordered[c.Kind]; name != "" {
		a.hear(name)
	}
	a.timeline = a.planEvents(events)
}

// send does something in the rules, which finish straight away. It's false if it wasn't
// allowed.
func (a *app) send(c sim.Command) ([]sim.Event, bool) {
	events, err := a.session.Do(c)
	a.letGo()
	if err != nil {
		a.complain(err)
	}
	if err != nil && !errors.Is(err, session.ErrUnsaved) {
		return nil, false
	}
	v := a.session.View()
	a.next = &v
	a.soon(v)
	return events, true
}

// arrive is when the screen has caught up.
func (a *app) arrive() {
	if a.next == nil {
		return
	}
	old, was := a.view, a.where()
	a.view, a.next = *a.next, nil
	if moved(old.Row, a.view.Row) {
		a.left = false // or you'd walk straight past what's here
	} else if a.where() == was {
		a.stayed(old, was)
		return
	}
	now := a.view
	a.view = old // it stays until it's dark
	a.turn(func() {
		a.view = now
		a.intermission = intermission{since: a.now}
		a.people, a.camera, a.remains, a.flares = nil, camera{}, nil, nil
		a.setTheStage()
		if a.walking() {
			a.hear("steps")
		}
		a.offerImbue(old)
	})
}

// moved is whether you've reached another stop on the map.
func moved(old, now *player.Row) bool {
	return old != nil && now != nil && (old.Map.From != now.Map.From || old.Level != now.Level)
}

// stayed is for when it's the same screen, with something different on it.
func (a *app) stayed(old player.View, where string) {
	switch where {
	case string(sim.Placing):
		a.beginSlide(old.Row)
	case string(sim.Choosing):
		a.since = a.now
	}
	a.setTheStage()
	a.offerImbue(old)
}

// where is which screen the run is on.
func (a *app) where() string {
	v := a.view
	switch {
	case v.Ending != "":
		return "end"
	case !v.Between || v.Row == nil:
		return "fight"
	case v.Row.Phase == sim.Walking:
		return fmt.Sprintf("walk %d", v.Row.At)
	case v.Row.Phase == sim.Routing && !a.left && a.staying():
		return "stop"
	}
	return string(v.Row.Phase)
}

// offers is how you'd do something between fights, or nothing if you can't.
func (a *app) offers(kind sim.CommandKind) *player.Choice { return offered(a.view, kind) }

func offered(v player.View, kind sim.CommandKind) *player.Choice {
	return first(v.Choices, func(c player.Choice) bool { return c.Command.Kind == kind })
}

// fade goes dark, changes something, and comes back.
type fade struct {
	since  float64
	change func()
}

const fadeTakes = 190.0

func (a *app) turn(change func()) {
	if a.fade != nil && a.fade.change != nil {
		a.fade.change()
	}
	a.fade = &fade{since: a.now, change: change}
}

func (a *app) fading() {
	switch f := a.fade; {
	case f == nil:
	case f.change != nil && a.now-f.since >= fadeTakes:
		change := f.change
		f.change, f.since = nil, a.now
		change()
	case f.change == nil && a.now-f.since >= fadeTakes:
		a.fade = nil
	}
}

func (a *app) Update() error {
	// Ebitengine may run several updates before drawing. Hold a scripted
	// screenshot on the requested tick, even when a frame takes longer.
	if a.script.capturing() {
		return nil
	}
	a.dt = a.camera.passes(1000 / 60.0 * a.prefs.pace())
	a.now += a.dt
	if a.quit {
		return ebiten.Termination
	}
	in, err := a.read()
	if err != nil {
		return err
	}
	a.in = in
	a.fading()
	playing := a.next != nil || a.escaping() // even on the last tick, the player still sees the old controls
	a.rolling()
	if a.fade == nil || a.fade.change == nil {
		a.press(playing)
	}
	a.move()
	a.goOn()
	a.listen()
	return nil
}

// press keeps global shortcuts available while playback owns the game controls.
func (a *app) press(playing bool) {
	if a.in.cancel || a.pressed(ebiten.KeyEscape) {
		a.back()
		return
	}
	if a.pressed(ebiten.KeyF) && a.over != "test" { // you could be typing there
		a.prefs.Full = !a.prefs.Full
		a.keepPrefs()
		ebiten.SetFullscreen(a.prefs.Full)
	}
	if playing {
		a.playbackInput()
		return
	}
	if a.wantsTests() {
		a.toggleTests()
		return
	}
	a.point()
	a.turnLog()
	if a.next == nil {
		a.keys()
	}
}

// back closes whatever's open, or puts down what you're holding.
func (a *app) back() {
	switch {
	case a.escaping():
		a.leaveCell()
	case a.over == "grant":
		a.over = ""
		a.letGo()
	case a.over != "":
		a.over = ""
	case a.holding():
		a.letGo()
	case a.scene == "run":
		a.over = "menu"
	}
}

// Layout uses native pixels unless a lower rendering budget was requested.
// Ebitengine reports the pointer in this same space, including in fullscreen.
func (a *app) Layout(w, h int) (int, int) {
	if a.script != nil {
		return a.resolution(a.script.w, a.script.h)
	}
	dots := ebiten.Monitor().DeviceScaleFactor()
	return a.resolution(float64(w)*dots, float64(h)*dots)
}

// Keep the aspect ratio and avoid upscaling small windows.
func (a *app) resolution(w, h float64) (int, int) {
	if a.maxWidth > 0 && w > float64(a.maxWidth) {
		h = max(1, math.Round(h*float64(a.maxWidth)/w))
		w = float64(a.maxWidth)
	}
	a.w, a.h = w, h
	return int(w), int(h)
}

// fit is how big the picture is in the window, and how far from the left and top.
func (a *app) fit() (scale, x, y float64) {
	scale = min(a.w/wide, a.h/high)
	return scale, math.Floor((a.w - wide*scale) / 2), math.Floor((a.h - high*scale) / 2)
}

// painting is what was drawn last, and when.
type painting struct {
	screen *ebiten.Image
	now    float64
}

// Draw leaves the screen as it was if nothing's moved since the last time. A fast screen asks more
// often than things move. The engine doesn't clear it, because window tells it not to.
func (a *app) Draw(screen *ebiten.Image) {
	latest := painting{screen, a.now}
	if a.painted == latest {
		return
	}
	a.painted = latest
	a.ptr.last = a.ptr.last[:0]
	// A slow machine may run several updates before presenting. Give
	// background uploads a single budget for the whole frame. Decode
	// during the door fade, but reuse the doors' texture space for the map.
	if a.scene != "doors" || a.fade == nil || a.fade.change == nil {
		a.kit.hangSome()
	}
	k, x, y := a.fit()
	screen.Fill(ink)
	inside := image.Rect(int(x), 0, int(x+wide*k), int(a.h)) // so nothing's drawn past the sides
	on := screen.SubImage(inside).(*ebiten.Image)
	a.paint(pen{on: on, alpha: 1, kit: a.kit}.to(x, y).sized(k))
	a.paths.tidy()
	a.kit.cards.tidy()
	a.kit.edged.tidy()
	a.snap(on)
}

// snap takes the picture that a script asked for.
func (a *app) snap(screen *ebiten.Image) {
	if !a.script.capturing() {
		return
	}
	if err := savePicture(a.script.shot, screen); err != nil {
		log.Print(err)
	}
	a.script.shot = ""
}

// A screen owns its drawing, per-tick movement and local shortcuts.
// Keep drawing separate from movement so redraws never advance playback.
type screen struct {
	draw       func(*app, pen)
	move, keys func(*app)
}

// Most screens advance through the same button as a mouse click.
func advance(a *app) { a.onEnter("go") }

var runScreens = map[string]screen{
	"end":                {(*app).ending, nil, advance},
	"fight":              {(*app).fight, (*app).moveFight, (*app).fightKeys},
	"stop":               {(*app).stop, func(a *app) { a.walkIn(pick(a.view.Row.Visit != nil, visitorAt, stopAt)) }, advance},
	string(sim.Routing):  {(*app).chart, nil, advance},
	string(sim.Placing):  {(*app).drawStair, (*app).moveStair, (*app).stairKeys},
	string(sim.Choosing): {(*app).reward, nil, advance},
}

// Each step has a different transition name, but they share a screen.
func (a *app) runScreen() screen {
	if s, ok := runScreens[a.where()]; ok {
		return s
	}
	return screen{(*app).walk, func(a *app) { a.walkIn(walkAt) }, advance}
}

// Paint both sides of a fade, but don't submit the dungeon behind
// a fully opaque panel. Updates and animation clocks continue normally.
func (a *app) covered() bool {
	if a.now-a.opened < panelFade || !a.kit.opaque["halls/stone"] {
		return false
	}
	switch a.over {
	case "deck", "loadout", "test":
		return true
	case "map":
		return a.view.Row != nil
	}
	return false
}

func (a *app) paint(p pen) {
	if !a.covered() {
		a.paintScene(p)
	}
	a.overlay(p)
	a.complaint(p)
	a.explain(p)
	a.dark(p)
}

func (a *app) paintScene(p pen) {
	switch a.scene {
	case "title":
		a.title(p)
	case "who":
		a.who(p)
	case "doors":
		a.doors(p)
	default:
		a.runScreen().draw(a, p)
		a.rising(p)
	}
}

func (a *app) dark(p pen) {
	f := a.fade
	if f == nil {
		return
	}
	t := (a.now - f.since) / fadeTakes
	if f.change == nil {
		t = 1 - t
	}
	a.veil(p.faded(t), ink)
}

// complain says why something didn't work.
func (a *app) complain(err error) {
	a.trouble, a.troubled = err.Error(), a.now
	a.hear("no")
}

func (a *app) complaint(p pen) {
	const takes = 3200
	since := a.now - a.troubled
	if a.trouble == "" || since > takes {
		return
	}
	q := p.faded((takes - since) / 400)
	w := min(1200, a.kit.width(label, 28, a.trouble)+80)
	q.notched(wide/2-w/2, 92, w, 58, 12, bone)
	q.fitted(label, 28, wide/2, 121, w-60, ink, middle, a.trouble)
}

func (a *app) path(name string) string { return filepath.Join(a.dir, name) }
