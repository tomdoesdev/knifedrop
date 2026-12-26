package main

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tryOut is a builder with a copy of every real card, so nothing here can touch yours.
func tryOut(t *testing.T) *builder {
	t.Helper()
	b := &builder{folder: t.TempDir(), home: t.TempDir()}
	if err := os.CopyFS(filepath.Join(b.home, "cmd/budget"), os.DirFS("../budget")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(b.folder, os.DirFS("../../assets/content")); err != nil {
		t.Fatal(err)
	}
	return b
}

func cardsOf(t *testing.T, b *builder) map[string]card {
	t.Helper()
	p, err := b.everything()
	if err != nil {
		t.Fatal(err)
	}
	all := map[string]card{}
	for _, c := range p.Cards {
		all[c.Draft.ID] = c
	}
	return all
}

// openCards is the ones the form can change.
func openCards(t *testing.T) map[string]card {
	t.Helper()
	all := cardsOf(t, tryOut(t))
	maps.DeleteFunc(all, func(_ string, c card) bool { return c.Locked != "" })
	return all
}

func read(t *testing.T, b *builder, name string) string {
	t.Helper()
	text, err := fs.ReadFile(b.files(), name)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// Opening a card and saving it can't change it.
func TestSavingTheSameThingChangesNothing(t *testing.T) {
	for id, c := range openCards(t) {
		if same, err := again(c.Lua).change(c.Draft); err != nil || same != c.Lua {
			t.Errorf("%s changed by itself: %v\n%s", id, err, same)
		}
	}
}

// Neither can changing everything and then changing it back, except for a spare comma.
func TestChangingBackLeavesNoTrace(t *testing.T) {
	for id, c := range openCards(t) {
		text, wrong := again(c.Lua).change(different(c.Draft))
		if wrong != nil {
			t.Fatal(id, wrong)
		}
		back, err := again(text).change(c.Draft)
		if want := strings.ReplaceAll(c.Lua, "), }", ") }"); err != nil || back != want {
			t.Errorf("%s: %v\ngot  %s\nwant %s\nby way of %s", id, err, back, want, text)
		}
	}
}

// different is a card with everything about it changed.
func different(d draft) draft {
	d.Name, d.Cost, d.Description = d.Name+"!", d.Cost+1, "New \"words\""
	d.Critical, d.Range, d.InRange = "Draw {bonus}.", []int{2, 3}, []deed{{"draw_bonus", []any{2.0}}}
	d.Does = append([]deed{{"push", nil}}, d.Does...)
	return d
}

func TestLockedCardsSayWhy(t *testing.T) {
	cards := cardsOf(t, tryOut(t))
	for id, want := range map[string]string{"rupture": "written as code", "well_rested": "gives you a choice", "jab": ""} {
		if got := cards[id].Locked; want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want something about %q", id, got, want)
		}
	}
}

// Trying something scores it with the game's own rules, and doesn't save it.
func TestTrying(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["brace"]
	before := read(t, b, c.File)
	d := c.Draft
	d.Cost, d.Does = 2, []deed{{"block", []any{4.0}}, {"damage", []any{3.0, 2.0}}}
	got, err := b.try(d, c.Lua)
	if err != nil || got.Problem != "" {
		t.Fatal(err, got)
	}
	if got.Face.Points != c.Face.Points+6 || got.Face.Geared == nil || got.Face.Budget != 2*c.Face.Budget {
		t.Errorf("6 more damage and 1 more exertion got %+v, from %+v", got.Face, c.Face)
	}
	if read(t, b, c.File) != before {
		t.Error("trying it changed the file")
	}
}

func TestSaving(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["jab"]
	before := read(t, b, c.File)
	d := c.Draft
	d.Cost = 1
	if _, err := b.save(d, c.Lua); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, `name = "Jab", cost = 2`, `name = "Jab", cost = 1`, 1)
	if after := read(t, b, c.File); after != want || after == before {
		t.Errorf("it should only have changed the cost, but got\n%s", after)
	}
	if _, err := b.save(d, c.Lua); err != errMoved {
		t.Errorf("the page has an old copy now, so it can't save, but got %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(b.folder, "*", "*", "*", "*.new")); left != nil {
		t.Errorf("it left %q behind", left)
	}
}

// Nothing the game can't load gets as far as a file.
func TestBadCardsArentSaved(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["jab"]
	before := read(t, b, c.File)
	for name, change := range map[string]func(*draft){
		"no effects":         func(d *draft) { d.Does = nil },
		"no damage":          func(d *draft) { d.Does = []deed{{"damage", []any{0.0}}} },
		"half a card":        func(d *draft) { d.Does = []deed{{"damage", []any{1.5}}} },
		"an empty box":       func(d *draft) { d.Does = []deed{{"damage", []any{nil}}} },
		"no such aura":       func(d *draft) { d.Does = []deed{{"apply", []any{"sleepy"}}} },
		"something unknown":  func(d *draft) { d.Does = []deed{{`os.exit() damage`, []any{1.0}}} },
		"a word with no use": func(d *draft) { d.Description = "Gain {block}." },
		"a rank too far":     func(d *draft) { d.Range = []int{1, 9} },
	} {
		d := c.Draft
		change(&d)
		if _, err := b.save(d, c.Lua); err == nil {
			t.Errorf("%s: it was saved", name)
		}
	}
	if read(t, b, c.File) != before {
		t.Error("the file changed")
	}
}

// Everything the form offers has to be something a card can really do.
func TestTheFormsEffectsWork(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["brace"]
	some := map[string]any{aNumber: 2.0, anAura: "vulnerability", aTerm: "hit"}
	for _, k := range deedKinds {
		d, one := c.Draft, deed{Name: k.Name}
		for _, a := range k.Args {
			one.Args = append(one.Args, some[a.Kind])
		}
		d.Description, d.Does = "Test.", []deed{one}
		if got, err := b.try(d, c.Lua); err != nil || got.Problem != "" {
			t.Errorf("%s: %v %+v", k.Name, err, got)
		}
	}
}

// Brackets and commas only count when they aren't in words, comments, or code.
func TestFindingBlocks(t *testing.T) {
	text := `-- card { id = "comment" }
local function card_like() return { 1, 2 } end
card { id = "one", -- a comment, with } in it
  name = "a } card { \" ,", suits = function(you) if you.x then return 1, 2 end return 3 end,
  cost = 4 }
--[[ card { id = "long" } ]]
card {
  id = "two",
}`
	all := blocksIn("test.lua", text, "card")
	if len(all) != 2 || all[0].value("id") != `"one"` || all[1].value("id") != `"two"` {
		t.Fatalf("got %+v", all)
	}
	one := all[0]
	if one.value("name") != `"a } card { \" ,"` || one.value("cost") != "4" || !strings.HasSuffix(one.value("suits"), "return 3 end") {
		t.Errorf("got %q, %q, %q", one.value("name"), one.value("cost"), one.value("suits"))
	}
	if got := set(one.text, "critical", `"Hi."`, "cost", " "); !strings.HasSuffix(got, `cost = 4, critical = "Hi.", }`) {
		t.Errorf("a field after one with no comma came out as %s", got)
	}
}

func TestAnswers(t *testing.T) {
	b := tryOut(t)
	for line, want := range map[string]string{
		`{"num":7,"do":"dance"}`:                      "nothing called",
		`{"num":7,"do":"try","card":{"cost":1.5}}`:    "whole number",
		`{"num":7,"do":"try","card":{"id":"nobody"}}`: "has changed",
		`{"num":7,"do":"cards"}`:                      "",
	} {
		a := b.answer([]byte(line))
		if a.Num != 7 || (a.Error == "") != (want == "") || !strings.Contains(a.Error, want) {
			t.Errorf("%s: got %d %q, want %q", line, a.Num, a.Error, want)
		}
	}
}
