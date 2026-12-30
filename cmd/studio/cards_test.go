package main

import (
	"encoding/json"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"knifedrop/sim"
)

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

// openCards is every real card that the form can change. However one's written, the builder must
// never spoil it.
func openCards(t *testing.T) map[string]card {
	t.Helper()
	all := cardsOf(t, aCopy(t))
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

// Neither can changing everything and then changing it back, except for a spare comma or a new line.
func TestChangingBackLeavesNoTrace(t *testing.T) {
	for id, c := range openCards(t) {
		text, wrong := again(c.Lua).change(different(c.Draft))
		if wrong != nil {
			t.Fatal(id, wrong)
		}
		back, err := again(text).change(c.Draft)
		if want := strings.ReplaceAll(c.Lua, "), }", ") }"); err != nil || onOneLine(back) != onOneLine(want) {
			t.Errorf("%s: %v\ngot  %s\nwant %s\nby way of %s", id, err, back, want, text)
		}
	}
}

func onOneLine(lua string) string { return strings.Join(strings.Fields(lua), " ") }

// different is a card with everything about it changed.
func different(d draft) draft {
	d.Name, d.details = d.Name+"!", changedDetails(d.details)
	d.Stars = slices.Clone(d.Stars)
	for i := range d.Stars {
		d.Stars[i].details = changedDetails(d.Stars[i].details)
	}
	return d
}

func changedDetails(d details) details {
	d.Cost, d.Description = `"odd and 4+"`, "New \"words\""
	d.Critical, d.Range, d.InRange = "Draw {bonus}.", []int{2, 3}, []deed{{"draw_bonus", []any{2.0}}}
	d.Does = append([]deed{{"push", nil}}, d.Does...)
	return d
}

func TestLockedCardsSayWhy(t *testing.T) {
	cards := cardsOf(t, tryOut(t))
	for id, want := range map[string]string{"test_code": "written as code", "test_choice": "gives you a choice", "test_hit": ""} {
		if got := cards[id].Locked; want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want something about %q", id, got, want)
		}
	}
}

// Trying something scores it with the game's own rules, and doesn't save it.
func TestTrying(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_block"]
	before := read(t, b, c.File)
	d := c.Draft
	d.Cost, d.Does = `"2+ and 1-6"`, []deed{{"block", []any{4.0}}, {"damage", []any{3.0, 2.0}}}
	got, err := b.try(d, c.Lua)
	if err != nil || got.Problem != "" {
		t.Fatal(err, got)
	}
	if got.Faces[0].Points != c.Faces[0].Points+6 || got.Faces[0].Geared == nil || got.Faces[0].Budget != 2*c.Faces[0].Budget {
		t.Errorf("6 more damage and 1 more die got %+v, from %+v", got.Faces, c.Faces)
	}
	if read(t, b, c.File) != before {
		t.Error("trying it changed the file")
	}
}

func TestSaving(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_hit"]
	before := read(t, b, c.File)
	d := c.Draft
	d.Cost = `"1-6"`
	if _, err := b.save(d, c.Lua); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, `name = "Test Hit", cost = "2+"`, `name = "Test Hit", cost = "1-6"`, 1)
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

func TestTickingKeywords(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_hit"]
	before := read(t, b, c.File)
	d := c.Draft
	d.Keywords = []sim.Keyword{sim.Retain, sim.Expend}
	if _, err := b.save(d, c.Lua); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(before, `name = "Test Hit", cost = "2+",`, `name = "Test Hit", cost = "2+", keywords = { "retain", "expend" },`, 1)
	if after := read(t, b, c.File); after != want {
		t.Errorf("it should only have added the keywords, but got\n%s", after)
	}
	ticked := cardsOf(t, b)["test_hit"]
	if ticked.Faces[0].Points != c.Faces[0].Points-1 || !strings.HasPrefix(ticked.Faces[0].Aloud, "Retain. Expend. ") {
		t.Errorf("want the keywords priced and shown, and not %+v", ticked.Faces)
	}
	d = ticked.Draft
	if d.Keywords = nil; !unchanged(t, b, d, ticked.Lua) {
		t.Error("a page that doesn't know about keywords took them off")
	}
	d.Keywords = []sim.Keyword{}
	if _, err := b.save(d, ticked.Lua); err != nil {
		t.Fatal(err)
	}
	if read(t, b, c.File) != before {
		t.Error("taking them off again left something behind")
	}
}

func unchanged(t *testing.T, b *builder, d draft, was string) bool {
	t.Helper()
	lua, _, err := b.change(d, was)
	if err != nil {
		t.Fatal(err)
	}
	return lua == was
}

// Nothing the game can't load gets as far as a file.
func TestBadCardsArentSaved(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_hit"]
	before := read(t, b, c.File)
	for name, change := range map[string]func(*draft){
		"no effects":         func(d *draft) { d.Does = nil },
		"no damage":          func(d *draft) { d.Does = []deed{{"damage", []any{0.0}}} },
		"half a card":        func(d *draft) { d.Does = []deed{{"damage", []any{1.5}}} },
		"an empty box":       func(d *draft) { d.Does = []deed{{"damage", []any{nil}}} },
		"no such aura":       func(d *draft) { d.Does = []deed{{"apply", []any{"sleepy"}}} },
		"something unknown":  func(d *draft) { d.Does = []deed{{`os.exit() damage`, []any{1.0}}} },
		"a word with no use": func(d *draft) { d.Description = "Gain {block}." },
		"no such keyword":    func(d *draft) { d.Keywords = []sim.Keyword{"sticky"} },
		"both ways to go":    func(d *draft) { d.Keywords = []sim.Keyword{sim.Expend, sim.Purge} },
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

// Give each form a legal example. Fixed swaps need two distinct ranks.
func exampleDeed(w deedWay) deed {
	if w.Name == "swap" {
		return deed{w.Name, []any{1.0, 3.0}}
	}
	some := map[string]any{"damage_type": "fire", "card": "test_hit", "enchantment": "test_sharp", "effect": "test_spark", "number": 2.0, "aura": "vulnerability", "term": "hit", "rank": 3.0}
	one := deed{Name: w.Name}
	for _, a := range w.Args {
		one.Args = append(one.Args, some[a.Kind])
	}
	return one
}

// Everything the form offers has to be something a card can really do.
func TestTheFormsEffectsWork(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_block"]
	// Exercise every direct action exported by the engine.
	for _, name := range sim.CombatOptions().Use.Actions {
		w, ok := waysByName[name]
		if !ok {
			t.Errorf("%s is missing from the card editor", name)
			continue
		}
		d := c.Draft
		d.Description, d.Does = "Test.", []deed{exampleDeed(w)}
		if got, err := b.try(d, c.Lua); err != nil || got.Problem != "" {
			t.Errorf("%s: %v %+v", w.Name, err, got)
		}
	}
}

// Brackets and commas only count when they aren't in words, comments, or code.
// The page goes through every list it gets, and it stops working if one is null. Go sends that for
// a list that was never made, though Go itself can't tell it from an empty one.
func TestNoListIsMissing(t *testing.T) {
	text, err := json.Marshal(aCopy(t).answer(question{Do: "cards"}))
	if err != nil {
		t.Fatal(err)
	}
	var sent any
	if err := json.Unmarshal(text, &sent); err != nil {
		t.Fatal(err)
	}
	expected := []string{"percent", "geared", "critical"} // the page checks for these
	for where := range nulls(sent, "") {
		if !slices.Contains(expected, where) {
			t.Errorf("%q is null somewhere", where)
		}
	}
}

// nulls is the name of every field that has nothing in it.
func nulls(v any, name string) map[string]bool {
	found := map[string]bool{}
	switch v := v.(type) {
	case nil:
		found[name] = true
	case []any:
		for _, each := range v {
			maps.Copy(found, nulls(each, name))
		}
	case map[string]any:
		for key, each := range v {
			maps.Copy(found, nulls(each, key))
		}
	}
	return found
}

func TestFindingBlocks(t *testing.T) {
	text := `-- card { id = "comment" }
local function card_like() return { 1, 2 } end
card { id = "one", -- a comment, with } in it
  name = "a } card { \" ,", suits = function(you) if you.x then return 1, 2 end return 3 end,
  cost = "4+" }
--[[ card { id = "long" } ]]
card {
  id = "two",
}`
	all := blocksIn("test.lua", text, "card")
	if len(all) != 2 || all[0].value("id") != `"one"` || all[1].value("id") != `"two"` {
		t.Fatalf("got %+v", all)
	}
	one := all[0]
	if one.value("name") != `"a } card { \" ,"` || one.value("cost") != `"4+"` || !strings.HasSuffix(one.value("suits"), "return 3 end") {
		t.Errorf("got %q, %q, %q", one.value("name"), one.value("cost"), one.value("suits"))
	}
	if got := set(one.text, "critical", `"Hi."`, "cost", " "); !strings.HasSuffix(got, `cost = "4+", critical = "Hi.", }`) {
		t.Errorf("a field after one with no comma came out as %s", got)
	}
}

func TestAnswers(t *testing.T) {
	b := tryOut(t)
	for do, want := range map[string]string{"dance": "nothing called", "try": "has changed", "cards": ""} {
		a := b.answer(question{Do: do, Card: draft{ID: "nobody"}})
		if (a.Error == "") != (want == "") || !strings.Contains(a.Error, want) {
			t.Errorf("%s: got %q, want %q", do, a.Error, want)
		}
	}
}

// A successful compile cannot tell the form how to reconstruct a
// computed value or which of two identical keys the author intended.
func TestCardPreservesCustomFields(t *testing.T) {
	const card = `card{id="custom",name="Custom",cost="free",on_use={block(1)},`
	for _, source := range []string{`description=words()`, `cost="2+"`, `stars=upgrades`,
		`stars={boost()}`, `stars={{critical=word}}`, `on_use={block(2)}`} {
		if _, err := again(card + source + "}").draft(); err == nil {
			t.Errorf("allowed replacing %s", source)
		}
	}
}
