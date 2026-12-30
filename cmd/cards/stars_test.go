package main

import (
	"strings"
	"testing"
)

func starredCard(t *testing.T, b *builder) card {
	t.Helper()
	return cardsOf(t, b)["test_flurry"]
}

func TestReadingStars(t *testing.T) {
	c := starredCard(t, tryOut(t))
	if c.Locked != "" || len(c.Draft.Stars) != 2 || len(c.Faces) != 3 {
		t.Fatalf("it should have 3 stars: %+v", c)
	}
	second, third := c.Draft.Stars[0], c.Draft.Stars[1]
	if second.Cost != `"1-6"` || second.Description != "Deal {damage}." || second.Does[0].Args[1] != 3.0 {
		t.Errorf("the second star only adds an attack, but got %+v", second)
	}
	if third.Cost != `"free"` || third.Does[0].Args[1] != 3.0 || len(third.InRange) != 1 {
		t.Errorf("the third keeps what the second did, but got %+v", third)
	}
}

func TestScoringStars(t *testing.T) {
	c := starredCard(t, tryOut(t))
	if c.Faces[1].Points <= c.Faces[0].Points || c.Faces[2].Budget != 4 {
		t.Errorf("each one has its own score, but got %+v", c.Faces)
	}
}

// Only what's different gets written, and only where it changed.
func TestChangingStars(t *testing.T) {
	for name, c := range map[string]struct {
		change   func(*draft)
		from, to string
	}{
		"more damage at 2": {func(d *draft) {
			d.Stars[0].Does = []deed{{"damage", []any{3.0, 3.0}}}
			d.Stars[1].Does = d.Stars[0].Does
		}, "{ on_use = { damage(2, 3) } }", "{ on_use = { damage(3, 3) } }"},
		"more damage at 3":           {func(d *draft) { d.Stars[1].Does = []deed{{"damage", []any{3.0, 3.0}}} }, "in_range = { draw_bonus(1) } },\n  },", "in_range = { draw_bonus(1) }, on_use = { damage(3, 3) } },\n  },"},
		"no bonus at 3":              {func(d *draft) { s := &d.Stars[1]; s.Critical, s.Range, s.InRange = "", []int{}, []deed{} }, `{ cost = "free", critical = "Draw {bonus}.", range = { 1, 2 }, in_range = { draw_bonus(1) } }`, `{ cost = "free" }`},
		"the same as before":         {func(*draft) {}, "", ""},
		"a page that can't see them": {func(d *draft) { d.Stars = nil }, "", ""},
	} {
		b := tryOut(t)
		is := starredCard(t, b)
		d := is.Draft
		d.Stars = append([]star{}, d.Stars...)
		c.change(&d)
		got, err := again(is.Lua).change(d)
		if want := strings.Replace(is.Lua, c.from, c.to, 1); err != nil || got != want {
			t.Errorf("%s: %v, got\n%s\nwant\n%s", name, err, got, want)
		}
		if tried, err := b.try(d, is.Lua); err != nil || tried.Problem != "" {
			t.Errorf("%s: %v, %+v", name, err, tried)
		}
	}
}

func TestAddingAndRemovingStars(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_kick"]
	d := c.Draft
	better := d.details
	better.Cost = `"free"`
	d.Stars = []star{{details: better}, {details: better}}
	d.Stars[1].Keywords = nil
	two, err := again(c.Lua).change(d)
	if err != nil || !strings.Contains(two, "{ cost = \"free\" },\n    {},") {
		t.Fatalf("got %v\n%s", err, two)
	}
	if tried, err := b.try(d, c.Lua); err != nil || tried.Problem != "" || len(tried.Faces) != 3 {
		t.Errorf("got %v, %+v", err, tried)
	}
	d.Stars = []star{}
	if none, err := again(two).change(d); err != nil || strings.Contains(none, "stars") {
		t.Errorf("got %v\n%s", err, none)
	}
	d.Stars = []star{{}, {}, {}}
	if _, err := again(c.Lua).change(d); err == nil {
		t.Error("4 stars is too many")
	}
}

// Taking a bonus away with a star is written as false.
func TestAStarThatTakesAway(t *testing.T) {
	c := cardsOf(t, tryOut(t))["test_hit"]
	d := c.Draft
	plain := d.details
	plain.Critical, plain.Range, plain.InRange = "", nil, nil
	d.Stars = []star{{details: plain}}
	text, err := again(c.Lua).change(d)
	if err != nil || !strings.Contains(text, "{ critical = false, range = false, in_range = false }") {
		t.Fatalf("got %v\n%s", err, text)
	}
	back, err := again(text).draft()
	if err != nil || back.Stars[0].Critical != "" || back.Stars[0].Range != nil || back.Stars[0].InRange != nil {
		t.Errorf("got %v, %+v", err, back.Stars)
	}
}
