// Command game is the game with pictures. It plays the same runs as the terminal.
//
// It works out no rules. It draws player.View, sends commands, and plays back the events that
// come of them. assets/look has everything it draws with, and docs/look says how it should look.
package main

import (
	"errors"
	"flag"
	"io/fs"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	log.SetFlags(0)
	seed := flag.Uint64("seed", rand.Uint64N(1_000_000), "replays the same shuffles and enemy plans")
	dir := flag.String("dir", defaultRunDir(), "where to record and save")
	with := flag.String("with", "", "a folder of Lua and pictures to add, to try something that isn't in the game, such as prototypes/dice")
	as := flag.String("as", "", "go straight to your last run, or start one as this adventurer")
	replay := flag.String("replay", "", "carry on from the end of a recording or a scenario")
	script := flag.String("script", "", "play by itself from this file, or - to read what's piped in. cmd/game/script.go says how")
	probe := flag.String("probe", "", "measure how fast it runs, into files that start with this. cmd/game/probe.go says how")
	dots := flag.Float64("dots", 2880, "how many dots wide the screen is, while it's being measured")
	maxWidth := flag.Int("max-width", 0, "limit rendering width in pixels, preserving aspect ratio (0 uses native resolution)")
	mute := flag.Bool("mute", false, "never make a sound, for a computer that can't")
	flag.Parse()
	if err := run(options{*dir, *seed, *with, *as, *replay, *script, *probe, *dots, *maxWidth, *mute}); err != nil {
		log.Fatal(err)
	}
}

// Finder can launch the app from a read-only directory. Keep its saves in
// Application Support while development builds keep their project-local runs.
func defaultRunDir() string {
	exe, err := os.Executable()
	if err != nil || !strings.HasSuffix(filepath.Dir(exe), ".app/Contents/MacOS") {
		return "runs/game"
	}
	config, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(config, "Knifedrop")
}

// options is how it was started. The flags above say what each is.
type options struct {
	dir                   string
	seed                  uint64
	with, as              string
	replay, script, probe string
	dots                  float64
	maxWidth              int
	mute                  bool
}

// silent is when nobody's there to listen.
func (o options) silent() bool { return o.mute || o.script != "" || o.probe != "" }

func run(o options) error {
	a, err := opened(o)
	if err != nil {
		return err
	}
	if a.speaker != nil {
		// The effects stream belongs to this window, across run restarts.
		a.speaker.stream.Play()
		defer a.speaker.stream.PauseAndStopReading()
	}
	a.window()
	if o.probe != "" {
		return errors.Join(a.probed(o.probe, o.dots), a.close())
	}
	if err := ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{InitUnfocused: a.script != nil}); err != nil {
		return err
	}
	return a.close()
}

// opened is the game with everything it draws and plays, wherever it was asked to start.
func opened(o options) (*app, error) {
	catalog, files, err := o.content()
	if err != nil {
		return nil, err
	}
	k, err := newKit(files)
	if err != nil {
		return nil, err
	}
	a := newApp(catalog, k, o.dir, o.seed)
	a.maxWidth = o.maxWidth
	if !o.silent() {
		err = a.plugIn()
	}
	err = errors.Join(err, a.follows(o.script), a.replay(o.replay))
	if err == nil && o.as != "" && o.replay == "" {
		a.playAs(sim.AdventurerID(o.as))
	}
	return a, err
}

// playAs carries on your last run if you didn't finish it, or starts one.
func (a *app) playAs(who sim.AdventurerID) {
	a.choice.Adventurer = who
	if session.CanContinue(a.dir) {
		a.carryOn()
		return
	}
	a.begin()
}

// content is everything in the game, and whatever was added to it.
func (o options) content() (*sim.Catalog, fs.FS, error) {
	if o.with == "" {
		catalog, err := session.LoadContentFor(o.replay)
		if err != nil {
			return nil, nil, err
		}
		files, err := session.LookFor(o.replay)
		return catalog, files, err
	}
	catalog, err := session.LoadContentWith(o.with)
	if err != nil {
		return nil, nil, err
	}
	files, err := session.LookWith(o.with)
	return catalog, files, err
}

// plugIn finds the sounds, and something to play them on.
func (a *app) plugIn() error {
	files, err := session.Assets("sound")
	if err != nil {
		return err
	}
	a.speaker, err = newSpeaker(files, a.kit.look.Dread().Settles)
	return err
}

func (a *app) window() {
	ebiten.SetWindowTitle("Knifedrop")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetScreenClearedEveryFrame(false) // Draw does it, when there's something new
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(a.prefs.Full && a.script == nil)
	if a.script != nil { // as fast as it'll go
		ebiten.SetTPS(ebiten.SyncWithFPS)
		ebiten.SetVsyncEnabled(false)
	}
}

// follows reads a script to play by itself, if there is one.
func (a *app) follows(name string) error {
	switch name {
	case "":
		return nil
	case "-":
		name = "/dev/stdin"
	}
	b, err := os.ReadFile(name)
	if err == nil {
		a.script = newScript(string(b))
	}
	return err
}
