package main

import (
	"fmt"
	"strings"
	"testing"

	"knifedrop/sim"
)

func aNewCard() draft {
	return draft{
		Name: "Test New", Cost: 1, Keywords: []sim.Keyword{sim.Expend}, Description: "Deal {damage}.", Critical: "Draw {bonus}.", Range: []int{1, 2},
		Does: []deed{{"damage", []any{2.0}}}, InRange: []deed{{"draw_bonus", []any{1.0}}},
	}
}

func TestTryingANewCard(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, memories)
	tried, err := b.tryNew(aNewCard(), source{Suits: 2})
	if err != nil || tried.Problem != "" || tried.Face.Percent == nil {
		t.Fatal(err, tried)
	}
	if read(t, b, memories) != before {
		t.Error("trying it changed the file")
	}
}

func TestSavingANewCard(t *testing.T) {
	b := tryOut(t)
	before := read(t, b, memories)
	p, err := b.saveNew(aNewCard(), source{Suits: 2})
	if err != nil || p.Added != "test_new" || p.Needs != "assets/look/cards/test_new.png" {
		t.Fatal(err, p)
	}
	if after := read(t, b, memories); !strings.HasPrefix(after, strings.TrimSpace(before)) {
		t.Errorf("it should only have been added at the end, but got\n%s", after)
	}
	if _, err := b.saveNew(aNewCard(), source{Suits: 2}); err == nil || !strings.Contains(err.Error(), "already") {
		t.Errorf("there's one already, but got %v", err)
	}
}

// Once it's saved, it's a card like any other.
func TestChangingANewCard(t *testing.T) {
	b := tryOut(t)
	if _, err := b.saveNew(aNewCard(), source{Suits: 2}); err != nil {
		t.Fatal(err)
	}
	c := cardsOf(t, b)["test_new"]
	if same, err := again(c.Lua).change(c.Draft); c.Locked != "" || err != nil || same != c.Lua {
		t.Errorf("%s %v\n%s", c.Locked, err, same)
	}
}

// Every talent on the list can really give you a new card, however it's written.
func TestEveryTalentCanGiveOne(t *testing.T) {
	b := aCopy(t)
	p, err := b.everything()
	if err != nil || len(p.From) == 0 {
		t.Fatal(err, p.From)
	}
	for _, g := range p.From {
		if err := giveTwo(b, g.ID); err != nil {
			t.Errorf("%s: %v", g.ID, err)
		}
	}
}

func giveTwo(b *builder, talent string) error {
	_, file, err := b.add(aNewCard(), source{Talent: talent, Copies: 2})
	if err != nil {
		return err
	}
	if _, err := b.load(file, b.prices()); err != nil {
		return err
	}
	if got := copiesFrom(talent); got != 2 {
		return fmt.Errorf("it gives %d of them, not 2", got)
	}
	return nil
}

func copiesFrom(talent string) int {
	n := 0
	for _, id := range sim.TalentID(talent).Kind().Cards {
		if id == "test_new" {
			n++
		}
	}
	return n
}

func TestNewCardsThatWontWork(t *testing.T) {
	b := tryOut(t)
	memory := source{Suits: 2}
	for name, test := range map[string]struct {
		change func(*draft)
		from   source
		want   string
	}{
		"no name":        {func(d *draft) { d.Name = " !? " }, memory, "needs a name"},
		"a name in use":  {func(d *draft) { d.Name = "Test Hit" }, memory, "already"},
		"no effects":     {func(d *draft) { d.Does = nil }, memory, "do something"},
		"no wording":     {func(d *draft) { d.Description = " " }, memory, "wording"},
		"never offered":  {func(*draft) {}, source{}, "offered"},
		"no copies":      {func(*draft) {}, source{Talent: "test_class"}, "1 to 5"},
		"no such talent": {func(*draft) {}, source{Talent: "../test_class", Copies: 1}, "can't find"},
	} {
		d := aNewCard()
		test.change(&d)
		if _, err := b.saveNew(d, test.from); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got %v, want something about %q", name, err, test.want)
		}
	}
}

func TestIDs(t *testing.T) {
	for name, want := range map[string]string{
		"Flurry of Blows": "flurry_of_blows", "Can't  Stop": "cant_stop", "One-Two": "one_two", "2 Fast": "fast", "Élan!": "lan", "../x": "x", "": "",
	} {
		if got := idFor(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}
