package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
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
