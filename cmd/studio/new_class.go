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

// A class can exist without a starting deck or passive. Its fragments
// must ship with it, even if no elite offers them yet.
func (t *classTrial) createClass(d classDraft, cat *sim.Catalog) error {
	if err := d.checkNewClass(cat); err != nil {
		return err
	}
	folder := "classes/" + d.ID
	if err := availableFolder(t.dir, folder); err != nil {
		return err
	}
	t.newDir, t.Revision = folder, t.revision
	file := folder + "/class.lua"
	t.set(file, d.classLua())
	t.set(folder+"/cards.lua", "-- Cards offered by this class. Its starting deck is in class.lua.\n")
	t.set(folder+"/fragments.lua", "-- Memory fragments that an elite can teach.\n")
	if err := t.writeFragments(class{Draft: d, File: file}, d); err != nil {
		return err
	}
	// Show entire new files rather than an individual change per fragment.
	t.Changes = t.diff()
	return nil
}

// Check even empty folders and non-Lua files, which aren't part of the
// Lua snapshot. The exclusive mkdir at commit is the final authority.
func availableFolder(root, folder string) error {
	parent, err := os.Lstat(filepath.Join(root, "classes"))
	if err != nil || !parent.IsDir() {
		return errors.New("the project needs a classes folder inside assets/content")
	}
	_, err = os.Lstat(filepath.Join(root, folder))
	switch {
	case err == nil:
		return fmt.Errorf("%s already exists. Choose a different class ID", folder)
	case errors.Is(err, fs.ErrNotExist):
		return nil
	default:
		return err
	}
}

// Validate the ID before using it as a directory name. Class passives
// share the aura namespace, so reserve a usable ID even without one.
func (d classDraft) checkNewClass(cat *sim.Catalog) error {
	switch {
	case !effectID.MatchString(d.ID) || strings.HasPrefix(d.ID, "debug_") || len(d.ID) > 96:
		return errors.New("start the class ID with a lowercase letter. Use only lowercase letters, digits and underscores, up to 96 characters. The debug_ prefix is reserved")
	case sim.ClassID(d.ID).Known(cat):
		return fmt.Errorf("there's already a class with the ID %s", d.ID)
	case sim.AuraID(d.ID).Known(cat):
		return fmt.Errorf("the ID %s is already used by an aura or passive", d.ID)
	}
	if err := d.checkDetails(cat); err != nil {
		return err
	}
	allowed := cat.StartingCards()
	for _, id := range d.Deck {
		if !slices.Contains(allowed, id) {
			return fmt.Errorf("%q is not an available starting card", id)
		}
	}
	return nil
}

// Game decks are keyed by the class name in Studio. A duplicate name
// would make one deck open the other, even if the IDs were different.
func (d classDraft) checkDetails(cat *sim.Catalog) error {
	if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.Text) == "" {
		return errors.New("give the class a name and say what it’s about")
	}
	for _, c := range cat.Classes() {
		if string(c.ID) != d.ID && strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(d.Name)) {
			return fmt.Errorf("there's already a class called %s", c.Name)
		}
	}
	return checkPassives(d.Always, cat)
}

// Passive IDs become Lua keys. Reject malformed or repeated keys before
// Lua can silently replace one contribution with a later one.
func checkPassives(all []strength, cat *sim.Catalog) error {
	seen := map[string]bool{}
	for _, s := range all {
		switch {
		case !isWord(s.ID) || !sim.EffectID(s.ID).Known(cat):
			return fmt.Errorf("%q can't be an effect", s.ID)
		case seen[s.ID] || s.N < 0:
			return fmt.Errorf("add %s only once with a positive strength", s.ID)
		}
		seen[s.ID] = true
	}
	return nil
}

func (d classDraft) classLua() string {
	text := fmt.Sprintf("class {\n  id = %s, name = %s, text = %s,\n", quote(d.ID), quote(d.Name), quote(d.Text))
	if len(d.Deck) > 0 {
		text += "  deck = " + folded(plain(d.Deck)) + ",\n"
	}
	if len(d.Always) > 0 {
		text += "  always = " + alwaysLua(d.Always) + ",\n"
	}
	return text + "}\n"
}
