package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"knifedrop/sim"
)

// Both standalone auras and a rule's "New status" attachment use these
// settings. An absent Effects list means an older draft which never
// edited associations. An explicit empty list removes all named effects.
type statusDraft struct {
	ID, Role, More string
	Tags           []string
	Max, Turns     int
	Hidden         bool
	Effects        []strength
	Inline         bool      // derived from compiled hooks, never trusted on write
	Paired         bool      // its name belongs to both entries and its strength is fixed
	EffectsLocked  bool      // a calculated or ambiguous Lua table
	Effect         string    `json:",omitempty"` // single-effect drafts before Studio's list editor
	Strength       int       `json:",omitempty"`
	Marker         bool      // derived, for the editor
	Ends           sim.Until // preserve special endings written in Lua
}

// A shorthand status shares its name and revision with the outer effect.
// Only its nested settings belong to the aura editor.
func (b block) pairedAura() bool { return strings.HasPrefix(b.text, "effect") && b.value("aura") != "" }

func (b block) auraSettings() (block, bool) {
	if !b.pairedAura() {
		return b, true
	}
	body := b.value("aura")
	if !literalTable(b, "aura") {
		return block{}, false
	}
	inner := again(table + body)
	return inner, inner.plainKeys()
}

// Read the effective values, including defaults, so opening and resaving
// a handwritten definition doesn't materialize its omitted fields.
func auraEntry(cat *sim.Catalog, id string, b block) effectEntry {
	a := sim.AuraID(id).Kind(cat)
	status := &statusDraft{
		ID: id, Paired: b.pairedAura(), Tags: a.Tags(), Role: string(a.Role), Max: a.MaxStacks, Turns: a.Usual().Turns,
		More: a.Reapplication(), Hidden: a.Hidden, Marker: a.Marker(), Ends: a.Usual().Until,
	}
	settings, ok := b.auraSettings()
	status.Effects, status.Inline, status.EffectsLocked = auraEffects(a, settings)
	status.EffectsLocked = status.Paired || status.EffectsLocked
	e := effectEntry{File: b.file, Lua: b.text, effectDraft: effectDraft{ID: "aura:" + id, Name: a.Name, Text: a.Text, Status: status}}
	e.TagsLocked = !ok || !editableTags(settings, status.Tags)
	if !ok {
		e.Locked = "These aura settings are computed in Lua."
	} else if _, err := roleIn(settings.value("role")); err != nil {
		e.Locked = "This role is computed in Lua."
	}
	return e
}

// Resolve the block from the current workspace, never from client text.
// The prefixed shelf key keeps an effect and its namesake aura distinct.
func (w effectWorkspace) planAura(req workshopRequest) (string, error) {
	d, s := req.Draft, *req.Draft.Status
	if d.ID != "aura:"+s.ID || d.Quick != nil || req.Attach.Kind != "" {
		return "", errCode
	}
	if req.Original == "" {
		return w.newAura(s, d.Name)
	}
	all, err := findBlocks(w.files, "aura")
	if err != nil {
		return "", err
	}
	b, ok := all[s.ID]
	if !ok || !sim.AuraID(s.ID).Known(w.catalog) || b.text != req.Original {
		return "", errMoved
	}
	old := auraEntry(w.catalog, s.ID, b)
	text, err := s.write(d.Name, old)
	if err != nil {
		return "", err
	}
	substitute(w.files, b, text)
	return text, nil
}

// Check IDs before using them as Lua keys. A debug overlay can reference
// game auras, but must never shadow or overwrite them.
func (w effectWorkspace) checkNewAura(s statusDraft) error {
	if !effectID.MatchString(s.ID) || len(s.ID) > 96 || strings.HasPrefix(s.ID, "debug_") != w.debug {
		return errors.New("use a lowercase aura ID with the debug_ prefix only in debug content")
	}
	if sim.AuraID(s.ID).Known(w.catalog) || s.ID == string(sandboxAura) {
		return errors.New("this aura ID is already in use")
	}
	if len(s.Effects) == 0 && !s.Hidden {
		return errors.New("choose an effect or hide this marker from players")
	}
	return nil
}

// Both an old single-effect draft and a new list use the same checks and
// are recompiled against the actual catalog before a write.
func (w effectWorkspace) newAura(s statusDraft, name string) (string, error) {
	if s.Effect != "" {
		if s.Effects != nil {
			return "", errCode
		}
		s.Effects = []strength{{s.Effect, s.Strength}}
	}
	if err := w.checkNewAura(s); err != nil {
		return "", err
	}
	if err := s.validate(name, statusDraft{}); err != nil {
		return "", err
	}
	text, err := patchTags(s.definition(name), nil, s.Tags)
	if err != nil {
		return "", err
	}
	appendDefinition(w.files, "editor_effects.lua", text)
	return text, nil
}

func (s statusDraft) definition(name string) string {
	fields := []string{"id = " + quote(s.ID)}
	for _, f := range s.fields(name) {
		if f.value != "" {
			fields = append(fields, f.key+" = "+f.value)
		}
	}
	if len(s.Effects) > 0 {
		fields = append(fields, "effects = "+effectTable(s.Effects))
	}
	return "aura { " + strings.Join(fields, ", ") + " }"
}

// Older handwritten statuses can have larger limits than the form offers.
// Keep those intact when changing unrelated fields.
func (s statusDraft) validate(name string, was statusDraft) error {
	switch {
	case strings.TrimSpace(name) == "":
		return errors.New("give the aura a name")
	case s.Max < 1 || s.Max > max(99, was.Max), s.Turns < 0 || s.Turns > max(99, was.Turns):
		return errors.New("use 1 to 99 stacks and 0 to 99 turns")
	case len(s.Effects) == 0 && !s.Hidden && !was.Inline:
		return errors.New("add an effect or hide this marker from players")
	}
	return validateAuraEffects(s.Effects, was)
}

type auraField struct{ key, value string }

// Always compare the same ordered fields. Missing lasts means unlimited
// duration, and a missing hidden flag preserves the visible default.
func (s statusDraft) fields(name string) []auraField {
	var lasts, hidden string
	if s.Turns > 0 {
		lasts = strconv.Itoa(s.Turns)
	}
	if s.Hidden {
		hidden = "true"
	}
	return []auraField{{"name", quote(name)}, {"role", quote(s.Role)}, {"more", quote(s.More)},
		{"max_stacks", strconv.Itoa(s.Max)}, {"lasts", lasts}, {"hidden", hidden}}
}

// Change literal fields independently. A calculated duration, for example,
// must survive a role edit and cannot silently become a fixed number.
func (s statusDraft) write(name string, old effectEntry) (string, error) {
	if old.Locked != "" || s.Effect != "" {
		return "", errCode
	}
	if s.Effects == nil {
		s.Effects = old.Status.Effects
	}
	if err := s.validate(name, *old.Status); err != nil {
		return "", err
	}
	if b := again(old.Lua); b.pairedAura() {
		return s.writePaired(name, old, b)
	}
	text, err := s.patch(name, old)
	if err != nil {
		return "", err
	}
	text, err = patchTags(text, old.Status.Tags, s.Tags)
	if err != nil {
		return "", err
	}
	return patchAuraEffects(text, old.Status.Effects, s.Effects)
}

// Patch the two scopes separately so a change to aura tags or lifetime
// cannot replace the effect's tags, hook or comments.
func (s statusDraft) writePaired(name string, old effectEntry, b block) (string, error) {
	settings, ok := b.auraSettings()
	if !ok {
		return "", errCode
	}
	text := b.text
	if name != old.Name {
		if !simpleFieldKey(b, "name") || unquoted(b.value("name")) != old.Name {
			return "", errCode
		}
		text = set(text, "name", quote(name), "id", " ")
	}
	old.Lua = settings.text
	body, err := s.patch(old.Name, old)
	if err != nil {
		return "", err
	}
	body, err = patchTags(body, old.Status.Tags, s.Tags)
	if err != nil {
		return "", err
	}
	return set(text, "aura", strings.TrimPrefix(body, table), "name", " "), nil
}

// Preserve omitted defaults and neighboring Lua exactly, including the
// expression for a field which wasn't touched by this edit.
func (s statusDraft) patch(name string, old effectEntry) (string, error) {
	text := old.Lua
	before := old.Status.fields(old.Name)
	for i, f := range s.fields(name) {
		if f.value == before[i].value {
			continue
		}
		if !editableLiteral(again(text).value(f.key)) {
			return "", fmt.Errorf("%s is computed in Lua", f.key)
		}
		text = changed(text, f.key, before[i].value, f.value, "name", " ")
	}
	return text, nil
}

func editableLiteral(source string) bool {
	if source == "" {
		return true
	}
	node, err := expression(source)
	return err == nil && dataOnly(node)
}
