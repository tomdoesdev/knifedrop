// Command rebuild is the graphical client for the independent Core engine.
// Run from the repository root with go run ./cmd/rebuild.
package main

import (
	"flag"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"knifedrop/engine"
	"log"
	"math/rand/v2"
	"os"
)

func main() {
	seed := flag.Uint64("seed", rand.Uint64N(1000000), "reproducible first run")
	script := flag.String("script", "", "file of mouse and keyboard input")
	width := flag.Int("width", 1280, "window width")
	flag.Parse()
	if err := launch(*seed, *width, *script); err != nil {
		log.Fatal(err)
	}
}

func launch(seed uint64, w int, path string) error {
	content, err := engine.Load(os.DirFS("assets/core"))
	if err != nil {
		return err
	}
	k, err := newKit(os.DirFS("assets/look"))
	if err != nil {
		return err
	}
	k.prepare("halls/title", "stops/lamp", "symbols/damage", "stacks/table", "stacks/chest")
	a := &app{kit: k, content: content, seed: seed, width: w}
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		a.script = newScript(string(b))
		ebiten.SetTPS(ebiten.SyncWithFPS)
		ebiten.SetVsyncEnabled(false)
	}
	ebiten.SetWindowTitle("Knifedrop · Core")
	ebiten.SetWindowSize(w, w*9/16)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowSizeLimits(960, 540, -1, -1)
	return ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{InitUnfocused: a.script != nil})
}

// app holds input and presentation time. All legal actions come from the
// last committed engine decision. Drawing and skipping cannot settle a fight.
type app struct {
	kit        *kit
	content    *engine.Content
	seed       uint64
	run        *engine.Run
	view       engine.View
	choices    []engine.Command
	width      int
	now, since float64
	script     *script
	err        error
	in         input
	zones      []zone
	held       zone
	aim        selection
	people     map[engine.ID]*actor
	steps      []engine.Step
	current    engine.Event
	until      float64
	forecasts  map[engine.Command]engine.Forecast
}

type input struct {
	x, y                      float64
	pressed, released, cancel bool
	keys                      []ebiten.Key
}

// A fixed aspect ratio keeps the original hit zones and stage geometry on
// window resize. Ebitengine already maps the cursor through the letterbox.
func (a *app) Layout(w, h int) (int, int) {
	a.width = min(w, h*16/9)
	return a.width, a.width * 9 / 16
}

func (a *app) read() (input, error) {
	if a.script != nil {
		return a.script.next(a)
	}
	x, y := ebiten.CursorPosition()
	scale := wide / float64(a.width)
	return input{x: float64(x) * scale, y: float64(y) * scale, pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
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
	a.animate()
	if a.until > a.now {
		return nil
	}
	a.handle()
	return a.err
}

func (a *app) Draw(screen *ebiten.Image) {
	a.zones = a.zones[:0]
	p := pen{kit: a.kit, on: screen, alpha: 1}.sized(float64(screen.Bounds().Dx()) / wide)
	switch a.view.Decision {
	case "":
		a.title(p)
	case engine.Table:
		a.table(p)
	case engine.Fight:
		a.fight(p)
	default:
		a.table(p)
	}
	a.kit.tidy(textureBudget)
	if a.script.capturing() {
		a.err = savePicture(a.script.shot, screen)
		a.script.shot = ""
	}
}
