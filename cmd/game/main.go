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
	"github.com/hajimehoshi/ebiten/v2/inpututil"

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
	probe := flag.String("probe", "", "record frame and memory samples for a scripted run")
	preview := flag.Bool("ui-preview", false, "preview sample dialogues without opening a profile")
	flag.Parse()
	content, err := loadContent()
	if err != nil {
		log.Fatal(err)
	}
	if *check != "" {
		if err := verify(content, *check); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := launch(content, *seed, *width, *script, *dir, *probe, *audio, *preview); err != nil {
		log.Fatal(err)
	}
}

func loadContent() (*engine.Content, error) {
	files, err := session.Assets("core")
	if err != nil {
		return nil, err
	}
	return engine.Load(files)
}

func launch(content *engine.Content, seed uint64, w int, path, dir, probe string, audio, preview bool) error {
	files, err := session.Assets("look")
	if err != nil {
		return err
	}
	k, err := newKit(files)
	if err != nil {
		return err
	}
	k.prepare("halls/title", "stops/lamp", "symbols/damage", "stacks/table", "stacks/chest",
		"stacks/back/event", "stacks/back/treasure", "stacks/back/fight", "stacks/back/elite", "stops/echo", "stops/camp", "halls/won")
	if err := checkInventories(content.Inventories(), k.dialogues); err != nil {
		return err
	}
	binds, err := binding.Load(files)
	if err != nil {
		return err
	}
	a := &app{content: content, seed: seed}
	a.binds = binds
	a.pixelWidth = w
	a.kit = k
	if err := a.loadSession(dir, preview); err != nil {
		return err
	}
	if err := a.configure(path, audio); err != nil {
		return err
	}
	ebiten.SetWindowTitle(pick(preview, "Knifedrop · Dialogue preview", "Knifedrop"))
	ebiten.SetWindowSize(w, w*9/16)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(960, 540, -1, -1)
	opts := &ebiten.RunGameOptions{InitUnfocused: a.script != nil}
	if probe != "" {
		return a.measure(probe, opts)
	}
	return ebiten.RunGameWithOptions(a, opts)
}

// Preview mode never opens a journal, including when a player has a save.
func (a *app) loadSession(dir string, preview bool) error {
	if preview {
		a.studio = &layoutPreview{}
		a.sample(0)
		return nil
	}
	slot, err := openJournal(dir, a.content)
	if err != nil {
		return err
	}
	a.slot = slot
	// Continue can skip the table warm-up, so preload the saved scene.
	if slot.saved != nil {
		a.kit.prepareTable(slot.saved.View())
	}
	return nil
}

// Scripts can exercise the same sound path as interactive play. Most
// verification runs keep the mixer off and advance at display speed.
func (a *app) configure(path string, audio bool) error {
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		a.script = newScript(string(b))
		ebiten.SetTPS(ebiten.SyncWithFPS)
		ebiten.SetVsyncEnabled(false)
	}
	if a.studio == nil && (a.script == nil || audio) {
		a.connect()
	}
	return nil
}

// Only the app has a session. A screen can propose a choice and ask
// what it would do. The stage underneath can only play published steps.
type app struct {
	screens
	failure error
	origin  int
	slot    journal
	content *engine.Content
	seed    uint64
	run     *engine.Run
	script  *script
	err     error
}
type screens struct {
	screenLayout
	studio  *layoutPreview
	flight  trayFlight
	arrival dieApproach
	stage
	controls
	binds     binding.Set
	choices   []engine.Command
	in        input
	zones     []zone
	boxes     []bagBox
	moves     []engine.Command // for the item in hand
	movesOf   func(engine.ID) []engine.Command
	held      zone
	fan       handFan
	aim       selection
	forecasts map[engine.Command]engine.Forecast
	preview   func(engine.Command) (engine.Forecast, error)
}
type stage struct {
	blow   blow
	stayed map[engine.ID]bool // cards still in your hand from the last turn
	sound
	kit                        *kit
	view                       engine.View
	now, since, changed, until float64
	people                     map[engine.ID]*actor
	steps                      []engine.Step
	current                    engine.Event
}

type input struct {
	x, y              float64
	pressed, released bool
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
	case engine.Table, engine.Reward, engine.Visit, engine.Camp, engine.Fight, engine.Pick:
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

func (a *app) read() (input, error) {
	if a.script != nil {
		return a.script.next(a)
	}
	x, y := a.stagePoint(ebiten.CursorPosition())
	return input{x: x, y: y, pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft), keys: binding.Pressed()}, nil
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
	a.receive(in)
	a.kit.hangSome()
	if a.studio != nil {
		return a.previewInput()
	}
	return a.playInput()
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
	if a.studio != nil {
		a.showSample(p)
	} else {
		a.scene(p)
	}
	if a.failure != nil {
		a.saveNotice(p)
	}
	a.kit.tidy(textureBudget)
	if a.script.capturing() {
		a.err = savePicture(a.script.shot, screen)
		a.script.shot = ""
	}
}
