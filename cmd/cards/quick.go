package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"knifedrop/sim"
)

// Owner is the stable source ID, including the ID of a standalone
// ability. Assigning it to an adventurer is a separate, optional edit.
type quickAction struct {
	Kind, Owner, Name, Description, Role string
	Charges                              int
	Keywords                             []sim.Keyword
	Does                                 []deed
}

func quickEntry(cat *sim.Catalog, kind, id string, b block) effectEntry {
	entry := effectEntry{File: b.file, Lua: b.text}
	q := &quickAction{Kind: kind, Owner: id, Does: []deed{}}
	entry.Quick = q
	entry.ID = kind + ":" + id
	owner := ownerOption(cat, kind, id)
	entry.Name, entry.Text = owner.Name, owner.Says
	if kind == "item" {
		return entry.readActive(b)
	}
	a := sim.AdventurerID(id).Kind(cat)
	entry.Name, entry.Text, entry.Uses = a.Name+" · "+a.AbilityName, a.Ability, []string{a.Name}
	if !inlineAbility(b) {
		entry.Locked = "Custom ability. Edit the adventurer in Lua."
		return entry
	}
	return entry.readAbility(again(table + b.value("ability")))
}

func (entry effectEntry) readActive(inner block) effectEntry {
	q := entry.Quick
	words, err := keywordsIn(inner.value("keywords"))
	if !inner.plainKeys() || err != nil || strings.Contains(inner.value("keywords"), "--") {
		entry.Locked = "Custom action fields or keywords"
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
	q.Charges = 1
	if source := inner.value("charges"); source != "" {
		n, err := strconv.Atoi(source)
		if err != nil {
			entry.Locked = "Custom charge count"
			return entry
		}
		q.Charges = n
	}
	if actions := inner.value("on_use"); actions != "" {
		list, err := deedsIn(actions)
		if err != nil || strings.Contains(actions, "--") {
			entry.Locked = "Custom Lua action"
			return entry
		}
		q.Does = details{Does: list}.withTargets("aimed").Does
	}
	return entry
}

func (w effectWorkspace) planQuick(req workshopRequest) (string, error) {
	q := req.Draft.Quick
	if !slices.Contains([]string{"item", "adventurer"}, q.Kind) {
		return "", errCode
	}
	all, err := findBlocks(w.files, q.Kind)
	if err != nil {
		return "", err
	}
	b, ok := all[q.Owner]
	if !ok || b.text != req.Original {
		return "", errMoved
	}
	old := quickEntry(w.catalog, q.Kind, q.Owner, b)
	if old.Locked != "" || req.Draft.ID != old.ID {
		return "", errCode
	}
	text, err := q.write(old)
	if err != nil {
		return "", err
	}
	substitute(w.files, b, text)
	return text, nil
}

func (q quickAction) write(old effectEntry) (string, error) {
	if err := q.validate(); err != nil {
		return "", err
	}
	body, err := listOf(details{Does: q.Does}.withTargets("selected").Does)
	if err != nil {
		return "", err
	}
	before, _ := listOf(old.Quick.Does)
	text := old.Lua
	if q.Kind == "adventurer" {
		text = table + again(text).value("ability")
	}
	if q.Kind != "item" {
		text = changed(text, "name", quote(old.Quick.Name), quote(q.Name), "id", " ")
		text = changed(text, "description", quote(old.Quick.Description), quote(q.Description), "name", " ")
	}
	if q.Charges != old.Quick.Charges || before == "" {
		text = set(text, "charges", strconv.Itoa(q.Charges), "name", " ")
	}
	text = changed(text, "role", quote(old.Quick.Role), quote(q.Role), "charges", " ")
	text = changed(text, "keywords", keywordList(old.Quick.Keywords), keywordList(q.Keywords), "charges", " ")
	text = changed(text, "on_use", before, body, "charges", " ")
	if q.Kind != "adventurer" {
		return text, nil
	}
	return set(old.Lua, "ability", strings.TrimPrefix(text, table), "name", " "), nil
}

// A blank description is allowed. The game then generates it from the deeds.
func (q quickAction) validate() error {
	if q.Charges < 1 || q.Charges > 99 || len(q.Does) == 0 {
		return errors.New("choose 1 to 99 charges and add an action")
	}
	if q.Kind != "item" && strings.TrimSpace(q.Name) == "" {
		return errors.New("give the ability a name")
	}
	return nil
}
