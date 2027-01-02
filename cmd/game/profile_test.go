package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/game/internal/binding"
	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
	"knifedrop/session"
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
	a := &app{slot: profile{dir: t.TempDir()}, content: content, seed: 7}
	t.Cleanup(func() { check.NoError(t, a.slot.close()) })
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
	saved := reopenProfile(t, a)
	check.FatalIf(t, saved.continuing() == nil, "missing Continue")
	a.skip()
	if !reflect.DeepEqual(a.view, saved.continuing().View()) || a.view.Combat.Foes[0].HP != 0 {
		t.Fatal("skip and Continue disagree")
	}
	if err := verify(a.content, filepath.Join(exported(t, a), "current.json")); err != nil {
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
	slot, err := openProfile(a.slot.dir, a.content)
	if err != nil || slot.Warning == "" || slot.continuing() != nil {
		t.Fatal("expected warning", err)
	}
	a.slot = slot
	a.newRun()
	files, err := filepath.Glob(filepath.Join(exported(t, a), "previous-*.json"))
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
	if err := verify(a.content, filepath.Join(exported(t, a), "current.json")); err != nil {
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

// Verify through the same read-only snapshot that external tools receive.
func exported(t *testing.T, a *app) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "export")
	check.NoError(t, session.Export(a.slot.dir, dir))
	return dir
}

// A second window owns its own database connection, even for a read
// that only checks the durable state before playback.
func reopenProfile(t *testing.T, a *app) profile {
	t.Helper()
	s, err := openProfile(a.slot.dir, a.content)
	check.NoError(t, err)
	t.Cleanup(func() { check.NoError(t, s.close()) })
	return s
}

// A conflicting move must offer a way back into the newer game, without
// retrying a command that was chosen against a different board.
func TestReloadCompetingWindow(t *testing.T) {
	a := tableGame(t)
	other := reopenProfile(t, a)
	check.NoError(t, other.Start(a.content.First(22)))
	a.commit(a.run.Choices()[0])
	check.FatalIf(t, !a.needsReload() || a.run.MoveCount() != 0, "stale move: %v", a.failure)
	a.in = input{keys: []ebiten.Key{ebiten.KeyEnter}}
	a.recoverInput()
	check.NoError(t, a.failure)
	check.FatalIf(t, a.run != nil || a.slot.continuing() == nil, "missing Continue after reload")
	a.resume()
	check.ErrorIf(t, a.run.Recording().Start.Seed != 22 || a.run.MoveCount() != 0, "stale command repeated")
}

// Failed startup can be retried from the packaged game without exposing
// the New run action against an uninspected profile.
func TestReloadAfterFailedOpen(t *testing.T) {
	a := sandboxGame(t)
	dir := a.slot.dir
	path := filepath.Join(dir, "chapters.json")
	check.NoError(t, os.WriteFile(path, []byte("broken"), 0600))
	a.loadSession(dir, false)
	check.FatalIf(t, a.failure == nil || !a.needsReload(), "missing startup error")
	a.in = input{keys: []ebiten.Key{ebiten.KeyEnter}}
	a.recoverInput()
	check.FatalIf(t, a.failure == nil || a.slot.Slot != nil, "discarded the unreadable profile")
	check.NoError(t, os.WriteFile(path, []byte(`["vault"]`), 0600))
	a.recoverInput()
	check.NoError(t, a.failure)
	check.ErrorIf(t, a.slot.Slot == nil || len(a.starts()) != 4, "reload lost earned chapters")
}

// KDH owns its own log. A stale log may never trigger a profile reload.
func TestRemoteFailureStaysRemote(t *testing.T) {
	a := app{remote: &remote{}, failure: checkpoint.ErrChanged}
	check.ErrorIf(t, a.needsReload(), "tried to open a player save from KDH")
}

// Drive actual pointer frames through the modal. Storage contention itself is
// covered by the session tests, so this package needs no database driver.
func TestRetryRequiresConfirmation(t *testing.T) {
	a := tableGame(t)
	a.failure = os.ErrDeadlineExceeded
	a.retryMove = a.run.Choices()[0]
	a.area("retry", 0, 705, 637, 510, 96)
	press := input{x: 960, y: 685, pressed: true}
	release := input{x: 960, y: 685, released: true}
	for _, in := range []input{release, {pressed: true}, {released: true}, press, {released: true}, {pressed: true}, release} {
		check.NoError(t, a.tick(in))
		check.FatalIf(t, a.failure == nil || a.run.MoveCount() != 0, "unconfirmed retry on %+v", in)
	}
	check.NoError(t, a.tick(press))
	release.keys = []ebiten.Key{ebiten.KeyEnter}
	check.NoError(t, a.tick(release))
	check.NoError(t, a.failure)
	disk := reopenProfile(t, a)
	check.ErrorIf(t, a.run.MoveCount() != 1 || disk.Run.MoveCount() != 1, "retry did not commit exactly once")
}

// A stale revision takes precedence even when a pending move is present.
func TestReloadNoticeClick(t *testing.T) {
	a := tableGame(t)
	a.failure = session.ErrUncertain
	a.retryMove = a.run.Choices()[0]
	a.area("retry", 0, 705, 637, 510, 96)
	check.NoError(t, a.tick(input{x: 960, y: 685, pressed: true}))
	check.NoError(t, a.tick(input{x: 960, y: 685, released: true}))
	check.NoError(t, a.failure)
	check.ErrorIf(t, a.run != nil || a.slot.Run.MoveCount() != 0 || a.preview != nil || a.movesOf != nil || a.forecasts != nil, "reload retained old decision")
}
