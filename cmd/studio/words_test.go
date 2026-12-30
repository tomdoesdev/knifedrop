package main

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

func sampleIcon(t *testing.T, width int) []byte {
	t.Helper()
	var data bytes.Buffer
	check.NoError(t, png.Encode(&data, image.NewNRGBA(image.Rect(0, 0, width, 12))))
	return data.Bytes()
}

func testWord(t *testing.T, b *builder, id string) wordEntry {
	t.Helper()
	p, err := b.everything()
	check.NoError(t, err)
	for _, entry := range p.Words.Entries {
		if entry.Word.ID == id && !entry.Locked {
			return entry
		}
	}
	t.Fatalf("missing editable placeholder %s", id)
	return wordEntry{}
}

// An import belongs to the project. Reusing or removing the definition
// must never overwrite the image, which may still have other readers.
func TestPlaceholderImportAndReferences(t *testing.T) {
	b := tryOut(t)
	check.NoError(t, os.MkdirAll(filepath.Join(b.home, pictures), 0o755))
	data := sampleIcon(t, 16)
	w := wordChange{Draft: sim.Placeholder{ID: "test_glyph", Name: "Glyph", Fallback: "fire"}, PNG: append(bytes.Clone(data), []byte("extra")...)}
	_, err := b.saveWord(w, "")
	check.NoError(t, err)
	entry := testWord(t, b, w.Draft.ID)
	file := filepath.Join(b.home, pictures, entry.Word.Image+".png")
	stored, err := os.ReadFile(file)
	check.NoError(t, err)
	check.ErrorIf(t, !bytes.Equal(stored, data), "unexpected PNG data")
	w.Draft.ID = "test_also"
	_, err = b.saveWord(w, "")
	check.NoError(t, err)
	check.ErrorIf(t, testWord(t, b, w.Draft.ID).Word.Image != entry.Word.Image, "import not reused")
	cards := filepath.Join(b.folder, "cards/test_memories.lua")
	put(t, cards, strings.Replace(testMemories, "Draw {bonus}.", "Draw {bonus}. {test_glyph}", 1))
	remove := wordChange{Draft: entry.Word, Remove: true}
	_, err = b.saveWord(remove, entry.Was)
	check.ErrorIf(t, err == nil, "removed a placeholder in a critical caption")
	put(t, cards, testMemories)
	_, err = b.saveWord(remove, entry.Was)
	check.NoError(t, err)
	_, err = os.Stat(file)
	check.NoError(t, err)
}

func TestPlaceholderSaveConflicts(t *testing.T) {
	b := tryOut(t)
	w := wordChange{Draft: sim.Placeholder{ID: "test_count", Name: "First hit", Fallback: "?", When: "on_blow", Formula: sim.Formula{Value: "size", Times: 1, Divide: 2, RoundUp: true, Add: 2, Cap: 100}}}
	_, err := b.saveWord(w, "")
	check.NoError(t, err)
	first := testWord(t, b, w.Draft.ID)
	check.ErrorIf(t, w.Draft != first.Word, "lost formula %+v", first.Word)
	_, err = b.saveWord(w, "")
	check.ErrorIf(t, err == nil, "accepted duplicate")
	w.Draft.Add = 3
	_, err = b.saveWord(w, first.Was)
	check.NoError(t, err)
	second := testWord(t, b, w.Draft.ID)
	check.ErrorIf(t, second.Word.Add != 3, "lost edit")
	_, err = b.saveWord(wordChange{Draft: first.Word, Remove: true}, first.Was)
	check.ErrorIf(t, err == nil, "stale removal succeeded")
	// A manual note inside a declaration must lock the block even when
	// someone submits a fresh request using its exact original text.
	text := strings.Replace(second.Was, "value =", "-- keep this note\n  value =", 1)
	put(t, filepath.Join(b.folder, wordFile), text)
	_, err = b.saveWord(w, text)
	check.ErrorIf(t, err == nil || read(t, b, wordFile) != text, "changed a manual declaration")
}

func TestInvalidPlaceholderArt(t *testing.T) {
	b := tryOut(t)
	// The project copy may already have placeholders. A failed import
	// must neither create the file nor change any existing declarations.
	path := filepath.Join(b.folder, wordFile)
	before, readErr := os.ReadFile(path)
	if !os.IsNotExist(readErr) {
		check.NoError(t, readErr)
	}
	root := filepath.Join(b.home, pictures)
	check.NoError(t, os.MkdirAll(root, 0o755))
	w := wordChange{Draft: sim.Placeholder{ID: "test_glyph", Name: "Glyph", Fallback: "fire"}}
	for _, id := range []string{"coins/missing", "inline/../../abc", "cards/jab"} {
		w.Draft.Image = id
		_, err := b.saveWord(w, "")
		check.ErrorIf(t, err == nil, "accepted unavailable image %s", id)
	}
	w.Draft.Image = ""
	for _, raw := range [][]byte{[]byte("bad"), sampleIcon(t, 513), make([]byte, maxIconSize+1)} {
		w.PNG = raw
		_, err := b.saveWord(w, "")
		check.ErrorIf(t, err == nil, "accepted bad image")
	}
	external := t.TempDir()
	check.NoError(t, os.Symlink(external, filepath.Join(root, "inline")))
	w.PNG = sampleIcon(t, 12)
	_, err := b.saveWord(w, "")
	check.ErrorIf(t, err == nil, "followed linked import folder")
	children, err := os.ReadDir(external)
	check.NoError(t, err)
	check.ErrorIf(t, len(children) != 0, "published art outside project")
	after, err := os.ReadFile(path)
	if os.IsNotExist(readErr) {
		check.ErrorIf(t, !os.IsNotExist(err), "wrote invalid declaration")
	} else {
		check.NoError(t, err)
		check.ErrorIf(t, !bytes.Equal(before, after), "changed existing declarations")
	}
}
