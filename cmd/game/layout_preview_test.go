package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
)

// No save folder should be needed to inspect an interface or reload a theme.
func TestPreviewNeverOpensJournal(t *testing.T) {
	a := sandboxGame(t)
	dir := filepath.Join(t.TempDir(), "unopened")
	if err := a.loadSession(dir, true); err != nil {
		t.Fatal(err)
	}
	for i := range samples {
		a.sample(i)
		a.click(zone{kind: "leave"})
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) || a.slot.Slot != nil || a.run != nil {
		t.Fatal("preview opened journal")
	}
}

// A preview can recover from an invalid edit with one more reload.
// It must never reach journal.Decide, even via a focused button.
func TestPreviewReload(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	a.sample(0)
	files := previewFiles(t)
	a.reloadLayouts(files)
	a.area("claim", 1, 1, 1, 150, 80)
	a.focusControls(0)
	a.dialogueDo(binding.Next)
	a.dialogueDo(binding.Confirm)
	if a.run != nil || a.view.Decision != engine.Reward || a.layoutDemo.notice == "" {
		t.Fatal("preview reached the game")
	}
	raw := files["ui/dialogues.lua"].Data
	files["ui/dialogues.lua"].Data = replaceFixture(t, raw, "beside_hero", "typo")
	a.reloadLayouts(files)
	if !strings.Contains(a.layoutDemo.problem, "anchor.region") || a.kit.dialogues["reward"].Anchor.Region != "beside_hero" {
		t.Fatal(a.layoutDemo.problem)
	}
	files["ui/dialogues.lua"].Data = replaceFixture(t, raw, "beside_hero", "play_area")
	a.reloadLayouts(files)
	if a.layoutDemo.problem != "" || a.kit.dialogues["reward"].Anchor.Region != "play_area" || a.nav.kind != "" {
		t.Fatal("reload failed")
	}
}

// A layout-only change can relocate Equipment without rebuilding or
// starting another run, and should clear its old hit targets.
func TestMoveEquipmentOnReload(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	files := previewFiles(t)
	layout := files["ui/dialogues.lua"]
	layout.Data = replaceFixture(t, layout.Data, `point = "right", x = -32`, `point = "center"`)
	a.area("close", 0, 100, 100, 200, 50)
	a.reloadLayouts(files)
	s := a.kit.dialogues["equipment"]
	x, _, k := s.Compose(3).Place(s.Anchor, a.region(s.Anchor.Region))
	if a.layoutDemo.problem != "" || len(a.zones) != 0 || x+k*float64(s.Width)/2 != wide/2 {
		t.Fatal("Equipment did not move to the centre", a.layoutDemo.problem)
	}
}

// A successful reload should let an author continue editing a comparison
// without navigating back through every page or switching to another copy.
func TestPreviewReflowsInspectedCard(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	a.sample(len(samples) - 2)
	a.click(zone{kind: "page", id: 1})
	last := a.view.Deck[len(a.view.Deck)-1]
	a.click(zone{kind: "improve", id: last.ID})
	files := previewFiles(t)
	grid := files["ui/collections.lua"]
	grid.Data = replaceFixture(t, grid.Data, "columns = 4", "columns = 2")
	a.reloadLayouts(files)
	if a.layoutDemo.problem != "" || a.inspectedCard().ID != last.ID {
		t.Fatal("comparison lost", a.layoutDemo.problem)
	}
	a.click(zone{kind: "back"})
	if a.page != 2 || !a.highlighted("improve", last.ID) {
		t.Fatal("wrong return page")
	}
}

// Edit known test assets in memory. Production Lua can change typography,
// labels and anchors without breaking the invalid-input tests.
func previewFiles(t *testing.T) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{"symbols/bag.png": {}, "symbols/keepsake.png": {}}
	for _, name := range []string{"dialogues.lua", "visits.lua", "collections.lua", "inventory.lua", "themes.lua", "controls.lua"} {
		data, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		files["ui/"+name] = &fstest.MapFile{Data: data}
	}
	return files
}

// Fail at the mutation site if a fixture no longer has the named field.
func replaceFixture(t *testing.T, data []byte, from, to string) []byte {
	t.Helper()
	if !strings.Contains(string(data), from) {
		t.Fatalf("missing fixture fragment %q", from)
	}
	return []byte(strings.Replace(string(data), from, to, 1))
}

// Valid theme changes should be applied in isolation, with no dependency
// on the shipped type scale or the previous value remaining in the file.
func TestThemeReload(t *testing.T) {
	a := sandboxGame(t)
	a.layoutDemo = &layoutPreview{}
	files := previewFiles(t)
	theme := files["ui/themes.lua"]
	theme.Data = replaceFixture(t, theme.Data, "heading = 54", "heading = 60")
	a.reloadLayouts(files)
	if a.layoutDemo.problem != "" || a.kit.dialogues["reward"].Theme().Heading != 60 {
		t.Fatal("valid heading change rejected", a.layoutDemo.problem)
	}
}
