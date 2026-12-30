package main

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

// The small copies must survive reusing the work surface for another face.
// Inspecting a card later should still produce an independent full-size image.
func TestReducedCardsShareOnlyTheWorkSurface(t *testing.T) {
	k, err := newKit(os.DirFS("../../assets/look"))
	check.NoError(t, err)
	defer k.cards.clear()
	one := face{Frame: string(sim.Attack), Art: "cards/debug_hit", Name: "First", Cost: "1"}
	two := one
	two.Name = "Second"
	small := k.cardImage(one, .2)
	sheet := k.sheet
	other := k.cardImage(two, .2)
	check.FatalIf(t, sheet == nil || sheet != k.sheet || small == other, "did not isolate the two reduced copies")
	check.ErrorIf(t, k.cards.pages[string(one.key(nil))].sizes[0] != nil, "grid retained the full face")
	large := k.cardImage(one, 1)
	check.ErrorIf(t, large == sheet || large == small || k.cardImage(one, .2) != small, "close-up replaced the grid copy")
}

// Warming must never pin finished runs or push a visible card out.
func TestDeckWarmingRespectsTheAlbum(t *testing.T) {
	k, err := newKit(os.DirFS("../../assets/look"))
	check.NoError(t, err)
	k.cards = newAlbum[string](1)
	defer k.cards.clear()
	a := runUI{ui: ui{kit: k}}
	card := player.DeckCard{ID: "debug_hit", Face: player.Face{Shape: sim.Attack}}
	a.present(player.View{Deck: []player.DeckCard{card, card}})
	a.warmDeck()
	a.warmDeck()
	check.ErrorIf(t, a.deckIndex != 1 || len(k.cards.pages) != 1, "warmed past the budget")
	k.cards.clear()
	a.present(player.View{Deck: []player.DeckCard{card}, Ending: "Done"})
	a.warmDeck()
	check.ErrorIf(t, a.deckIndex != 0 || len(k.cards.pages) > 0, "kept deck art at the ending")
}

// Every part of a card has to be in its key, or it could be drawn as a different one.
func TestCardsThatLookDifferentHaveDifferentKeys(t *testing.T) {
	seen := map[string]string{"": "nothing"}
	check := func(name string, f face) {
		key := string(f.key(nil))
		if other := seen[key]; other != "" {
			t.Errorf("%s has the same key as %s", name, other)
		}
		seen[key] = name
	}
	check("a plain card", face{})
	for i, field := range reflect.VisibleFields(reflect.TypeFor[face]()) {
		var f face
		fill(reflect.ValueOf(&f).Elem().Field(i))
		check(field.Name, f)
	}
	for i, field := range reflect.VisibleFields(reflect.TypeFor[sim.Sign]()) {
		var s sim.Sign
		fill(reflect.ValueOf(&s).Elem().Field(i))
		check("a sign's "+field.Name, face{Lines: []sim.Signs{{s}}})
	}
	check("two signs", face{Lines: []sim.Signs{{{}, {}}}})
	check("two lines", face{Lines: []sim.Signs{{{}}, {{}}}})
}

// fill puts something in a field, whatever kind it is.
func fill(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Int:
		v.SetInt(7)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i))
		}
	}
}

// Shipped descriptions must fit even on a shield or a card with range
// markers. The overflow fallback is only for unusually long custom text.
func TestReadableCards(t *testing.T) {
	k := newTestApp(t).kit
	catalog, err := session.LoadContent() // without the debug cards
	check.NoError(t, err)
	for _, id := range catalog.EveryCard() {
		for stars := 1; stars <= id.Kind(catalog).MostStars(); stars++ {
			checkFace(t, k, id, id.AtStars(catalog, stars))
		}
	}
}

// The sword is the unit in the game. Text-only clients still need the
// word, and the card should never put a period on a separate line.
func TestSwordEndsDamageLine(t *testing.T) {
	a := newTestApp(t)
	k := a.kit
	words := sim.CardID("debug_three_hits").Kind(a.catalog).Description
	body := k.descriptionLayout(words, 20, 185)
	check.FatalIf(t, len(body.lines) != 1 || len(body.lines[0].words) != 2, "expected one verb and one illustrated value, got %+v", body.lines)
	hit := body.lines[0].words[1]
	if hit.Icon != sim.SignDamaging || hit.Text != "3×1" || words.String() != "Deal 3×1 damage." {
		t.Fatalf("unexpected damage caption %v (%s)", hit, words.String())
	}
}

// Cards and tooltips use the same icon next to a number. Plain text must
// still spell out the unit and distinguish a bonus draw from a normal one.
func TestCompactCardUnits(t *testing.T) {
	a := newTestApp(t)
	k := a.kit
	for _, test := range []struct {
		card        sim.CardID
		face, plain string
	}{
		{"debug_recover_and_end", "Recover 4[exertion] Gain Alacrity 1 for 2 turns. End your turn.", "Recover 4 exertion. Gain Alacrity 1 for 2 turns. End your turn."},
		{"debug_block", "Gain 4[block]", "Gain 4 block."},
		{"debug_chain_hit", "Deal 4[damage]", "Deal 4 damage."},
		{"debug_draw", "Draw 2[draw]", "Draw 2 cards."},
		{"debug_blind", "Blind an enemy that attacks this turn.", "Blind an enemy that attacks this turn."},
		{"debug_weave", "This turn, each attack you dodge costs at most 1[exertion]", "This turn, each attack you dodge costs at most 1 exertion."},
	} {
		words := test.card.Kind(a.catalog).Description
		body := k.descriptionLayout(words, 20, 185)
		if face := captionText(body); face != test.face || words.String() != test.plain {
			t.Errorf("%s: %q, plain %q", test.card, face, words.String())
		}
	}
}

// captionText records icon positions in the measured text, ignoring wrapping.
func captionText(body descriptionLines) string {
	var terms []string
	for _, line := range body.lines {
		for _, word := range line.words {
			text := word.Text
			if word.Icon != "" {
				text += "[" + word.Icon + "]"
			}
			terms = append(terms, text)
		}
	}
	return strings.Join(terms, " ")
}

// checkFace is one card with some stars, which can say more than it did with fewer.
func checkFace(t *testing.T, k *kit, id sim.CardID, c sim.CardKind) {
	t.Helper()
	f := face{Words: c.Description, Critical: c.Critical, Frame: string(c.Shape()), Range: c.Range, Calls: c.Calls(), Uses: c.Charges}
	if len(f.Range) > 0 {
		l := k.criticalLayout(f)
		checkReadable(t, id, l.base)
		checkReadable(t, id, l.extra)
		return
	}
	body, _ := k.cardLayout(f)
	checkReadable(t, id, body)
}

// Both halves of a positional card must fit without hiding a line.
func checkReadable(t *testing.T, id sim.CardID, body descriptionLines) {
	t.Helper()
	if len(body.lines) == 0 || strings.Contains(captionText(body), "More…") {
		t.Errorf("%s needs a complete caption: %q", id, captionText(body))
	}
}

// Each target needs its own cached picture, including the two different
// positions that are both super effective. Aiming must not change the resting card.
func TestCriticalPreview(t *testing.T) {
	a := newTestApp(t)
	k := a.kit
	hit := sim.CardID("debug_chain_hit").Kind(a.catalog)
	f := face{Words: hit.Description, Critical: hit.Critical, Range: hit.Range}
	rest := f.preview(nil, false)
	check.FatalIf(t, len(rest.Range) != 2 || captionText(k.criticalLayout(rest).extra) != "Draw 1[bonus]", "missing critical effect in hand")
	seen := map[string]bool{string(rest.key(nil)): true}
	for at := range sim.Rank(sim.Ranks) {
		shown := f.preview(&player.Target{At: at}, true)
		key := string(shown.key(nil))
		check.FatalIf(t, seen[key] || shown.Aim != int(at)+1, "incorrect aim at %d", at)
		seen[key] = true
	}
}
