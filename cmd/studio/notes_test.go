package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

func folder(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	pack := project{home}.pack()
	check.NoError(t, os.MkdirAll(filepath.Dir(pack), 0o755))
	check.NoError(t, os.WriteFile(pack, []byte("return {}"), 0o644))
	return home
}

func TestFindingTheProject(t *testing.T) {
	first, notes, elsewhere := folder(t), t.TempDir(), t.TempDir()
	t.Chdir(elsewhere)
	s := &server{notes: notes}
	s.findProject()
	if now := ask(t, s, "GET"); !now.Lost || now.CanChoose {
		t.Errorf("it can't know where the project is, but got %+v", now)
	}
	s.choose = func() (string, error) { return elsewhere, nil }
	if now := ask(t, s, "POST"); !strings.Contains(now.Problem, "isn't the Knifedrop folder") {
		t.Errorf("that's the wrong folder, but got %+v", now)
	}
	s.choose = func() (string, error) { return first, nil }
	if now := ask(t, s, "POST"); now.Problem != "" || now.Lost {
		t.Errorf("got %+v", now)
	}
	again := &server{notes: notes}
	again.findProject()
	if again.project.home != first {
		t.Errorf("it should remember %s, but got %q", first, again.project.home)
	}
}

// Studio edits one file. It says so, and doesn't claim that this is the wrong folder. It also
// doesn't open an older copy that it remembers, because you could save to that by mistake.
func TestCoreInManyFiles(t *testing.T) {
	home, older, notes := folder(t), folder(t), t.TempDir()
	check.NoError(t, (&server{notes: notes}).useProject(older))
	check.NoError(t, os.WriteFile(project{home}.pack(), []byte(`return {files={"cards.lua"}}`), 0o644))
	t.Chdir(home)
	s := &server{notes: notes}
	s.findProject()
	now := ask(t, s, "GET")
	check.ErrorIf(t, !now.Lost || !strings.Contains(now.Problem, "several files"), "got %+v", now)
}

// It can't tell from core.lua alone if the list there has a mistake in it.
func TestManyFilesWithABrokenIndex(t *testing.T) {
	home := folder(t)
	check.NoError(t, os.WriteFile(project{home}.pack(), []byte(`return {files={"cards.lua"`), 0o644))
	addCards(t, home)
	err := (&server{notes: t.TempDir()}).useProject(home)
	check.ErrorIf(t, !errors.Is(err, errManyFiles), "got %v", err)
}

// Someone can split Core while Studio has it open. Saving would lose the list of files.
func TestSplittingAnOpenPack(t *testing.T) {
	home := folder(t)
	p := project{home}
	check.NoError(t, (&server{notes: t.TempDir()}).useProject(home))
	index := []byte(`return {files={"cards.lua"}}`)
	check.NoError(t, os.WriteFile(p.pack(), index, 0o644))
	addCards(t, home)
	_, err := p.answer(edit{Action: "open"})
	check.ErrorIf(t, !errors.Is(err, errManyFiles), "open: got %v", err)
	whole, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	_, err = p.answer(edit{Action: "save", Source: string(whole), Revision: checkpoint.Revision(index)})
	check.ErrorIf(t, !errors.Is(err, errManyFiles), "save: got %v", err)
	now, err := os.ReadFile(p.pack())
	check.NoError(t, err)
	check.ErrorIf(t, string(now) != string(index), "it saved over the list of files")
}

func addCards(t *testing.T, home string) {
	t.Helper()
	name := filepath.Join(filepath.Dir(project{home}.pack()), "cards.lua")
	check.NoError(t, os.WriteFile(name, []byte("return {}"), 0o644))
}

func TestChangingYourMind(t *testing.T) {
	s := &server{notes: t.TempDir(), choose: func() (string, error) { return "", nil }}
	if now := ask(t, s, "POST"); now.Problem != "" || !now.Lost {
		t.Errorf("got %+v", now)
	}
}

func TestFingerprint(t *testing.T) {
	files := fstest.MapFS{}
	for _, folder := range madeFrom {
		files[folder+"/a.go"] = &fstest.MapFile{Data: []byte("a")}
	}
	before, err := fingerprint(files)
	if err != nil {
		t.Fatal(err)
	}
	for name, matters := range map[string]bool{"engine/b.go": true, "cmd/studio/web/page.js": true, "engine/a_test.go": false, "engine/notes.md": false} {
		files[name] = &fstest.MapFile{Data: []byte("b")}
		if after, _ := fingerprint(files); (after != before) != matters {
			t.Errorf("changing %s: got %s, and it was %s", name, after, before)
		}
		delete(files, name)
	}
}

func TestOldApps(t *testing.T) {
	defer func() { built = "" }()
	code := os.DirFS("../..")
	now, err := fingerprint(code)
	if err != nil {
		t.Fatal(err)
	}
	for made, want := range map[string]bool{"": false, now: false, "something else": true} {
		if built = made; isOld(code) != want {
			t.Errorf("built from %q: got %t", made, !want)
		}
	}
}

// If Studio starts using another package, its fingerprint has to cover that too.
func TestFingerprintCoversEverything(t *testing.T) {
	list, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	var uses []string
	for _, name := range strings.Fields(string(list)) {
		if folder, ok := strings.CutPrefix(name, "knifedrop/"); ok {
			uses = append(uses, folder)
		}
	}
	slices.Sort(uses)
	if !slices.Equal(uses, madeFrom) {
		t.Errorf("Studio is made from %v, but its fingerprint covers %v", uses, madeFrom)
	}
}
