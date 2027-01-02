// Command game is the game with pictures. It draws the engine's view, sends
// commands and plays back the steps that come of them. It works out no rules.
package main

import (
	"flag"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/session"
)

func main() {
	seed := flag.Uint64("seed", rand.Uint64N(1000000), "reproducible first run")
	script := flag.String("script", "", "file of mouse and keyboard input")
	width := flag.Int("width", 1280, "window width in display points")
	dir := flag.String("dir", session.Home(), "where to save")
	audio := flag.Bool("audio", false, "also play audio with scripted controls")
	check := flag.String("verify", "", "replay a checkpoint and compare the full state without starting a game")
	export := flag.String("export", "", "export legacy JSON without recovery history to a new directory")
	probe := flag.String("probe", "", "record frame and memory samples for a scripted run")
	preview := flag.Bool("ui-preview", false, "preview sample dialogues without opening a profile")
	name := flag.String("kdh", "", "kdh uses this to show one of its logs. To open one yourself, use kdh -window")
	fast := flag.Bool("fast", false, "with -kdh, go straight to the end of each animation")
	flag.Parse()
	var err error
	if *name != "" { // before anything opens the real content or a save
		err = follow(*name, *width, *fast)
	} else if *export != "" {
		err = session.Export(*dir, *export)
		if err == nil {
			log.Print("JSON export complete. Earlier recovery decisions stay in the original database. Keep a verified SQLite backup for full recovery.")
		}
	} else {
		err = open(*check, func(c *engine.Content) error {
			return launch(c, *seed, *width, *script, *dir, *probe, *audio, *preview)
		})
	}
	if err != nil {
		log.Fatal(err)
	}
}

// Open loads the real content, to play it or to check a save with it.
func open(check string, play func(*engine.Content) error) error {
	content, err := loadContent()
	if err != nil {
		return err
	}
	if check != "" {
		return verify(content, check)
	}
	return play(content)
}

func loadContent() (*engine.Content, error) {
	files, err := session.Assets("core")
	if err != nil {
		return nil, err
	}
	return engine.Load(files)
}

func launch(content *engine.Content, seed uint64, w int, path, dir, probe string, audio, preview bool) error {
	a, err := furnished(w)
	if err != nil {
		return err
	}
	if err := checkInventories(content.Inventories(), a.kit.dialogues); err != nil {
		return err
	}
	a.content, a.seed = content, seed
	a.loadSession(dir, preview)
	defer func() {
		if err := a.slot.close(); err != nil {
			log.Print(err)
		}
	}()
	if err := a.configure(path, audio); err != nil {
		return err
	}
	window(pick(preview, "Knifedrop · Dialogue preview", "Knifedrop"), w)
	opts := &ebiten.RunGameOptions{InitUnfocused: a.script != nil}
	if probe != "" {
		return a.measure(probe, opts)
	}
	return ebiten.RunGameWithOptions(a, opts)
}

// Furnished has everything that the game draws with, and no run yet.
func furnished(w int) (*app, error) {
	files, err := session.Assets("look")
	if err != nil {
		return nil, err
	}
	k, err := newKit(files)
	if err != nil {
		return nil, err
	}
	k.prepare("halls/title", "stops/lamp", "symbols/damage", "stacks/table", "stacks/chest",
		"stacks/back/event", "stacks/back/treasure", "stacks/back/fight", "stacks/back/elite", "stops/echo", "stops/camp", "halls/won")
	binds, err := binding.Load(files)
	if err != nil {
		return nil, err
	}
	a := &app{}
	a.binds, a.kit, a.pixelWidth = binds, k, w
	return a, nil
}

func window(title string, w int) {
	ebiten.SetWindowTitle(title)
	ebiten.SetWindowSize(w, w*9/16)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(960, 540, -1, -1)
}

// Preview mode never opens a profile, including when a player has a save.
// An interactive launch can show a failed open and offer Reload even
// when the packaged game has no console. Scripts return the error directly.
func (a *app) loadSession(dir string, preview bool) {
	if preview {
		a.layoutDemo = &layoutPreview{}
		a.sample(0)
		return
	}
	slot, err := openProfile(dir, a.content)
	if err != nil {
		a.slot.dir, a.failure = dir, err
		return
	}
	a.slot = slot
	// Continue can skip the table warm-up, so preload the saved scene.
	if run := slot.continuing(); run != nil {
		a.kit.prepareTable(run.View())
	}
}

// Scripts can exercise the same sound path as interactive play. Most
// verification runs keep the mixer off and advance at display speed.
func (a *app) configure(path string, audio bool) error {
	if path != "" {
		if err := a.loadScript(path); err != nil {
			return err
		}
	}
	if a.layoutDemo == nil && (a.script == nil || audio) {
		a.connect()
	}
	return nil
}

// Stop scripted runs on startup failures. Automated input must never
// click through an unexpected recovery prompt.
func (a *app) loadScript(path string) error {
	if a.failure != nil {
		return a.failure
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	a.script = newScript(string(b))
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetVsyncEnabled(false)
	return nil
}

// Only the app has a session. A screen can propose a choice and ask
// what it would do. The stage underneath can only play published steps.
type app struct {
	screens
	failure   error
	retryMove engine.Command
	origin    int
	slot      profile
	content   *engine.Content
	seed      uint64
	run       *engine.Run
	script    *script
	queue     queue
	remote    *remote // only in a window that kdh opened
	movement
	err error
}
type screens struct {
	lone bool // one run from a log, so there's no title and no other run
	screenLayout
	layoutDemo *layoutPreview
	flight     trayFlight
	arrival    dieApproach
	stage
	controls
	binds   binding.Set
	choices []engine.Command
	in      input
	zones   []zone
	boxes   []bagBox
	moves   []engine.Command // for the item in hand
	movesOf func(engine.ID) []engine.Command
	pointerState
	pages     detailPages
	fan       handFan
	aim       selection
	forecasts map[engine.Command]engine.Forecast
	preview   func(engine.Command) (engine.Forecast, error)
}
type stage struct {
	calm   bool // breathing and lamps stand still
	blow   blow
	before *engine.Combat // as it was when this turn began, to see what stayed
	sound
	kit                        *kit
	view                       engine.View
	now, since, changed, until float64
	next                       engine.Forecast // for the end of your turn, see ahead
	people                     map[engine.ID]*actor
	steps                      []engine.Step
	current                    engine.Event
}

type input struct {
	x, y              float64
	pressed, released bool
	scroll            float64
	keys              []ebiten.Key // and the other mouse buttons
}

// Layout receives window dimensions in points. Ask the current monitor
// each time so moving between Retina and standard displays stays sharp.
func (a *app) Layout(w, h int) (int, int) {
	return a.resolution(w, h, ebiten.Monitor().DeviceScaleFactor())
}

// The table, its rooms and the battlefield use the available height up
// to 4:3. A wider window still fits the full width of the stage.
func (a *app) resolution(w, h int, density float64) (int, int) {
	scale := min(float64(w)/wide, float64(h)/high) * density
	a.pixelWidth = max(1, int(math.Round(wide*scale)))
	height := float64(high)
	switch a.view.Decision {
	case engine.Table, engine.Reward, engine.Carve, engine.Visit, engine.Camp, engine.Fight, engine.Pick:
		if scale <= 0 {
			return a.pixelWidth, 1
		}
		height = min(1440., max(high, float64(h)*density/scale))
	}
	return a.pixelWidth, max(1, int(math.Round(height*scale)))
}

// Undo the scale used by Draw so hit zones stay in stage coordinates.
func (a *app) stagePoint(x, y int) (float64, float64) {
	scale := wide / float64(a.pixelWidth)
	return float64(x) * scale, float64(y) * scale
}

const frame = 1000. / 60

func (a *app) Update() error {
	if a.err != nil {
		return a.err
	}
	if a.script.capturing() {
		return nil
	}
	a.now += frame
	in, err := a.read()
	if err != nil {
		return err
	}
	if a.remote != nil {
		return a.accompany(in)
	}
	return a.tick(in)
}

func (a *app) tick(in input) error {
	// A shortcut, a notice or playback can take the frame before the drop.
	// Always end the press, after giving its normal handler a chance to act.
	if in.pressed {
		a.down = true
	}
	if in.released {
		defer a.letGo()
	}
	a.receive(in)
	a.kit.hangSome()
	if a.layoutDemo != nil {
		return a.previewInput()
	}
	if err := a.playInput(); err != nil {
		return err
	}
	a.takeLine()
	a.finish()
	return a.err
}

// Playback gates game commands only. The layout preview has no timeline.
func (a *app) playInput() error {
	defer a.listen()
	a.animate()
	if a.until > a.now && a.asked(binding.Playback, binding.Skip) {
		a.skip()
		return nil
	}
	if a.until > a.now {
		return nil
	}
	if a.failure != nil {
		a.recoverInput()
		return nil
	}
	a.handle()
	return a.err
}

func (a *app) Draw(screen *ebiten.Image) {
	if a.script != nil && !a.script.capturing() {
		defer a.script.measureDraw()()
	}
	a.fitScreen(screen.Bounds().Dx(), screen.Bounds().Dy())
	a.zones = a.zones[:0]
	p := pen{kit: a.kit, on: screen, alpha: 1}.sized(float64(a.pixelWidth) / wide)
	if a.layoutDemo != nil {
		a.showSample(p)
	} else {
		a.scene(p)
	}
	if a.failure != nil {
		a.saveNotice(p)
	}
	a.kit.tidy(textureBudget)
	a.drawn()
	if a.remote != nil {
		a.shown(screen)
	}
	if a.script.capturing() {
		a.err = savePicture(a.script.shot, screen)
		a.script.shot = ""
	}
}
