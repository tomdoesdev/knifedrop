package main

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing/fstest"

	"knifedrop/sim"
)

// An action you use belongs to its item or adventurer. Keep the containing
// definition as the revision so a passive edit can't be overwritten.
type quickAction struct {
	Kind, Owner, Description, Role string
	Charges                        int
	Keywords                       []sim.Keyword
	Does                           []deed
}

func quickEntry(cat *sim.Catalog, kind, id string, b block) effectEntry {
	entry := effectEntry{File: b.file, Lua: b.text}
	q := &quickAction{Kind: kind, Owner: id, Does: []deed{}}
	entry.Quick = q
	entry.ID = kind + ":" + id
	owner := ownerOption(cat, kind, id)
	entry.Name, entry.Text = owner.Name, owner.Says
	inner := b
	if kind == "adventurer" {
		if !strings.HasPrefix(b.value("ability"), "{") {
			entry.Locked = "Custom ability"
			return entry
		}
		inner = again(table + b.value("ability"))
		entry.Name += " · " + unquoted(inner.value("name"))
		q.Description = unquoted(inner.value("description"))
	}
	return entry.readActive(inner)
}

func (entry effectEntry) readActive(inner block) effectEntry {
	q := entry.Quick
	words, err := keywordsIn(inner.value("keywords"))
	if err != nil || strings.Contains(inner.value("keywords"), "--") {
		entry.Locked = "Custom action keywords"
		return entry
	}
	q.Keywords = words
	if q.Role, err = roleIn(inner.value("role")); err != nil {
		entry.Locked = "Custom action role"
		return entry
	}
	return entry.readCharges(inner)
}

// Preserve the existing charge default when editing an adventurer.
func (entry effectEntry) readCharges(inner block) effectEntry {
	q := entry.Quick
	q.Charges, _ = strconv.Atoi(inner.value("charges"))
	if q.Charges == 0 {
		q.Charges = 1
	}
	if actions := inner.value("on_use"); actions != "" {
		list, err := deedsIn(actions)
		if err != nil || strings.Contains(actions, "--") {
			entry.Locked = "Custom Lua action"
			return entry
		}
		q.Does = list
	}
	return entry
}

func (w effectWorkspace) planQuick(req workshopRequest) (fstest.MapFS, string, error) {
	q := req.Draft.Quick
	if !slices.Contains([]string{"item", "adventurer"}, q.Kind) {
		return nil, "", errCode
	}
	all, err := findBlocks(w.files, q.Kind)
	if err != nil {
		return nil, "", err
	}
	b, ok := all[q.Owner]
	if !ok || b.text != req.Original {
		return nil, "", errMoved
	}
	old := quickEntry(w.catalog, q.Kind, q.Owner, b)
	if old.Locked != "" || req.Draft.ID != old.ID {
		return nil, "", errCode
	}
	text, err := q.write(old)
	if err != nil {
		return nil, "", err
	}
	files := maps.Clone(w.files)
	substitute(files, b, text)
	return files, text, nil
}

func (q quickAction) write(old effectEntry) (string, error) {
	if q.Charges < 1 || q.Charges > 99 || len(q.Does) == 0 {
		return "", errors.New("choose 1 to 99 charges and add an action")
	}
	body, err := listOf(q.Does)
	if err != nil {
		return "", err
	}
	before, _ := listOf(old.Quick.Does)
	text := old.Lua
	if q.Kind == "adventurer" {
		text = table + again(text).value("ability")
		text = changed(text, "description", quote(old.Quick.Description), quote(q.Description), "name", " ")
	}
	if q.Charges != old.Quick.Charges || before == "" {
		text = set(text, "charges", strconv.Itoa(q.Charges), "name", " ")
	}
	text = changed(text, "role", quote(old.Quick.Role), quote(q.Role), "charges", " ")
	text = changed(text, "keywords", keywordList(old.Quick.Keywords), keywordList(q.Keywords), "charges", " ")
	text = changed(text, "on_use", before, body, "charges", " ")
	if q.Kind == "item" {
		return text, nil
	}
	return set(old.Lua, "ability", strings.TrimPrefix(text, table), "name", " "), nil
}
