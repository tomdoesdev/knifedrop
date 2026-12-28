package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"knifedrop/sim"
)

// layers is some changes to the game's files, one on top of another. They're only in memory, so
// the game can check all of them together before any are saved.
type layers struct {
	Changes []rewritten `json:"changes"`
	Offered []string    `json:"offered"` // cards that an unknown memory will offer, because nothing else gives you them now
	files   fs.FS
}

// rewritten is something that would be written differently. A card that moves is gone from one
// file, and new in another.
type rewritten struct {
	File string `json:"file"`
	Was  string `json:"was"`
	Lua  string `json:"lua"`
}

func (b *builder) unchanged() layers {
	return layers{Changes: []rewritten{}, Offered: []string{}, files: b.files()}
}

// rewrite changes one thing, on top of whatever's changed already, and returns how it was.
func (e *layers) rewrite(kind, id string, change func(block) (string, error)) (string, error) {
	all, err := findBlocks(e.files, kind)
	if err != nil {
		return "", err
	}
	was, ok := all[id]
	if !ok {
		return "", fmt.Errorf("can't find where the %s %q is written", kind, id)
	}
	lua, err := change(was)
	if err != nil || lua == was.text {
		return was.text, err
	}
	return was.text, e.swap(was.file, was.from, was.to, lua)
}

// swap writes something else in part of a file.
func (e *layers) swap(file string, from, to int, lua string) error {
	whole, err := fs.ReadFile(e.files, file)
	if err != nil {
		return err
	}
	before, was, after := string(whole[:from]), string(whole[from:to]), string(whole[to:])
	if lua == "" { // it's gone, so its gap goes too
		before, after = strings.TrimRight(before, "\n")+"\n\n", strings.TrimLeft(after, "\n")
	}
	if after == "" {
		before = strings.TrimRight(before, "\n") + "\n"
	}
	e.files = edited{e.files, file, before + lua + after}
	e.Changes = append(e.Changes, rewritten{file, was, lua})
	return nil
}

// add puts something new at the end of a file.
func (e *layers) add(file, lua string) error {
	text, err := fs.ReadFile(e.files, file)
	if err != nil {
		return err
	}
	e.files = edited{e.files, file, strings.TrimRight(string(text), "\n") + "\n\n" + lua + "\n"}
	e.Changes = append(e.Changes, rewritten{File: file, Lua: lua})
	return nil
}

// addCard puts a card after the last one in a file.
func (e *layers) addCard(file, lua string) error {
	text, err := fs.ReadFile(e.files, file)
	if err != nil {
		return err
	}
	e.files = edited{e.files, file, addCard(string(text), lua)}
	e.Changes = append(e.Changes, rewritten{File: file, Lua: lua})
	return nil
}

// offer lets you find some cards, because the game won't load one that you could never have. It
// moves them in with the others you can find. So if that file's ever missing, there's nothing
// for an unknown memory to offer, and the game says so.
func (e *layers) offer(cat *sim.Catalog, ids []sim.CardID) error {
	for _, id := range ids {
		var card string
		if _, err := e.rewrite("card", string(id), func(was block) (string, error) { card = was.text; return "", nil }); err != nil {
			return err
		}
		card = set(card, "suits", "function() return 2 end", "", "\n  ")
		if err := e.addCard(memories, card); err != nil {
			return err
		}
		e.Offered = append(e.Offered, id.Kind(cat).Name)
	}
	return nil
}

// writeAll saves every file that's changed. Make sure the game can load them first.
func (b *builder) writeAll(e layers) (*page, error) {
	done := map[string]bool{}
	for _, c := range e.Changes {
		if done[c.File] {
			continue
		}
		done[c.File] = true
		text, err := fs.ReadFile(e.files, c.File)
		if err != nil {
			return nil, err
		}
		if err := replace(filepath.Join(b.folder, filepath.FromSlash(c.File)), string(text)); err != nil {
			return nil, err
		}
	}
	return b.everything()
}
