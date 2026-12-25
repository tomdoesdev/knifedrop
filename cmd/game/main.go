// Command game is the game with pictures. It plays the same runs as the other two clients.
//
// It works out no rules. It draws player.View, sends commands, and plays back the events that
// come of them. assets/look has everything it draws with, and docs/look says how it should look.
package main

import (
	"errors"
	"flag"
	"log"
	"math/rand/v2"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/session"
)

func main() {
	log.SetFlags(0)
	seed := flag.Uint64("seed", rand.Uint64N(1_000_000), "replays the same shuffles and enemy plans")
	dir := flag.String("dir", "runs/game", "where to record and save")
	replay := flag.String("replay", "", "carry on from the end of a recording or a scenario")
	script := flag.String("script", "", "play by itself from this file, or - to read what's piped in. cmd/game/script.go says how")
	flag.Parse()
	if err := run(*dir, *seed, *replay, *script); err != nil {
		log.Fatal(err)
	}
}

func run(dir string, seed uint64, replay, script string) error {
	if err := session.LoadContent(); err != nil {
		return err
	}
	files, err := session.Assets("look")
	if err != nil {
		return err
	}
	k, err := newKit(files)
	if err != nil {
		return err
	}
	a := newApp(k, dir, seed)
	if err := errors.Join(a.follows(script), a.replay(replay)); err != nil {
		return err
	}
	a.window()
	if err := ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{InitUnfocused: a.script != nil}); err != nil {
		return err
	}
	return a.close()
}

func (a *app) window() {
	ebiten.SetWindowTitle("Knifedrop")
	ebiten.SetWindowSize(1280, 720)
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
