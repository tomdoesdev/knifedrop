package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func project(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, contentFolder), 0o755); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestFindingTheProject(t *testing.T) {
	first, notes, elsewhere := project(t), t.TempDir(), t.TempDir()
	t.Chdir(elsewhere)
	s := &server{notes: notes}
	s.findProject()
	if a := s.answer(question{Do: "cards"}); !a.Lost {
		t.Errorf("it can't know where the project is, but got %+v", a)
	}
	s.choose = func() (string, error) { return elsewhere, nil }
	if a := s.answer(question{Do: "choose"}); !strings.Contains(a.Error, "isn't the Knifedrop folder") {
		t.Errorf("that's the wrong folder, but got %+v", a)
	}
	s.choose = func() (string, error) { return first, nil }
	if a := s.answer(question{Do: "choose"}); a.Error != "" || a.Lost {
		t.Errorf("got %+v", a)
	}
	again := &server{notes: notes}
	again.findProject()
	if b := again.builder.Load(); b == nil || b.home != first {
		t.Errorf("it should remember %s, but got %+v", first, b)
	}
}

func TestChangingYourMind(t *testing.T) {
	s := &server{notes: t.TempDir(), choose: func() (string, error) { return "", nil }}
	if a := s.answer(question{Do: "choose"}); a.Error != "" || !a.Lost {
		t.Errorf("got %+v", a)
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
	for name, matters := range map[string]bool{"sim/b.go": true, "cmd/studio/web/page.js": true, "sim/a_test.go": false, "sim/notes.md": false} {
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

// If the builder starts using another package, its fingerprint has to cover that too.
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
		t.Errorf("the builder is made from %v, but its fingerprint covers %v", uses, madeFrom)
	}
}
