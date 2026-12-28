package session

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"knifedrop/sim"
)

const assets = "assets"

// Assets opens one of the folders that ship with the game. They're next to the
// program, or in the folder you're running it from, which is where go run finds
// them.
func Assets(name string) (fs.FS, error) {
	var tried []string
	for _, place := range assetPlaces() {
		folder := filepath.Join(place, assets, name)
		if info, err := os.Stat(folder); err == nil && info.IsDir() {
			return os.DirFS(folder), nil
		}
		tried = append(tried, folder)
	}
	return nil, fmt.Errorf("the game's %s folder should be next to the program. Looked for %q", assets, tried)
}

func assetPlaces() []string {
	program, err := os.Executable()
	if err != nil {
		return []string{"."}
	}
	return []string{filepath.Dir(program), "."}
}

// LoadContent compiles the shipped definitions for a game or builder trial.
func LoadContent() (*sim.Catalog, error) {
	return load()
}

// LoadDebugContent adds the cards that only tests and scenarios use. It has to be run from the
// project's folder, because they don't ship with the game.
func LoadDebugContent() (*sim.Catalog, error) { return load(os.DirFS(debugContent)) }

const debugContent = "scenarios/content"

// LoadContentFor is for carrying on from a file, or from nothing. Only a file that needs debug
// cards gets them, so a run that someone's playing never has any.
func LoadContentFor(name string) (*sim.Catalog, error) {
	if name == "" {
		return LoadContent()
	}
	text, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if bytes.Contains(text, []byte(`"debug_`)) {
		return LoadDebugContent()
	}
	return LoadContent()
}

func load(debug ...fs.FS) (*sim.Catalog, error) {
	files, err := Assets("content")
	if err != nil {
		return nil, err
	}
	cat, err := sim.Compile(files, debug...)
	if err != nil {
		return nil, fmt.Errorf("%s/content: %w", assets, err)
	}
	return cat, nil
}
