package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"knifedrop/sim"
)

const wordFile = "placeholders.lua"

type wordLibrary struct {
	Entries  []wordEntry
	Pictures []string
	Timings  []sim.Trigger
	Sources  map[sim.When][]sim.EffectID
}

type wordEntry struct {
	Word      sim.Placeholder
	Was, File string
	Locked    bool
}

type wordChange struct {
	Draft  sim.Placeholder
	Remove bool
	PNG    []byte // JSON's base64 representation, only while importing
}

// Computed or hand-edited blocks remain usable but read-only. Only a
// complete, byte-identical Studio block may be regenerated or removed.
func (b *builder) wordLibrary(files fs.FS, cat *sim.Catalog) (wordLibrary, error) {
	lib := wordLibrary{Entries: []wordEntry{}, Pictures: b.wordPictures(), Timings: sim.PlaceholderTimings(), Sources: cat.PlaceholderSources()}
	blocks, err := findBlocks(files, "placeholder")
	for _, p := range cat.Placeholders() {
		block := blocks[p.ID]
		lib.Entries = append(lib.Entries, wordEntry{p, block.text, block.file, block.file != wordFile || wordLua(p) != block.text})
	}
	return lib, err
}

func wordLua(p sim.Placeholder) string {
	top := fmt.Sprintf("placeholder { id = %q, name = %q, fallback = %q,\n  ", p.ID, p.Name, p.Fallback)
	if p.Image != "" {
		return top + fmt.Sprintf("image = %q }", p.Image)
	}
	body := fmt.Sprintf("value = %q, when = %q, effect = %q, reveal = %t,\n  ", p.Value, p.When, p.Effect, p.Reveal)
	return top + body + fmt.Sprintf("times = %d, divide = %d, round_up = %t, add = %d, minimum = %d, cap = %d }", p.Times, p.Divide, p.RoundUp, p.Add, p.Minimum, p.Cap)
}

func (w wordChange) stage(e *layers, was string) error {
	if was == "" && !w.Remove {
		return w.create(e)
	}
	if err := w.checkOriginal(e, was); err != nil {
		return err
	}
	return e.rewrite("placeholder", w.Draft.ID, func(b block) (string, error) {
		if b.file != wordFile || b.text != was {
			return "", errMoved
		}
		return w.replacement(), nil
	})
}

func (w wordChange) create(e *layers) error {
	if e.files[wordFile] == nil {
		e.set(wordFile, "-- Reusable card text managed by Knifedrop Studio.\n")
	}
	return e.add(wordFile, wordLua(w.Draft))
}

func (w wordChange) replacement() string {
	if w.Remove {
		return ""
	}
	return wordLua(w.Draft)
}

// The client may hold a stale draft or have constructed a request by
// hand. Verify that the exact block is still safe to regenerate.
func (w wordChange) checkOriginal(e *layers, was string) error {
	cat, err := sim.Compile(e.files)
	if err != nil {
		return err
	}
	for _, p := range cat.Placeholders() {
		if p.ID == w.Draft.ID && wordLua(p) == was {
			return nil
		}
	}
	return errMoved
}

// Recompile before publishing anything. Removing a token must also leave
// every upgrade, bonus caption and scenario-only card able to load.
func (b *builder) saveWord(w wordChange, was string) (*page, error) {
	e, err := b.unchanged()
	if err != nil {
		return nil, err
	}
	if err = w.prepareImage(); err != nil {
		return nil, err
	}
	if err = w.stage(&e, was); err != nil {
		return nil, err
	}
	page, err := b.page(e.files, b.prices())
	if err != nil {
		return nil, err
	}
	if err = b.checkRemoval(e, w.Remove); err != nil {
		return nil, err
	}
	if err = b.publishWord(w, e.luaEdit, &page.Words); err != nil {
		return nil, err
	}
	return page, nil
}

// checkRemoval makes sure that no content for testing still needs something.
func (b *builder) checkRemoval(e layers, remove bool) error {
	if !remove {
		return nil
	}
	folder := filepath.Join(b.home, "scenarios/content")
	if _, err := os.Stat(folder); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	_, err := sim.Compile(e.files, os.DirFS(folder))
	return err
}

// Asset names come exclusively from the project inventory or the digest
// of a decoded import. Never replace or unlink art when editing a token.
func (b *builder) publishWord(w wordChange, e luaEdit, lib *wordLibrary) error {
	id := w.Draft.Image
	switch {
	case w.Remove || id == "":
	case len(w.PNG) > 0:
		if err := b.putIcon(id, w.PNG); err != nil {
			return err
		}
		if !slices.Contains(lib.Pictures, id) {
			lib.Pictures = append(lib.Pictures, id)
		}
	case !slices.Contains(lib.Pictures, id):
		return fmt.Errorf("missing picture %q. Choose an available PNG", id)
	}
	return b.commit(e)
}

// Ignore symlinks and unrelated files. Only the same library categories
// the game understands are offered as inline art.
func (b *builder) wordPictures() []string {
	names := []string{}
	for _, folder := range []string{"symbols", "coins", "inline"} {
		names = append(names, b.folderIcons(folder)...)
	}
	return names
}

// coins is the ID of everything with a coin of its own.
func (b *builder) coins() []string {
	ids := []string{}
	for _, name := range b.folderIcons("coins") {
		ids = append(ids, strings.TrimPrefix(name, "coins/"))
	}
	return ids
}

func (b *builder) folderIcons(folder string) []string {
	dir := filepath.Join(b.home, pictures, folder)
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return nil
	}
	var names []string
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasSuffix(entry.Name(), ".png") {
			names = append(names, folder+"/"+strings.TrimSuffix(entry.Name(), ".png"))
		}
	}
	return names
}
