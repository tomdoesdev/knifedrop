package session

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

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

// LoadContentWith adds the Lua in that folder's "content", to try something that doesn't ship with the game.
func LoadContentWith(folder string) (*sim.Catalog, error) {
	folder = filepath.Join(folder, "content")
	if _, err := os.Stat(folder); err != nil {
		return nil, err
	}
	return compiled(func(files fs.FS) (*sim.Catalog, error) { return sim.CompilePrototype(files, os.DirFS(folder)) })
}

// LookWith is every picture and movement, and any more in that folder's "look".
func LookWith(folder string) (fs.FS, error) {
	files, err := Assets("look")
	if err != nil {
		return nil, err
	}
	return withExtra{files, os.DirFS(filepath.Join(folder, "look"))}, nil
}

// LoadContentFor is for carrying on from a file, or from nothing. Only a file that needs debug
// cards gets them, so a run that someone's playing never has any.
func LoadContentFor(name string) (*sim.Catalog, error) {
	debug, err := needsDebug(name)
	if err != nil {
		return nil, err
	}
	if debug {
		return LoadDebugContent()
	}
	return LoadContent()
}

// LookFor is every picture and movement, for carrying on from a file, or from nothing. Debug cards
// have a few pictures of their own, which don't ship with the game either.
func LookFor(name string) (fs.FS, error) {
	files, err := Assets("look")
	if err != nil {
		return nil, err
	}
	debug, err := needsDebug(name)
	if err != nil || !debug {
		return files, err
	}
	return withExtra{files, os.DirFS(debugLook)}, nil
}

const debugLook = "scenarios/look"

// withExtra is some files, and a few more that aren't in the same folder.
type withExtra struct {
	fs.FS
	extra fs.FS
}

func (w withExtra) Open(name string) (fs.File, error) {
	f, err := w.FS.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return w.extra.Open(name)
	}
	return f, err
}

// ReadDir is what's in a folder in either place.
func (w withExtra) ReadDir(name string) ([]fs.DirEntry, error) {
	all, err := fs.ReadDir(w.FS, name)
	more, extraErr := fs.ReadDir(w.extra, name)
	if err != nil && extraErr != nil {
		return nil, err
	}
	all = append(all, more...)
	slices.SortFunc(all, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return all, nil
}

// needsDebug is whether a file uses anything that only tests and scenarios do.
func needsDebug(name string) (bool, error) {
	if name == "" {
		return false, nil
	}
	text, err := os.ReadFile(name)
	return bytes.Contains(text, []byte(`"debug_`)), err
}

func load(debug ...fs.FS) (*sim.Catalog, error) {
	return compiled(func(files fs.FS) (*sim.Catalog, error) { return sim.Compile(files, debug...) })
}

func compiled(compile func(fs.FS) (*sim.Catalog, error)) (*sim.Catalog, error) {
	files, err := Assets("content")
	if err != nil {
		return nil, err
	}
	cat, err := compile(files)
	if err != nil {
		return nil, fmt.Errorf("%s/content: %w", assets, err)
	}
	return cat, nil
}
