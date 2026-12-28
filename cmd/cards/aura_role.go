package main

import (
	"maps"
	"testing/fstest"

	"knifedrop/sim"
)

// An aura may include handwritten effects. Edit only the role field so
// designers don't need to rewrite its hooks or attach a second effect.
type auraRole struct{ ID, Role string }

func auraEntry(cat *sim.Catalog, id string, b block) effectEntry {
	a := sim.AuraID(id).Kind(cat)
	status := &auraRole{ID: id, Role: string(a.Role)}
	e := effectEntry{File: b.file, Lua: b.text, effectDraft: effectDraft{ID: "aura:" + id, Name: a.Name, Text: a.Text, Status: status}}
	if _, err := roleIn(b.value("role")); err != nil {
		e.Locked = "This role is computed in Lua."
	}
	return e
}

// Resolve the block from the current workspace, never from client text.
func (w effectWorkspace) planAuraRole(req workshopRequest) (fstest.MapFS, string, error) {
	s := req.Draft.Status
	all, err := findBlocks(w.files, "aura")
	if err != nil {
		return nil, "", err
	}
	b, ok := all[s.ID]
	if !ok || b.text != req.Original {
		return nil, "", errMoved
	}
	old := auraEntry(w.catalog, s.ID, b)
	if req.Draft.ID != old.ID || old.Locked != "" {
		return nil, "", errCode
	}
	text := changed(b.text, "role", quote(old.Status.Role), quote(s.Role), "name", " ")
	files := maps.Clone(w.files)
	substitute(files, b, text)
	return files, text, nil
}
