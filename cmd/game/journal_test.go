package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Tests have keys of their own, so the shipped ones can change freely.
func testKeys(t *testing.T) binding.Set {
	t.Helper()
	data, err := os.ReadFile("testdata/controls.lua")
	check.NoError(t, err)
	binds, err := binding.Load(fstest.MapFS{"ui/controls.lua": {Data: data}})
	check.NoError(t, err)
	return binds
}

func sandboxGame(t *testing.T) *app {
	t.Helper()
	content, err := engine.Load(os.DirFS("../../testdata/core"))
	if err != nil {
		t.Fatal(err)
	}
	kit, err := newKit(os.DirFS("../../assets/look"))
	if err != nil {
		t.Fatal(err)
	}
	a := &app{slot: journal{dir: t.TempDir()}, content: content, seed: 7}
	a.kit = kit
	a.binds = testKeys(t)
	return a
}

// The checkpoint is durable before the first animation finishes. Compare
// Continue from disk with the result of skipping straight to the decision.
func TestSkipAndContinue(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	a.useRoom(a.view.Stacks[1].ID)
	a.skip()
	b := a.view.Combat
	a.release(zone{kind: "die", id: b.Rolls[3].ID}, zone{kind: "card", id: b.Hand[0].ID})
	a.click(zone{kind: "foe", id: b.Foes[0].ID})
	if a.err != nil || len(a.steps) == 0 {
		t.Fatal("no queued hit", a.err)
	}
	saved, err := openJournal(a.slot.dir, a.content)
	if err != nil || saved.saved == nil {
		t.Fatal(err)
	}
	a.skip()
	if !reflect.DeepEqual(a.view, saved.saved.View()) || a.view.Combat.Foes[0].HP != 0 {
		t.Fatal("skip and Continue disagree")
	}
	if err := verify(a.content, filepath.Join(a.slot.dir, "current.json")); err != nil {
		t.Fatal(err)
	}
}

func TestNewRunPreservesDamagedSlot(t *testing.T) {
	a := sandboxGame(t)
	path := filepath.Join(a.slot.dir, "current.json")
	old := []byte("interrupted")
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	slot, err := openJournal(a.slot.dir, a.content)
	if err != nil || slot.warning == "" || slot.saved != nil {
		t.Fatal("expected warning", err)
	}
	a.slot = slot
	a.newRun()
	files, err := filepath.Glob(filepath.Join(a.slot.dir, "previous-*.json"))
	if err != nil || len(files) != 1 {
		t.Fatal("missing backup", err)
	}
	backup, err := os.ReadFile(files[0])
	if err != nil || !bytes.Equal(backup, old) {
		t.Fatal("wrong backup", err)
	}
}

// The menu must offer spent owners too. Its row points to the same owned
// die after a save and only that die is absent on the repayment turn.
func TestLoanByOwner(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	a.useRoom(a.view.Stacks[1].ID)
	a.skip()
	b := a.view.Combat
	die := a.view.Dice[3].ID
	a.release(zone{kind: "die", id: b.Rolls[3].ID}, zone{kind: "card", id: b.Hand[0].ID})
	a.click(zone{kind: "foe", id: b.Foes[0].ID})
	a.skip()
	a.click(zone{kind: "loan"})
	if a.panel != "loan" {
		t.Fatal("missing chooser")
	}
	a.click(zone{kind: "borrow", id: die})
	a.skip()
	rolls := a.view.Combat.Rolls
	if len(rolls) != 4 || rolls[3].Die != die {
		t.Fatal("wrong loan")
	}
	a.act("end", 0)
	a.skip()
	if a.available("borrow") || len(a.view.Combat.Rolls) != 3 {
		t.Fatal("debt missing")
	}
	if err := verify(a.content, filepath.Join(a.slot.dir, "current.json")); err != nil {
		t.Fatal(err)
	}
}

// Prefetched resources belong to the current visible table. No GPU access
// is needed to check that a departed scene stops pinning its source images.
func TestSceneWorkingSet(t *testing.T) {
	a := sandboxGame(t)
	a.newRun()
	a.kit.wanted["departed"] = true
	a.useRoom(a.view.Stacks[1].ID)
	a.skip()
	a.kit.prepareTable(a.view)
	if a.kit.wanted["departed"] || !a.kit.wanted["cards/jab"] {
		t.Fatal("stale or missing art")
	}
	a.kit.finishRun()
	if len(a.kit.wanted) > 0 {
		t.Fatal("retained old table")
	}
}
