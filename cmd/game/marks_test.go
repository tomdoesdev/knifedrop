package main

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/content"
	"knifedrop/engine"
	"knifedrop/internal/check"
)

// The looks are checked when the game starts. A mark without one still
// has something to show.
func TestMarkLooks(t *testing.T) {
	files := func(text string) fs.FS {
		return fstest.MapFS{looksFile: {Data: []byte(text)}, "coins/moon.png": {}, "coins/star.rgba": {}}
	}
	_, err := loadLooks(files(`return { enchants = { night = { picture = "star", colour = "gold" } } }`))
	check.NoError(t, err) // the packaged game has no PNGs
	all, err := loadLooks(files(`return { marks = { night = { picture = "moon", colour = "violet" } }, enchants = { night = { picture = "star", colour = "gold" } } }`))
	check.NoError(t, err)
	for key, want := range map[string]string{"night": "coins/moon", "moon": "coins/moon", "": "", "../moon": ""} {
		art, tone := all.mark(key)
		check.ErrorIf(t, art != want || (tone == accents["violet"]) != (key == "night"), "%q looks like %q in %v", key, art, tone)
	}
	art, tone := all.enchant("night")
	check.ErrorIf(t, art != "coins/star" || tone != accents["gold"], "a mark and an enchant can share a key, but not a look: %q", art)
	art, tone = all.enchant("moon")
	check.ErrorIf(t, art != "coins/moon" || tone != aqua, "%q", art)
	for text, want := range map[string]string{
		`return { marks = { night = { picture = "moon", colour = "mauve" } } }`:  "unknown colour",
		`return { enchants = { night = { picture = "sun", colour = "gold" } } }`: "coins/sun.png",
		`return { marks = { night = { shape = "moon" } } }`:                      "unknown field",
		`return { night = { picture = "moon", colour = "gold" } }`:               "unknown field",
	} {
		_, err := loadLooks(files(text))
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: got %v", text, err)
	}
}

// The rules and the layouts name these, and the game decides how they look. A
// new one has to have a look here.
func TestEveryKindHasALook(t *testing.T) {
	for _, accent := range dialog.Accents {
		_, ok := accents[accent]
		check.ErrorIf(t, !ok || len(accents) != len(dialog.Accents), "no colour for %s", accent)
	}
	for _, kind := range content.RoomKinds() {
		_, ok := styles[kind.Name]
		check.ErrorIf(t, ok == (kind.Name == "mystery"), "a %s has the wrong look", kind.Name)
	}
}

// A badge is part of the die's hit area. Check the key supplied by the
// engine before and after selecting the roll and using the class ability.
func TestMarkBadgesFollowTheRoll(t *testing.T) {
	for _, tc := range []struct {
		start     int
		key, icon string
		count     int
	}{{0, "ember", "coins/burning", 1}, {1, "wolf", "coins/wolf", 2}} {
		a := sandboxGame(t)
		a.origin = tc.start
		a.newRun()
		a.useRoom(a.view.Stacks[1].ID)
		a.skip()
		a.paymentAreas()
		marked := checkedBadges(t, a, tc.key, tc.icon)
		if len(marked) != tc.count {
			t.Fatalf("%s badges: %d", tc.key, len(marked))
		}
		chosen := marked[0]
		a.click(zone{kind: "die", id: chosen.ID})
		a.click(zone{kind: "ability"})
		a.skip()
		assertMarkedDie(t, a, chosen)
	}
}

// Probe the bottom edge of every badge, where the coin extends past
// the original die. Clicking there must select the same physical roll.
func checkedBadges(t *testing.T, a *app, key, icon string) []engine.Roll {
	t.Helper()
	var marked []engine.Roll
	for i, d := range a.view.Combat.Rolls {
		if d.MarkID == "" {
			continue
		}
		got, _ := a.kit.looks.mark(d.MarkID)
		if d.MarkID != key || got != icon {
			t.Fatal("wrong badge", d)
		}
		x, size := a.dieSlot(i)
		a.in = input{x: x, y: a.diceY() + .71*size}
		assertBadgeHit(t, a, d)
		marked = append(marked, d)
	}
	return marked
}

func assertBadgeHit(t *testing.T, a *app, d engine.Roll) {
	t.Helper()
	if z := a.under(); z.kind != "die" || z.id != d.ID {
		t.Fatal("badge missed its die")
	}
}

func assertMarkedDie(t *testing.T, a *app, old engine.Roll) {
	t.Helper()
	for _, d := range a.view.Combat.Rolls {
		if d.Die == old.Die && d.Face != old.Face && d.MarkID == old.MarkID {
			return
		}
	}
	t.Fatal("turning a marked die lost its badge or did not change the result")
}
