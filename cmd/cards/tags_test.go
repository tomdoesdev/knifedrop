package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

func taggedEffect(t *testing.T, shelf *effectShelf, id string) workshopRequest {
	t.Helper()
	for _, entry := range shelf.Entries {
		if entry.ID == id {
			r := experiment(shelf)
			r.Draft, r.Original, r.TagsOnly = entry.effectDraft, entry.Lua, entry.Locked != ""
			return r
		}
	}
	t.Fatalf("missing effect %s", id)
	return workshopRequest{}
}

// Real game blocks are edited on a copy. In particular, the similarly
// named Barbed aura grants Barbs but does not inherit its metadata.
func TestTagGameRoundTrip(t *testing.T) {
	b := workshopCopy(t)
	const path = "items/spiked_knuckles.lua"
	initial := read(t, b, path)
	shelf := shelfOf(t, b, "game")
	effect := taggedEffect(t, shelf, "barbs")
	effect.Workspace = "game"
	effect.Draft.Tags = []string{"spikes", "sharp", "spikes"}
	saveWorkshop(t, b, effect)
	aura := openAura(t, shelf, "barbed")
	aura.Workspace = "game"
	aura.Draft.Status.Tags = []string{"thorny"}
	if _, err := b.workshop(question{Do: "save effect", Workshop: aura}); !errors.Is(err, errMoved) {
		t.Fatalf("stale aura saved: %v", err)
	}
	shelf = shelfOf(t, b, "game")
	aura = openAura(t, shelf, "barbed")
	if len(aura.Draft.Status.Tags) != 0 {
		t.Fatal("inherited effect labels")
	}
	aura.Workspace = "game"
	aura.Draft.Status.Tags = []string{"thorny"}
	saveWorkshop(t, b, aura)
	cat, err := sim.Compile(b.files())
	check.NoError(t, err)
	if !slices.Equal(sim.EffectID("barbs").Tags(cat), []string{"spikes", "sharp"}) || !sim.AuraID("barbed").Kind(cat).HasTag("thorny") {
		t.Fatal("game catalog lost tags")
	}
	// A pre-tagging recovery request omits the field. Clearing needs [].
	aura = openAura(t, shelfOf(t, b, "game"), "barbed")
	aura.Workspace = "game"
	aura.Draft.Status.Tags = nil
	if len(trialOf(t, b, aura).Changes) != 0 {
		t.Fatal("legacy edit erased tags")
	}
	aura.Draft.Status.Tags = []string{}
	saveWorkshop(t, b, aura)
	effect = taggedEffect(t, shelfOf(t, b, "game"), "barbs")
	effect.Workspace = "game"
	effect.Draft.Tags = []string{}
	saveWorkshop(t, b, effect)
	if got := read(t, b, path); got != initial {
		t.Fatal("unrelated changes in original source", got)
	}
}

func TestTagScriptSafety(t *testing.T) {
	b := workshopCopy(t)
	const source = `local time = 2
effect { id="debug_tagged", name="Tagged", text="Draw",
 -- keep me
 on_turn=function(game) game:draw(1) end }
aura { id="debug_tagged", name="Tagged", lasts=time,
 tags={"computed", -- retain comment
 "literal"}, effects={debug_tagged=1} }
`
	path := filepath.Join(b.home, "scenarios/content/tagged.lua")
	put(t, path, source)
	shelf := shelfOf(t, b, "debug")
	req := taggedEffect(t, shelf, "debug_tagged")
	if !req.TagsOnly {
		t.Fatal("script unexpectedly editable")
	}
	req.Draft.Tags = []string{`bad"tag`}
	if _, err := b.workshop(question{Do: "save effect", Workshop: req}); err == nil {
		t.Fatal("saved invalid tag")
	}
	req.Draft.Tags = []string{"scripted"}
	req.Draft.Text = "injected"
	saveWorkshop(t, b, req)
	actual, err := os.ReadFile(path)
	check.NoError(t, err)
	if strings.Replace(string(actual), ` tags = { "scripted" },`, "", 1) != source {
		t.Fatal("rewrote script", string(actual))
	}
	aura := openAura(t, shelfOf(t, b, "debug"), "debug_tagged")
	aura.Draft.Status.Tags = []string{"unsafe"}
	if _, err := b.workshop(question{Do: "save effect", Workshop: aura}); err == nil {
		t.Fatal("overwrote commented field")
	}
	aura.Draft.Status.Tags = nil
	aura.Draft.Status.Hidden = true
	saveWorkshop(t, b, aura)
	if slices.Contains(shelfOf(t, b, "game").Tags["effect"], "scripted") {
		t.Fatal("debug metadata leaked into game")
	}
}

func TestTagSourceGuard(t *testing.T) {
	for _, tags := range []string{`tags = calculated`, `tags = {"a"}, tags = {"b"}`, `["tags"] = {"a"}`, `tags = {"a" .. "b"}`} {
		text := `effect {id="active", ` + tags + `, text="test"}`
		if _, err := patchTags(text, []string{"a"}, []string{"changed"}); err == nil {
			t.Errorf("overwrote %s", tags)
		}
	}
}
