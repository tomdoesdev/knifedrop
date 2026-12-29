package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"knifedrop/sim"
)

const debugFolder = "scenarios/content"

// File is a key from the server's list, never a path to open. The revision
// covers both catalogs because debug content can depend on game definitions.
type luaSource struct {
	File, Revision, Text string
}

type luaDocument struct {
	luaSource
	Files []string
}

// Hold the content directory open through validation and the final rename.
// A project can have no scenario fixtures, e.g. a game-only checkout.
type sourceTree struct {
	root *os.Root
	luaEdit
}

func openSourceTree(project *os.Root, folder string) (sourceTree, error) {
	for _, name := range []string{path.Dir(folder), folder} {
		info, err := project.Lstat(name)
		if err != nil {
			return sourceTree{}, err
		}
		if !info.IsDir() {
			return sourceTree{}, fmt.Errorf("expected a directory, not a link or file at %s", name)
		}
	}
	root, err := project.OpenRoot(folder)
	if err != nil {
		return sourceTree{}, err
	}
	t := sourceTree{root, luaEdit{scope: "."}}
	if err := t.read(root); err != nil {
		return sourceTree{}, errors.Join(err, root.Close())
	}
	return t, nil
}

// Open without compiling. An author must be able to inspect and repair a
// syntax error even if it prevented the visual builder from starting.
func (b *builder) editLua(op string, req luaSource) (result any, err error) {
	project, err := os.OpenRoot(b.home)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, project.Close()) }()
	game, err := openSourceTree(project, contentFolder)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, game.root.Close()) }()
	debug, err := openSourceTree(project, debugFolder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if debug.root != nil {
		defer func() { err = errors.Join(err, debug.root.Close()) }()
	}
	return b.sourceAction(op, req, &game, &debug)
}

// List only regular Lua files read by the game. The same exact lookup
// rejects aliases, traversal, new files and requests for other runtimes.
func (t sourceTree) names(folder string) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(t.files)) {
		if !strings.Contains(name, "\\") && utf8.ValidString(name) {
			names = append(names, folder+"/"+name)
		}
	}
	return names
}

// Default to the first game file when browsing. Only an open request
// can omit the key, so a save cannot accidentally target that default.
func (req *luaSource) selectFile(op string, files []string) error {
	if op == "open lua" && req.File == "" && len(files) > 0 {
		req.File = files[0]
	}
	if !slices.Contains(files, req.File) {
		return errors.New("choose an existing gameplay Lua file")
	}
	return nil
}

// The two snapshots share one project revision. Keep the target as a
// pointer to its snapshot so validation sees exactly what we will save.
func (b *builder) sourceAction(op string, req luaSource, game, debug *sourceTree) (any, error) {
	files := append(game.names(contentFolder), debug.names(debugFolder)...)
	if err := req.selectFile(op, files); err != nil {
		return nil, err
	}
	target, other := game, debug
	name, shipped := strings.CutPrefix(req.File, contentFolder+"/")
	if !shipped {
		target, other = debug, game
		name = strings.TrimPrefix(req.File, debugFolder+"/")
	}
	revision := game.revision + ":" + debug.revision
	if op == "open lua" {
		return target.document(files, name, req.File, revision)
	}
	if req.Revision != revision {
		return nil, errMoved
	}
	target.set(name, req.Text)
	p, err := b.validateSource(game, debug)
	if err != nil || op != "save lua" {
		return nil, err
	}
	return p, b.saveSource(target, other)
}

// Both catalogs must still match the preview when the write begins.
// The edited tree is verified by commitAt immediately before its rename.
func (b *builder) saveSource(target, other *sourceTree) error {
	if other.root != nil {
		if err := other.verify(other.root); err != nil {
			return err
		}
	}
	return b.commitAt(target.root, target.luaEdit)
}

func (t sourceTree) document(files []string, name, file, revision string) (luaDocument, error) {
	data := t.files[name].Data
	if !utf8.Valid(data) {
		return luaDocument{}, errors.New("convert this file to UTF-8 before editing it in Studio")
	}
	return luaDocument{luaSource{file, revision, string(data)}, files}, nil
}

// Work only in memory. Load the standalone game through the same pricing
// and form readers as Studio, then check references in the combined game.
// A debug definition must never make an invalid shipped file look valid.
func (b *builder) validateSource(game, debug *sourceTree) (p *page, err error) {
	defer func() {
		if problem := recover(); problem != nil {
			p, err = nil, fmt.Errorf("could not preview Lua: %v", problem)
		}
	}()
	p, err = b.page(game.files, b.prices())
	if err != nil {
		return nil, fmt.Errorf("game: %w", err)
	}
	if debug.root != nil {
		if _, err := sim.Compile(game.files, debug.files); err != nil {
			return nil, fmt.Errorf("game with debug files: %w", err)
		}
	}
	return p, nil
}
