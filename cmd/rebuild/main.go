// Command rebuild is the graphical client for the independent Core engine.
// Run from the repository root with go run ./cmd/rebuild.
package main

import (
	"flag"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"knifedrop/engine"
	"knifedrop/session/core"
)

func main() {
	seed := flag.Uint64("seed", rand.Uint64N(1000000), "reproducible first run")
	script := flag.String("script", "", "file of mouse and keyboard input")
	width := flag.Int("width", 1280, "window width in display points")
	dir := flag.String("dir", core.DefaultDir, "separate rebuild save folder")
	audio := flag.Bool("audio", false, "also play audio with scripted controls")
	check := flag.String("verify", "", "replay a rebuild checkpoint and compare the full state without starting a game")
	probe := flag.String("probe", "", "record frame and memory samples for a scripted run")
	flag.Parse()
	content, err := engine.Load(os.DirFS("assets/core"))
	if err != nil {
		log.Fatal(err)
	}
	if *check != "" {
		if err := verify(content, *check); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := launch(content, *seed, *width, *script, *dir, *probe, *audio); err != nil {
		log.Fatal(err)
	}
}

func launch(content *engine.Content, seed uint64, w int, path, dir, probe string, audio bool) error {
	k, err := newKit(os.DirFS("assets/look"))
	if err != nil {
		return err
	}
	k.prepare("halls/title", "stops/lamp", "symbols/damage", "stacks/table", "stacks/chest",
		"stacks/back/event", "stacks/back/treasure", "stacks/back/fight", "stacks/back/elite", "stops/echo", "stops/camp", "halls/won")
	slot, err := openJournal(dir, content)
	if err != nil {
		return err
	}
	a := &app{slot: slot, content: content, seed: seed, pixelWidth: w}
	a.kit = k
	// Loading an existing fight bypasses the normal table warm-up. Queue
	// that visible scene while the player is still choosing Continue.
	if slot.saved != nil {
		k.prepareTable(slot.saved.View())
	}
	if err := a.configure(path, audio); err != nil {
		return err
	}
	ebiten.SetWindowTitle("Knifedrop · Core")
	ebiten.SetWindowSize(w, w*9/16)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(960, 540, -1, -1)
	opts := &ebiten.RunGameOptions{InitUnfocused: a.script != nil}
	if probe != "" {
		return a.measure(probe, opts)
	}
	return ebiten.RunGameWithOptions(a, opts)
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
	if a.script == nil || audio {
		a.connect()
	}
	return nil
}

// Only the app has a session. A screen can propose a choice and ask
// what it would do. The stage underneath can only play published steps.
type app struct {
	screens
	failure            error
	origin, pixelWidth int
	slot               journal
	content            *engine.Content
	seed               uint64
	run                *engine.Run
	script             *script
	err                error
}
type screens struct {
	combatLayout
	flight  trayFlight
	arrival dieApproach
	stage
	controls
	choices   []engine.Command
	in        input
	zones     []zone
	held      zone
	fan       handFan
	aim       selection
	forecasts map[engine.Command]engine.Forecast
	preview   func(engine.Command) (engine.Forecast, error)
}
type stage struct {
	sound
	kit                        *kit
	view                       engine.View
	now, since, changed, until float64
	people                     map[engine.ID]*actor
	steps                      []engine.Step
	current                    engine.Event
}

type input struct {
	x, y                      float64
	pressed, released, cancel bool
	keys                      []ebiten.Key
}

// Layout receives window dimensions in points. Ask the current monitor
// each time so moving between Retina and standard displays stays sharp.
func (a *app) Layout(w, h int) (int, int) {
	return a.resolution(w, h, ebiten.Monitor().DeviceScaleFactor())
}

// The battlefield can grow vertically to 4:3. Other scenes keep their
// 16:9 framing. Both use the same physical scale and pointer transform.
func (a *app) resolution(w, h int, density float64) (int, int) {
	scale := min(float64(w)/wide, float64(h)/high) * density
	a.pixelWidth = max(1, int(math.Round(wide*scale)))
	height := float64(high)
	if a.view.Decision == engine.Fight && scale > 0 {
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
		released: inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft), cancel: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight),
		keys: inpututil.AppendJustPressedKeys(nil)}, nil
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
	a.in = in
	a.kit.hangSome()
	defer a.listen()
	a.animate()
	if a.until > a.now && slices.Contains(in.keys, ebiten.KeySpace) {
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
	a.fitCombat(float64(screen.Bounds().Dy()) * wide / float64(screen.Bounds().Dx()))
	a.zones = a.zones[:0]
	p := pen{kit: a.kit, on: screen, alpha: 1}.sized(float64(screen.Bounds().Dx()) / wide)
	a.scene(p)
	if a.failure != nil {
		a.saveNotice(p)
	}
	a.kit.tidy(textureBudget)
	if a.script.capturing() {
		a.err = savePicture(a.script.shot, screen)
		a.script.shot = ""
	}
}
