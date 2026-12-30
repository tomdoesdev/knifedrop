package session

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

// Starting afresh without visiting Continue must preserve an older game's
// bytes. Subsequent compatible starts can reuse the active slot as usual.
func TestStartArchivesIncompatibleSave(t *testing.T) {
	dir := t.TempDir()
	old, err := json.Marshal(savedRun{Run: sim.Save{Version: sim.SaveVersion - 1, Delve: &sim.Delve{}}})
	check.NoError(t, err)
	check.NoError(t, os.WriteFile(filepath.Join(dir, saveFile), old, 0600))
	for seed := range uint64(2) {
		mustClose(t, start(t, dir, seed, headless.Choice{}))
	}
	archives, err := filepath.Glob(filepath.Join(dir, "save-from-*.json"))
	check.NoError(t, err)
	if len(archives) != 1 {
		t.Fatalf("expected one preserved save, got %v", archives)
	}
	b, err := os.ReadFile(archives[0])
	check.NoError(t, err)
	if !bytes.Equal(b, old) {
		t.Error("archived save was rewritten")
	}
	s, err := Continue(testCatalog(t), dir)
	check.NoError(t, err)
	defer mustClose(t, s)
	if s.View().Row.Stacks == nil || s.Seed != 1 {
		t.Error("could not continue the new stack game")
	}
}

// Verify the player can resume a peek, including the remaining legal tool
// actions. Only successful commands belong in the replay, pinned to a copy.
func TestRememberedStackRecording(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 11, headless.Choice{Delve: "crown"})
	_, err := s.Play(headless.Line{Stack: 1, Tool: "lantern"})
	check.NoError(t, err)
	view := s.View()
	stale := *view.Row.Stacks.Piles[0].Use
	mustClose(t, s)
	data, err := os.ReadFile(s.File)
	check.NoError(t, err)
	if bytes.Contains(data, []byte(`"shape":`)) || !bytes.Contains(data, []byte(`"source":1`)) {
		t.Fatal("missing copy identity or unexpected grid in fresh recording")
	}
	again, err := Continue(s.Catalog(), dir)
	check.NoError(t, err)
	if !reflect.DeepEqual(again.View(), view) {
		t.Fatal("resuming lost a remembered card or legal action")
	}
	_, err = again.Play(headless.Line{Stack: 1, Tool: "hook"})
	check.NoError(t, err)
	if _, err := again.Do(stale); err == nil {
		t.Fatal("stale input advanced the replacement card")
	}
	mustClose(t, again)
	data, err = os.ReadFile(again.File)
	check.NoError(t, err)
	if bytes.Count(data, []byte("\n")) != 2 {
		t.Error("failed command changed the resumed recording")
	}
}
