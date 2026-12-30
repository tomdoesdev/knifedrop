package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/look"
)

// testLooks is how the made-up cards look. Its notes and its finisher have to stay as they are.
const testLooks = `-- Notes stay where they are.

clip { id = "test_hit", steps = { { "test_out", 50, "hit" }, { "test_in", 50 } } }
clip { id = "test_hit", who = "foe", steps = { { "test_out", 80, "hit" } } }
pose { id = "test_out", bodies = { test_person = { hips = { 10, 0 } } } }
pose { id = "test_in", bodies = { test_person = { hips = { 0, 0 } } } }
finisher { id = "test_end", zoom = 1.2 }
effect { id = "test_flash", name = "Test flash", says = "A flash.", shader = "impact", colour = "#ffffff", takes = 100, size = 100 }
effect { id = "test_bolt", name = "Test bolt", says = "A bolt.", shader = "bolt", colour = "#ffffff", takes = 100, size = 100, goes = true }
effect { id = "test_fire", name = "Test fire", says = "Fire.", shader = "flames", colour = "#ffffff", takes = 100, size = 100, full = 3 }
movement { id = "test_strike", name = "Test strike", group = "Tests", says = "A strike.", clips = { you = "test_hit", foe = "test_hit" }, target = "test_flash" }
movement { id = "test_cast", name = "Test cast", group = "Tests", says = "A cast.", clips = { you = "test_hit", foe = "test_hit" }, between = "test_bolt" }
usual { attack = "test_strike", defend = "test_strike", other = "test_cast", rest = "test_cast", shoot = "test_cast", prepare = "test_cast" }
`

const testStyles = `-- Notes stay here too.

card { id = "test_hit", moves = { "test_strike" }, finisher = "test_end" }
card { id = "test_block", moves = { "test_cast" }, self = "test_flash" } -- and here
card { id = "test_jab", target = "none" }
`

// styling has the made-up cards, with a made-up way for them to look.
func styling(t *testing.T) *builder {
	t.Helper()
	b := tryOut(t)
	folder := filepath.Join(b.home, pictures)
	put(t, filepath.Join(folder, "look.json"), "{}")
	put(t, filepath.Join(folder, "people/foe.json"), "{}")
	put(t, filepath.Join(folder, "moves/movements.lua"), testLooks)
	put(t, filepath.Join(folder, lookFiles[look.Cards]), testStyles)
	put(t, filepath.Join(folder, lookFiles[worn]), "")
	put(t, filepath.Join(folder, "people/test_person/puppet.json"),
		`{ "like": "you", "scale": 2, "bones": { "hips": {}, "arm": { "on": "hips", "at": [5, 5] } }, "parts": [{ "bone": "arm", "file": "arm.png", "x": 1, "y": 2 }] }`)
	return b
}

func looksOf(t *testing.T, b *builder) *looksPage {
	t.Helper()
	p, err := b.looks()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func stylesFile(t *testing.T, b *builder, kind string) string {
	t.Helper()
	text, err := fs.ReadFile(b.lookFiles(), lookFiles[kind])
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestLooksToChooseFrom(t *testing.T) {
	p := looksOf(t, styling(t))
	if len(p.Movements) != 2 || p.Movements[1].Target != "test_flash" || len(p.Effects) != 3 || p.Usual.Attack != "test_strike" {
		t.Errorf("got %+v", p)
	}
	if len(p.People) != 1 || p.People[0].ID != "test_person" {
		t.Errorf("only one person's been drawn, but got %+v", p.People)
	}
	if got := p.Styles[look.Cards]["test_block"]; !got.same(styled{Moves: []string{"test_cast"}, Self: "test_flash"}) {
		t.Errorf("got %+v", got)
	}
}

func TestSavingALook(t *testing.T) {
	const hit, block, jab = `card { id = "test_hit", moves = { "test_strike" }, finisher = "test_end" }`, `card { id = "test_block", moves = { "test_cast" }, self = "test_flash" }`, `card { id = "test_jab", target = "none" }`
	for name, c := range map[string]struct {
		kind, id string
		now      styled
		was, is  string // in the file. Without was, it's new
	}{
		"a finisher stays":    {look.Cards, "test_hit", styled{Moves: []string{"test_strike", "test_cast"}, Target: "test_flash"}, hit, `card { id = "test_hit", moves = { "test_strike", "test_cast" }, target = "test_flash", finisher = "test_end" }`},
		"with one thing less": {look.Cards, "test_block", styled{Moves: []string{"test_cast"}}, block, `card { id = "test_block", moves = { "test_cast" } }`},
		"as usual":            {look.Cards, "test_jab", styled{}, jab + "\n", ""},
		"a card without one":  {look.Cards, "test_kick", styled{Between: "test_bolt"}, "", `card { id = "test_kick", between = "test_bolt" }` + "\n"},
		"an aura without one": {worn, "test_glow", styled{Lasts: "test_fire", Hurts: "test_bolt"}, "", `aura { id = "test_glow", lasts = "test_fire", hurts = "test_bolt" }` + "\n"},
	} {
		t.Run(name, func(t *testing.T) {
			b := styling(t)
			want := stylesFile(t, b, c.kind) + c.is
			if c.was != "" {
				want = strings.Replace(stylesFile(t, b, c.kind), c.was, c.is, 1)
			}
			savesAs(t, b, lookChange{c.kind, c.id, looksOf(t, b).Styles[c.kind][c.id], c.now}, want)
		})
	}
}

func savesAs(t *testing.T, b *builder, c lookChange, want string) {
	t.Helper()
	p, err := b.saveLook(c)
	if err != nil {
		t.Fatal(err)
	}
	if got := stylesFile(t, b, c.Kind); strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := p.Styles[c.Kind][c.ID]; !got.same(c.Now) {
		t.Errorf("it's %+v now, and should be %+v", got, c.Now)
	}
}

// Opening a look and saving it can't change the file.
func TestSavingTheSameLookChangesNothing(t *testing.T) {
	b := aCopy(t)
	if err := os.CopyFS(filepath.Join(b.home, pictures), os.DirFS("../../"+pictures)); err != nil {
		t.Fatal(err)
	}
	for kind, all := range looksOf(t, b).Styles {
		for id, s := range all {
			unchangedBy(t, b, lookChange{Kind: kind, ID: id, Was: s, Now: s})
		}
	}
}

func unchangedBy(t *testing.T, b *builder, c lookChange) {
	t.Helper()
	edit, err := b.motionDraft()
	if err != nil {
		t.Fatal(err)
	}
	if err := edit.restyle(c); err != nil || len(edit.diff()) != 0 {
		t.Errorf("%s changed by itself: %v", c.ID, err)
	}
}

func TestMistakesInALookAreNotSaved(t *testing.T) {
	b := styling(t)
	was := looksOf(t, b).Styles[look.Cards]["test_hit"]
	before := stylesFile(t, b, look.Cards)
	for want, c := range map[string]lookChange{
		"a movement called":          {look.Cards, "test_hit", was, styled{Moves: []string{"test_wave"}}},
		"from one person to another": {look.Cards, "test_hit", was, styled{Target: "test_bolt"}},
		"no card called":             {look.Cards, "nobody", styled{}, styled{Target: "test_flash"}},
		"no other called":            {"other", "test_hit", styled{}, styled{}},
		"has changed in its file":    {look.Cards, "test_hit", styled{}, styled{Target: "test_flash"}},
	} {
		if _, err := b.saveLook(c); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("it should say %q, and not %v", want, err)
		}
	}
	if stylesFile(t, b, look.Cards) != before {
		t.Error("it changed the file")
	}
}

// Two blows are one after the other, and each says when it lands.
func TestShowingAMovement(t *testing.T) {
	b := styling(t)
	m, err := b.showMove("test_person", []string{"test_strike", "test_cast"})
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Lands) != 2 || m.Lands[0] != 50 || m.Lands[1] != 150 || len(m.Frames) < 6 || len(m.Parts) != 1 {
		t.Fatalf("got %+v", m)
	}
	if furthest := m.Frames[2][0][4]; furthest <= m.Frames[0][0][4] {
		t.Errorf("the arm should have moved, and it's still at %v", furthest)
	}
	if _, err := b.showMove("test_person", []string{"test_wave"}); err == nil {
		t.Error("there's no movement called that")
	}
	if _, err := b.showMove("nobody", []string{"test_strike"}); err == nil {
		t.Error("nobody's drawn them")
	}
}

// Alternate drawings occupy the same slots in every frame, even while hidden.
func TestMovementShowsOneHandAtATime(t *testing.T) {
	p := &look.Puppet{
		Bones: map[string]look.Bone{"arm": {}},
		Parts: []look.Part{{Bone: "arm"}, {Bone: "arm", Hand: "closed"}, {Bone: "arm", Hand: "open"}},
	}
	for _, open := range []bool{false, true} {
		f := frame(p, look.Turns{Open: open})
		if len(f) != 3 || f[0][0] != 1 || (f[1][0] == 0) != open || (f[2][0] != 0) != open {
			t.Errorf("open=%v, got %v", open, f)
		}
	}
}
