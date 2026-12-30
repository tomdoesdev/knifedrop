package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	sourceCard    = contentFolder + "/" + cardFile
	sourceFixture = debugFolder + "/items.lua"
	overlay       = `local function define(id)
  effect { id = id, name = "First", text = "Gain block", on_turn = { block(n) } }
end
define("debug_first")
aura { id = "debug_test", name = "Test", effects = { test_spark = 1 } }
`
)

// Source editing starts at the project root, just like the desktop app.
// Use the form tests' disposable catalog with a dependent debug overlay.
func sourceProject(t *testing.T) *builder {
	t.Helper()
	b := tryOut(t)
	dir := filepath.Join(b.home, contentFolder)
	if err := os.CopyFS(dir, b.files()); err != nil {
		t.Fatal(err)
	}
	b.folder = dir
	put(t, filepath.Join(b.home, sourceFixture), overlay)
	return b
}

func openLua(t *testing.T, b *builder, name string) luaDocument {
	t.Helper()
	doc, err := b.do(question{Do: "open lua", Lua: luaSource{File: name}})
	if err != nil {
		t.Fatal(err)
	}
	return doc.(luaDocument)
}

// The source route must keep helpers, comments and whitespace byte for
// byte, even when the form would serialize the same action differently.
func TestLuaSource(t *testing.T) {
	b := sourceProject(t)
	doc := openLua(t, b, sourceCard)
	if !slices.Contains(doc.Files, sourceFixture) {
		t.Fatal("missing scenario files in the file selector")
	}
	doc.Text = "-- café\r\nlocal amount = 15\n" + strings.Replace(doc.Text, "damage(5)", "damage(amount)", 1)
	if _, err := b.editLua("check lua", doc.luaSource); err != nil {
		t.Fatal(err)
	}
	if read(t, b, cardFile) != testCards {
		t.Fatal("preview wrote to disk")
	}
	p, err := b.editLua("save lua", doc.luaSource)
	if err != nil {
		t.Fatal(err)
	}
	if p.(*page).Cards == nil || read(t, b, cardFile) != doc.Text {
		t.Fatal("missing refreshed page or source text changed")
	}
	if !errors.Is(saveLuaError(b, doc), errMoved) {
		t.Fatal("the previous revision still works")
	}
}

func saveLuaError(b *builder, doc luaDocument) error {
	_, err := b.editLua("save lua", doc.luaSource)
	return err
}

// Editing a helper is possible even when there is no literal block.
func TestGeneratedLuaSource(t *testing.T) {
	b := sourceProject(t)
	shelf, err := b.workshop(question{Do: "effects", Workshop: workshopRequest{Workspace: "debug"}})
	if err != nil {
		t.Fatal(err)
	}
	entry := shelf.(*effectShelf).Entries[0]
	if entry.Where != "items.lua:2:" || entry.File != "" {
		t.Fatalf("missing registration site: %+v", entry)
	}
	doc := openLua(t, b, sourceFixture)
	doc.Text = strings.Replace(doc.Text, "First", "Edited", 1)
	if err := saveLuaError(b, doc); err != nil {
		t.Fatal(err)
	}
	if openLua(t, b, sourceFixture).Text != doc.Text || read(t, b, cardFile) != testCards {
		t.Fatal("debug save changed the wrong content")
	}
}

// Even a direct save request must repeat the checks. The compiler's file
// and line information must reach the author unchanged.
func TestBrokenLuaSource(t *testing.T) {
	b := sourceProject(t)
	doc := openLua(t, b, sourceCard)
	for _, body := range []string{"local a = }", "io.open('private')", "while true do end", "unknown()"} {
		doc.Text = body
		rejectLua(t, b, doc)
	}
	put(t, filepath.Join(b.home, sourceCard), "broken {")
	fix := openLua(t, b, sourceCard)
	fix.Text = testCards
	if err := saveLuaError(b, fix); err != nil {
		t.Fatal(err)
	}
}

func rejectLua(t *testing.T, b *builder, doc luaDocument) {
	t.Helper()
	for _, op := range []string{"check lua", "save lua"} {
		a := b.answer(question{Do: op, Lua: doc.luaSource})
		if a.Error == "" || read(t, b, cardFile) != testCards {
			t.Fatalf("%s accepted %q", op, doc.Text)
		}
		if doc.Text == "local a = }" && !strings.Contains(a.Error, cardFile+" line:1") {
			t.Fatal(a.Error)
		}
	}
}

// Keep an otherwise valid game from breaking a fixture, or borrowing a
// reference from one to satisfy a game dependency.
func TestLuaCatalogBoundaries(t *testing.T) {
	b := sourceProject(t)
	doc := openLua(t, b, contentFolder+"/"+classFile)
	doc.Text = strings.ReplaceAll(testClass, "test_spark", "test_replaced")
	if err := saveLuaError(b, doc); err == nil || !strings.Contains(err.Error(), "game with debug files") {
		t.Fatalf("missing overlay check: %v", err)
	}
	doc.Text = strings.Replace(testClass, "test_spark", "debug_first", 1)
	if err := saveLuaError(b, doc); err == nil || !strings.Contains(err.Error(), "game:") {
		t.Fatalf("missing standalone game check: %v", err)
	}
	if read(t, b, classFile) != testClass {
		t.Fatal("wrote invalid game")
	}
}

func TestLuaSaveConflicts(t *testing.T) {
	b := sourceProject(t)
	doc := openLua(t, b, sourceCard)
	doc.Text = "-- draft\n" + doc.Text
	put(t, filepath.Join(b.home, sourceFixture), overlay+"-- moved\n")
	a := b.answer(question{Do: "save lua", Lua: doc.luaSource})
	if !a.Moved {
		t.Fatalf("missed a changed dependency: %+v", a)
	}
	doc = openLua(t, b, sourceCard)
	doc.Text = "-- edit\n" + doc.Text
	put(t, filepath.Join(b.home, sourceCard+".new"), "occupied")
	if err := saveLuaError(b, doc); !errors.Is(err, fs.ErrExist) {
		t.Fatal(err)
	}
	if read(t, b, cardFile) != testCards || read(t, b, cardFile+".new") != "occupied" {
		t.Fatal("failed save overwrote data")
	}
}

func TestLuaFileBoundaries(t *testing.T) {
	b := sourceProject(t)
	doc := openLua(t, b, sourceCard)
	for _, name := range []string{
		"/" + sourceCard, contentFolder + "/../look/test.lua", sourceCard + "/..",
		contentFolder + "/made_up.lua", "internal/budget/prices.lua",
		contentFolder + "/./" + cardFile, "assets/content/test.txt", `assets/content/..\outside.lua`,
	} {
		doc.File = name
		for _, op := range []string{"open lua", "check lua", "save lua"} {
			if _, err := b.editLua(op, doc.luaSource); err == nil {
				t.Fatalf("%s accepted %q", op, name)
			}
		}
	}
}

// A game-only checkout can still be edited. An overlay that appears
// after opening the editor is a new dependency and invalidates the draft.
func TestLuaWithoutScenarios(t *testing.T) {
	b := sourceProject(t)
	folder := filepath.Join(b.home, debugFolder)
	if err := os.Rename(folder, folder+".hidden"); err != nil {
		t.Fatal(err)
	}
	doc := openLua(t, b, sourceCard)
	doc.Text = "-- valid standalone game\n" + doc.Text
	if _, err := b.editLua("check lua", doc.luaSource); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(folder+".hidden", folder); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(saveLuaError(b, doc), errMoved) {
		t.Fatal("missed new overlay")
	}
}

// Test links to a file, to a subdirectory and to the entire content
// directory. os.Root by itself would follow a link within the project.
func TestLuaLinks(t *testing.T) {
	for _, name := range []string{contentFolder + "/link.lua", contentFolder + "/links", debugFolder, "assets"} {
		t.Run(name, func(t *testing.T) {
			b := sourceProject(t)
			name := linkedLua(t, b, name)
			if _, err := b.editLua("open lua", luaSource{File: name}); err == nil {
				t.Fatal("read through link")
			}
		})
	}
}

func linkedLua(t *testing.T, b *builder, name string) string {
	t.Helper()
	at := filepath.Join(b.home, name)
	outside := t.TempDir()
	target := filepath.Join(outside, "private.lua")
	put(t, target, "-- private")
	if !strings.HasSuffix(name, ".lua") {
		target = outside
		name += "/private.lua"
	}
	if err := os.Rename(at, at+".away"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Symlink(target, at); err != nil {
		t.Skip(err)
	}
	return name
}
