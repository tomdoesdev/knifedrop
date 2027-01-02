package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

// Write a real predecessor and the exact next engine state in the old
// file format. No running player profile is opened to build the fixture.
func oldMove(t *testing.T) (*engine.Content, []byte, []byte) {
	t.Helper()
	p, err := engine.Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	r, err := p.New(p.First(7))
	check.NoError(t, err)
	before, err := r.Save()
	check.NoError(t, err)
	_, err = r.Play(r.Choices()[0])
	check.NoError(t, err)
	next, err := r.Save()
	check.NoError(t, err)
	return p, before, next
}

func pendingBytes(t *testing.T, base, next []byte) []byte {
	t.Helper()
	data, err := json.Marshal(journal{checkpoint.Revision(base), next})
	check.NoError(t, err)
	return data
}

func putFiles(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for name, b := range files {
		if b != nil {
			check.NoError(t, os.WriteFile(filepath.Join(dir, name), b, 0600))
		}
	}
}

func imported(t *testing.T, dir string, p *engine.Content) image {
	t.Helper()
	l := legacy{dir: dir, content: p}
	s, err := openStore(dir, l.load)
	check.NoError(t, err)
	check.NoError(t, s.Close())
	_, got, err := schema.verified(s.path)
	check.NoError(t, err)
	return got
}

func TestLegacyImport(t *testing.T) {
	p, old, next := oldMove(t)
	pending := pendingBytes(t, old, next)
	for _, tc := range []struct {
		name                             string
		current, journal, want, archived []byte
	}{
		{"matching", old, pending, next, nil},
		{"already published", next, pending, next, nil},
		{"empty", []byte{}, pending, next, []byte{}},
		{"damaged", []byte("wrong"), pending, next, []byte("wrong")},
		{"missing", nil, pending, next, nil},
		{"bad move", old, []byte("bad"), old, []byte("bad")},
		{"other run", old, pendingBytes(t, nil, next), old, pendingBytes(t, nil, next)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string][]byte{"current.json": tc.current, "pending.json": tc.journal, "chapters.json": []byte(`["vault","vault"]`), "previous-original.json": []byte("archive")}
			putFiles(t, dir, files)
			data := imported(t, dir, p)
			check.ErrorIf(t, !bytes.Equal(data.current, tc.want) || len(data.chapters) != 1, "incorrect progress")
			check.FatalIf(t, len(data.archives) == 0 || data.archives[0].source != "previous-original.json", "lost archive")
			if tc.archived != nil {
				check.FatalIf(t, len(data.archives) != 2 || !bytes.Equal(data.archives[1].data, tc.archived), "lost damaged bytes")
			}
			unchangedSources(t, dir, files)
			putFiles(t, dir, map[string][]byte{"current.json": []byte("stale")})
			check.NoError(t, verifyImageAfterOpen(dir, p, data))
		})
	}
}

func verifyImageAfterOpen(dir string, p *engine.Content, want image) error {
	l := legacy{dir: dir, content: p}
	s, err := openStore(dir, l.load)
	if err != nil {
		return err
	}
	return errors.Join(s.Close(), schema.verifyImage(s.path, 1, want))
}

func unchangedSources(t *testing.T, dir string, files map[string][]byte) {
	t.Helper()
	for name, b := range files {
		got, err := optional(filepath.Join(dir, name))
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(got, b) || (got == nil) != (b == nil), "changed %s", name)
	}
}

func TestImportFailure(t *testing.T) {
	p, old, _ := oldMove(t)
	for _, name := range []string{"chapters.json", "last-run.json", "previous-read-error.json", "pending.json"} {
		dir := t.TempDir()
		putFiles(t, dir, map[string][]byte{"current.json": old})
		if name == "chapters.json" {
			putFiles(t, dir, map[string][]byte{name: []byte("broken")})
		} else {
			check.NoError(t, os.Mkdir(filepath.Join(dir, name), 0700))
		}
		l := legacy{dir: dir, content: p}
		_, err := openStore(dir, l.load)
		check.ErrorIf(t, err == nil, "accepted %s", name)
		_, err = os.Stat(filepath.Join(dir, databaseFile))
		check.ErrorIf(t, !errors.Is(err, os.ErrNotExist), "installed a partial database")
		unchangedSources(t, dir, map[string][]byte{"current.json": old})
	}
}

func TestPriorSQLiteProfile(t *testing.T) {
	dir := t.TempDir()
	earlier := filepath.Join(dir, folder(engine.Format-1))
	testStore(t, earlier)
	putFiles(t, earlier, map[string][]byte{"chapters.json": []byte("[]")})
	b, err := schema.priorChapters(dir)
	check.NoError(t, err)
	check.ErrorIf(t, !slices.Equal(b, []string{"vault"}), "wrong older profile: %v", b)
}

// A failed installation must remain invisible. Only one importer may
// publish, even if two copies of the game start at once.
func TestConcurrentInstall(t *testing.T) {
	dir := t.TempDir()
	check.NoError(t, os.WriteFile(filepath.Join(dir, ".install-interrupted"), []byte("partial"), 0600))
	done := make(chan error, 2)
	calls := make(chan int, 2)
	for range 2 {
		go func() {
			s, err := openStore(dir, func() (image, error) { calls <- 1; return fixture(), nil })
			if err == nil {
				err = s.Close()
			}
			done <- err
		}()
	}
	for range 2 {
		check.NoError(t, <-done)
	}
	check.ErrorIf(t, len(calls) != 1, "imported %d times", len(calls))
}

// Reconstruct the old on-disk state without invoking the new writer.
func legacyVictory(t *testing.T) (string, *engine.Content, []byte) {
	t.Helper()
	p, src := winContent(t)
	r, err := p.New(p.First(7))
	check.NoError(t, err)
	for range 48 {
		v := r.View()
		if v.Decision == engine.Fight && v.Active.Kind == "boss" {
			break
		}
		_, err = r.Play(next(t, r))
		check.NoError(t, err)
	}
	before, err := r.Save()
	check.NoError(t, err)
	_, err = r.Play(next(t, r))
	check.NoError(t, err)
	check.FatalIf(t, r.View().Decision != engine.Victory, "expected victory")
	after, err := r.Save()
	check.NoError(t, err)
	dir := t.TempDir()
	putFiles(t, dir, map[string][]byte{"current.json": before, "pending.json": pendingBytes(t, before, after)})
	return dir, p, src
}

func TestLegacyWin(t *testing.T) {
	dir, p, src := legacyVictory(t)
	newer, err := engine.Load(fstest.MapFS{"core.lua": {Data: append(src, ' ')}})
	check.NoError(t, err)
	unknown := legacy{dir: dir, content: newer}
	pending, err := unknown.load()
	check.NoError(t, err)
	check.ErrorIf(t, pending.last != nil || len(pending.chapters) > 0, "wrong edition awarded an unlock")
	got := imported(t, dir, p)
	check.ErrorIf(t, !bytes.Equal(got.current, pending.current) || len(got.chapters) != 1 || got.last == nil, "missing victory")
	check.NoError(t, verifyImageAfterOpen(dir, p, got))
}

func TestImportArchiveAndRecording(t *testing.T) {
	p, b, _ := oldMove(t)
	dir := t.TempDir()
	putFiles(t, dir, map[string][]byte{"last-run.json": []byte("broken"), "previous-bad.json": {}, "current.json": b})
	data := imported(t, dir, p)
	check.ErrorIf(t, data.last != nil || len(data.archives) != 2, "lost original files")
}
