package main

import (
	"errors"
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

// ui is shared by scenes and panels. Entrance screens and settings only
// receive this part of the client, so they cannot reach a live run.
type ui struct {
	catalog *sim.Catalog
	kit     *kit
	dir     string
	now, dt float64 // milliseconds
	w, h    float64 // render target in pixels
	in      input
	ptr     pointer
	shift   float64 // how far down the current drawing moved
	prefs   prefs
	fade    *fade
	hearing
	scene  scene
	panels []panel
}

// runUI exposes only the visible frame and the actions shared by dungeon
// screens. Routing, the next frame and recording stay with the application.
type runUI struct {
	ui
	runControls
	view      player.View
	hud       hud
	history   *logbook
	deckIndex int
	travelled float64 // how many steps along your route the dot is
}

type runControls interface {
	do(sim.Command) bool
	busy() bool
	openSettings()
	you() *actor
}

// Only combat draws directly from the moving stage. Other scenes and
// panels need just the player and the visible state of the run.
type playfield struct {
	runUI
	theatre
}

// app connects the window, session and presentation. Each scene owns its
// controls and transient state until the next scene takes the stage.
type app struct {
	playfield
	seed     uint64
	session  *session.Session
	next     *player.View // what the session sees while the screen catches up
	choice   headless.Choice
	maxWidth int
	painted  painting
	script   *script
	quit     bool
	debug    *testMenu
}

func newApp(catalog *sim.Catalog, k *kit, dir string, seed uint64) *app {
	a := &app{seed: seed}
	a.ui = ui{catalog: catalog, kit: k, dir: dir, prefs: readPrefs(dir)}
	a.showScene(a.title())
	return a
}

func (a *app) replay(name string) error {
	if name == "" {
		// A replay goes straight to its first scene. Don't decode the
		// title and cell pictures in competition with the first hand.
		a.soonAt(a.scene)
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

// retireRun also releases the log and developer selection. Card numbers
// and the actions bound to them are local to a single session.
func (a *app) retireRun() {
	if err := a.close(); err != nil {
		log.Printf("The recording of your last run might not be complete: %v", err)
	}
	a.session, a.next, a.debug, a.panels = nil, nil, nil, nil
	// A pending reveal belongs to the old run. Keep a fade already
	// coming back from black, including the one that brought us here.
	if a.fade != nil && a.fade.change != nil {
		a.fade = nil
	}
	a.theatre, a.runUI = theatre{}, runUI{ui: a.ui}
}

// enter swaps to another run.
func (a *app) enter(s *session.Session) {
	a.retireRun()
	a.session, a.runControls = s, a
	a.present(s.Frame())
	a.kit.costsDice(a.view.Adventurer.Dice > 0)
	a.showScene(a.destination(a.view, nil))
	a.soon(a.view)
	a.kit.retire(true)
	a.setTheStage()
	a.tell(s.Opening)
}

func (a *app) close() error {
	if a.session == nil {
		return nil
	}
	return a.session.Close()
}

// wakeAt retires the last run before revealing the entrance. Its
// controls and any interrupted animations must not survive a restart.
func (a *app) wakeAt(s scene) {
	a.retireRun()
	a.showScene(s)
	a.soonAt(a.scene)
	a.kit.retire(true)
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
	a.showScene(a.title())
}

// do sends a command, and starts playing back what came of it.
func (a *app) do(c sim.Command) bool {
	a.hurry()
	a.ptr.quiet = true
	events, ok := a.send(c)
	if !ok {
		return false
	}
	if name := ordered[c.Kind]; name != "" {
		a.hear(name)
	}
	a.timeline = a.planEvents(a.beforeFight(events))
	return true
}

func (a *app) busy() bool { return a.next != nil }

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
	v := a.session.Frame()
	if a.session.Crashed != nil {
		a.complain(a.session.Crashed)
		return nil, false
	}
	a.next = &v
	a.soon(v)
	return events, true
}

// A new frame retires any callbacks into its predecessor, even for two
// consecutive edits in one room. The HUD and log use logical coordinates
// and only depend on this frame, never on a window resize.
func (a *runUI) present(v player.View) {
	a.cover()
	a.view, a.hud, a.deckIndex = v, layoutHUD(v), 0
	if a.history != nil {
		a.history.rows = nil
	}
}

// arrive is when the screen has caught up.
func (a *app) arrive() {
	if a.next == nil {
		return
	}
	now, from := *a.next, a.scene
	a.next = nil
	if moved(a.view.Row, now.Row) {
		from = nil // reaching the same kind of stop still starts a new visit
	}
	to := a.destination(now, from)
	if to == a.scene {
		a.reveal(to, now)
		return
	}
	a.turn(func() { a.reveal(to, now) })
}

// Only the scene knows which animations restart after a change in place.
func (a *app) reveal(to scene, now player.View) {
	old := a.view
	a.present(now)
	if to != a.scene {
		a.showScene(to)
		a.kit.retire(false)
		if room, ok := to.(interface{ arrivedHere() }); ok {
			room.arrivedHere()
		}
		a.people, a.camera, a.remains, a.flares = nil, camera{}, nil, nil
	} else if room, ok := to.(interface{ refresh(*player.Row) }); ok {
		room.refresh(old.Row)
	}
	if old.Adventurer.ID != now.Adventurer.ID {
		a.people = nil // the developer menu can change actors during a fight
	}
	a.setTheStage()
	a.offerImbue(old)
	if len(a.opening) != 0 {
		a.playOpening(now)
	}
}

// moved is whether you've come to another grid, or another stop.
func moved(old, now *player.Row) bool {
	if old == nil || now == nil {
		return false
	}
	return old.Level != now.Level || old.Round != now.Round || now.Visit != nil && old.At != now.At
}

// offers is how you'd do something between fights, or nothing if you can't.
func (a *runUI) offers(kind sim.CommandKind) *player.Choice { return offered(a.view, kind) }

func offered(v player.View, kind sim.CommandKind) *player.Choice {
	return first(v.Choices, func(c player.Choice) bool { return c.Command.Kind == kind })
}

// fade goes dark, changes something, and comes back.
type fade struct {
	since  float64
	change func()
}

const fadeTakes = 190.0

func (a *ui) turn(change func()) {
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
	a.travel()
	a.move()
	a.listen()
	return nil
}

// press keeps global shortcuts available while playback owns the game controls.
func (a *app) press(playing bool) {
	if a.in.cancel || a.pressed(ebiten.KeyEscape) {
		a.back()
		return
	}
	if a.pressed(ebiten.KeyF) && !a.testing() { // you could be typing there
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
	if a.next == nil {
		a.handleKeys()
	}
}

// back closes whatever's open, or puts down what you're holding.
func (a *app) back() {
	switch {
	case a.escaping():
		a.skipEscape()
	case a.top() != nil:
		a.pop()
	case a.holding():
		a.letGo()
	case a.session != nil:
		a.openSettings()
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
func (a *ui) fit() (scale, x, y float64) {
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
	a.cover()
	// A slow machine may run several updates before presenting. Give
	// background uploads a single budget for the whole frame. Decode
	// during the door fade, but reuse the doors' texture space for the grid.
	if _, doors := a.scene.(*doorScene); !doors || a.fade == nil || a.fade.change == nil {
		a.kit.hangSome()
	}
	k, x, y := a.fit()
	screen.Fill(ink)
	inside := image.Rect(int(x), 0, int(x+wide*k), int(a.h)) // so nothing's drawn past the sides
	on := screen.SubImage(inside).(*ebiten.Image)
	a.paint(pen{on: on, alpha: 1, kit: a.kit}.to(x, y).sized(k))
	if !a.busy() && a.fade == nil && len(a.panels) == 0 {
		a.warmDeck()
	}
	a.kit.gallery.tidy(textureBudget)
	a.kit.cards.tidy()
	a.kit.edged.tidy()
	a.kit.plates.tidy()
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

// Overlays can hide an expensive dungeon without stopping its clocks.
func (a *app) paint(p pen) {
	if !a.covered() {
		a.scene.draw(p)
		if a.session != nil {
			a.rising(p)
		}
	}
	a.overlay(p)
	a.complaint(p)
	a.explain(p)
	a.dark(p)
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
	message := a.trouble
	if message == "" || since > takes {
		if a.session == nil || !a.session.Unsaved() {
			return
		}
		message = "Unsaved progress · retry in Settings"
		since = 0
	}
	q := p.faded((takes - since) / 400)
	w := min(1200, a.kit.width(label, 28, message)+80)
	q.notched(wide/2-w/2, 92, w, 58, 12, bone)
	q.fitted(label, 28, wide/2, 121, w-60, ink, middle, message)
}

func (a *ui) path(name string) string { return filepath.Join(a.dir, name) }
