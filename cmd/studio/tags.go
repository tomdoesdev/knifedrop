package main

import (
	"errors"
	"slices"
	"strings"

	"knifedrop/sim"
)

// A hook can be arbitrary Lua. Only its sibling tags field has to be a
// literal list, and its source must agree with the compiled definition.
func editableTags(b block, actual []string) bool {
	if !simpleFieldKey(b, "tags") {
		return false
	}
	if f, ok := b.field("tags"); ok && strings.Contains(b.text[f.from:f.to], "--") {
		return false
	}
	return sameTagList(b.value("tags"), actual)
}

func sameTagList(source string, actual []string) bool {
	items, err := itemsIn(source)
	if err != nil {
		return false
	}
	var names []string
	for _, item := range items {
		name, ok := literal(item).(string)
		if !ok {
			return false
		}
		names = append(names, name)
	}
	normalized, err := sim.DefinitionTags(names)
	return err == nil && slices.Equal(normalized, actual)
}

// Nil means a legacy draft has no edit for this field. Only an explicit
// empty list clears tags. Keep original spacing and comments on no-ops.
func patchTags(text string, previous, requested []string) (string, error) {
	if requested == nil {
		return text, nil
	}
	tags, err := sim.DefinitionTags(requested)
	if err != nil {
		return "", err
	}
	if slices.Equal(previous, tags) {
		return text, nil
	}
	b := again(text)
	if !editableTags(b, previous) {
		return "", errors.New("edit this computed or commented tag list in its Lua source")
	}
	if len(tags) == 0 {
		return remove(text, "tags"), nil
	}
	for i, tag := range tags {
		tags[i] = quote(tag)
	}
	return set(text, "tags", "{ "+strings.Join(tags, ", ")+" }", "id", " "), nil
}

// The prefix distinguishes an aura from its namesake effect. Metadata
// changes can never attach effects or create or rewrite scripts.
func (req workshopRequest) tagTarget() (string, string, []string, error) {
	d := req.Draft
	if req.Original == "" || d.Quick != nil || req.Attach.Kind != "" {
		return "", "", nil, errCode
	}
	if d.Status == nil {
		return "effect", d.ID, d.Tags, nil
	}
	if d.ID != "aura:"+d.Status.ID {
		return "", "", nil, errCode
	}
	return "aura", d.Status.ID, d.Status.Tags, nil
}

// Select the block in the current workspace and patch the server's copy.
func (w effectWorkspace) planTags(req workshopRequest) (string, error) {
	kind, id, tags, err := req.tagTarget()
	if err != nil {
		return "", err
	}
	all, err := findBlocks(w.files, kind)
	if err != nil {
		return "", err
	}
	b, found := all[id]
	if !found || b.text != req.Original {
		return "", errMoved
	}
	text, err := w.patchOwnerTags(b, kind, id, tags)
	if err != nil {
		return "", err
	}
	substitute(w.files, b, text)
	return text, nil
}

// A tags-only request may edit a locked hook, but never its logic or the
// sibling tag list on the other half of a paired definition.
func (w effectWorkspace) patchOwnerTags(b block, kind, id string, tags []string) (string, error) {
	if kind != "aura" {
		return patchTags(b.text, sim.EffectID(id).Tags(w.catalog), tags)
	}
	settings, ok := b.auraSettings()
	if !ok {
		return "", errCode
	}
	text, err := patchTags(settings.text, sim.AuraID(id).Kind(w.catalog).Tags(), tags)
	if err != nil || !b.pairedAura() {
		return text, err
	}
	return set(b.text, "aura", strings.TrimPrefix(text, table), "name", " "), nil
}
