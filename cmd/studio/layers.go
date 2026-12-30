package main

import (
	"fmt"
	"io/fs"
	"strings"

	"knifedrop/sim"
)

// layers is some changes to the game's files, one on top of another. They're only in memory, so
// the game can check all of them together before any are saved.
type layers struct {
	Changes []rewritten `json:"changes"`
	Offered []string    `json:"offered"` // cards that an unknown memory will offer, because nothing else gives you them now
	luaEdit
}

// rewritten is something that would be written differently. A card that moves is gone from one
// file, and new in another.
type rewritten struct {
	File string `json:"file"`
	Was  string `json:"was"`
	Lua  string `json:"lua"`
}

func (b *builder) unchanged() (layers, error) {
	edit, err := beginLua(b.folder, ".")
	return layers{Changes: []rewritten{}, Offered: []string{}, luaEdit: edit}, err
}

// Rewrite a single declaration on top of the edits already made in this file.
func (e *layers) rewrite(kind, id string, change func(block) (string, error)) error {
	all, err := findBlocks(e.files, kind)
	if err != nil {
		return err
	}
	was, ok := all[id]
	if !ok {
		return fmt.Errorf("can't find where the %s %q is written", kind, id)
	}
	lua, err := change(was)
	if err == nil && lua != was.text {
		e.swap(was, lua)
	}
	return err
}

// Record a block-level diff for the page and keep the entire updated
// file for validation. Removing a block also removes its trailing gap.
func (e *layers) swap(was block, lua string) {
	if lua == "" {
		whole := string(e.files[was.file].Data)
		before, after := strings.TrimRight(whole[:was.from], "\n"), strings.TrimLeft(whole[was.to:], "\n")
		if after != "" {
			after = "\n" + after
		}
		e.set(was.file, before+"\n"+after)
	} else {
		substitute(e.files, was, lua)
	}
	e.Changes = append(e.Changes, rewritten{was.file, was.text, lua})
}

// add puts something new at the end of a file.
func (e *layers) add(file, lua string) error {
	text, err := fs.ReadFile(e.files, file)
	if err != nil {
		return err
	}
	e.set(file, strings.TrimRight(string(text), "\n")+"\n\n"+lua+"\n")
	e.Changes = append(e.Changes, rewritten{File: file, Lua: lua})
	return nil
}

// addCard puts a card after the last one in a file.
func (e *layers) addCard(file, lua string) error { return e.addAfter(file, "card", lua) }

// addAfter puts something new after the last one like it in a file.
func (e *layers) addAfter(file, kind, lua string) error {
	text, err := fs.ReadFile(e.files, file)
	if err != nil {
		return err
	}
	e.set(file, addAfter(string(text), kind, lua))
	e.Changes = append(e.Changes, rewritten{File: file, Lua: lua})
	return nil
}

// offer lets you find some cards, because the game won't load one that you could never have. It
// moves them in with the others you can find. So if that file's ever missing, there's nothing
// for an unknown memory to offer, and the game says so.
func (e *layers) offer(cat *sim.Catalog, ids []sim.CardID) error {
	for _, id := range ids {
		var card string
		if err := e.rewrite("card", string(id), func(was block) (string, error) { card = was.text; return "", nil }); err != nil {
			return err
		}
		card = set(card, "suits", "2", "", "\n  ")
		if err := e.addCard(memories, card); err != nil {
			return err
		}
		e.Offered = append(e.Offered, id.Kind(cat).Name)
	}
	return nil
}

// Validate the entire draft before writing anything, and return that same
// page so a successful save never depends on a second read from disk.
func (b *builder) writeAll(e layers) (*page, error) {
	p, err := b.page(e.files, b.prices())
	if err != nil {
		return nil, err
	}
	return p, b.commit(e.luaEdit)
}
