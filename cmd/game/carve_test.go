package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

const carvings = `add={enchants={keen={name="Keen",effects={{when="played",op="block",amount=1}}}},
	bindings={warm={name="Warm",effects={{when="rolled",op="block",amount=1,text="Gain some."}}},cold={name="Cold",effects={{when="played",op="draw",amount=1}}}},
	rewards={iron={name="A hot iron",%s}},
	rooms={forge={kind="%s",name="A warm place",text="Something glows.",reward="iron"%s}}}`

// Carving is right after you take something for a die. Two of its faces already
// have it.
func carvingGame(t *testing.T, what string) playerHands {
	t.Helper()
	h := handsOn(t, `{room="forge", dice={"bone","bone","bone","bone"}, carved={{die=2,face=2,enchant="keen"},{die=1,binding="warm"},{die=2,binding="cold"}},`+
		fmt.Sprintf(carvings, what, "chest", "")+`}`)
	h.press("claim", h.view.Active.ID)
	check.FatalIf(t, h.view.Decision != engine.Carve, "no carving: %s", h.view.Decision)
	return h
}

func (h playerHands) spotOf(die, face int) engine.ID {
	h.t.Helper()
	return h.spotOn(h.view.Dice[die-1].ID, face)
}

// The first click marks a face and shows how it would be. Nothing changes until
// the button.
func TestCarveWithTheMouse(t *testing.T) {
	h := carvingGame(t, `enchant="keen"`)
	h.pointAt("spot", h.spotOf(3, 5))
	d, up := h.dieShown(h.view.Dice[2])
	check.ErrorIf(t, up.Face != 5 || up.Enchant != "Keen" || d.Faces[4].Enchant != "Keen", "pointing shows %+v", up)
	check.ErrorIf(t, h.carvingHelp() != "Die 3 · face 5, from 5 to 5 with Keen", "%q", h.carvingHelp())
	_, ready := h.commandFor(zone{kind: "carve"})
	check.ErrorIf(t, ready, "there’s something to carve before you mark it")

	h.press("spot", h.spotOf(3, 5))
	check.ErrorIf(t, h.view.Decision != engine.Carve || h.view.Dice[2].Faces[4].Enchant != "", "one click carved it")
	h.press("spot", h.spotOf(4, 1)) // change your mind
	h.press("carve", 0)
	check.ErrorIf(t, h.view.Decision != engine.Table, "still at %s", h.view.Decision)
	check.ErrorIf(t, h.view.Dice[3].Faces[0].Enchant != "Keen" || h.view.Dice[2].Faces[4].Enchant != "", "%+v", h.view.Dice)
}

// The arrows go along the faces as you see them: three across on each die, and
// two down before the buttons.
func TestCarveWithTheKeyboard(t *testing.T) {
	h := carvingGame(t, `enchant="keen"`)
	h.keys(ebiten.KeyTab)
	h.isOn("spot", h.spotOf(1, 1))
	h.keys(ebiten.KeyArrowRight, ebiten.KeyArrowRight, ebiten.KeyArrowRight)
	h.isOn("spot", h.spotOf(2, 1))
	h.keys(ebiten.KeyArrowDown, ebiten.KeyArrowRight)
	h.isOn("spot", h.spotOf(2, 5))
	h.keys(ebiten.KeyEnter)
	h.isOn("carve", 0)
	h.keys(ebiten.KeyEscape) // back to the same face
	h.isOn("spot", h.spotOf(2, 5))
	check.ErrorIf(t, h.view.Decision != engine.Carve, "backing out turned it down")
	h.keys(ebiten.KeyEnter, ebiten.KeyEnter)
	check.ErrorIf(t, h.view.Decision != engine.Table || h.view.Dice[1].Faces[4].Enchant != "Keen", "%s %+v", h.view.Decision, h.view.Dice[1])
}

func TestOnlyFacesItWouldChange(t *testing.T) {
	h := carvingGame(t, `enchant="keen"`)
	spots := 0
	for _, z := range h.zones {
		spots += pick(z.kind == "spot", 1, 0)
	}
	check.ErrorIf(t, spots != 23 || h.spotOf(2, 2) >= 0, "%d faces to choose", spots)
	reached := map[zone]bool{}
	for range 30 {
		h.keys(ebiten.KeyTab)
		reached[h.nav] = true
	}
	check.ErrorIf(t, len(reached) != 25, "the keyboard reaches %d controls", len(reached))
}

// A binding goes on a whole die, and replaces the one it has.
func TestBindADie(t *testing.T) {
	h := carvingGame(t, `binding="warm"`)
	check.ErrorIf(t, h.spotOf(1, 0) >= 0, "you can bind a die that has it already")
	h.pointAt("spot", h.spotOf(4, 0))
	d, _ := h.dieShown(h.view.Dice[3])
	check.ErrorIf(t, d.Binding != "Warm" || d.Faces[2].Binding != "Warm", "%+v", d)
	h.pointAt("spot", h.spotOf(2, 0))
	d, _ = h.dieShown(h.view.Dice[1])
	check.ErrorIf(t, d.Binding != "Warm" || d.Faces[1].Binding != "Warm" || d.Faces[1].Enchant != "Keen", "replacing Cold shows %+v", d)
	check.ErrorIf(t, h.carvingHelp() != "Die 2 · Warm instead of Cold", "%q", h.carvingHelp())
	h.press("spot", h.spotOf(2, 0))
	h.keys(ebiten.KeyEnter)
	check.ErrorIf(t, h.view.Dice[1].Binding != "Warm" || h.view.Dice[3].Binding != "", "%+v", h.view.Dice)
}

// You may have paid for it, so half of a double-click mustn't turn it down.
func TestDoubleClickKeepsTheCarving(t *testing.T) {
	h := handsOn(t, `{room="forge", coins=3, `+fmt.Sprintf(carvings, `mark="ember"`, "shop", ",price=1")+`}`)
	x, y := h.find("buy", h.view.Active.ID)
	h.clickAt(x, y)
	check.FatalIf(t, h.view.Decision != engine.Carve, "nothing bought: %s", h.view.Decision)
	h.zones = []zone{{kind: "decline", x: x - 50, y: y - 50, w: 100, h: 100}}
	h.receive(input{x: x, y: y, pressed: true})
	h.handle()
	h.receive(input{x: x, y: y, released: true})
	h.handle()
	check.ErrorIf(t, h.view.Decision != engine.Carve, "the second click turned it down")
	h.Draw(h.screen)
	h.press("decline", 0)
	check.ErrorIf(t, h.view.Decision != engine.Table, "it can’t be turned down: %s", h.view.Decision)
}

// The first click closes the panel. The second is where a button is now.
func TestDoubleClickClosesOnePanel(t *testing.T) {
	for _, panel := range []string{"dice", "deck", "gear", "menu"} {
		h := carvingGame(t, `enchant="keen"`)
		x, y := h.find("decline", 0)
		h.openPanel(panel)
		h.Draw(h.screen)
		h.zones = nil // an empty part of the panel
		for range 2 {
			h.receive(input{x: x, y: y, pressed: true})
			h.handle()
			h.receive(input{x: x, y: y, released: true})
			h.handle()
			check.ErrorIf(t, h.panel != "" || h.view.Decision != engine.Carve, "%s: %q at %s", panel, h.panel, h.view.Decision)
			h.Draw(h.screen)
		}
	}
}

// There's nothing to back out of yet, so this opens the menu.
func TestEscapeWhenYouStartCarving(t *testing.T) {
	h := carvingGame(t, `enchant="keen"`)
	h.now += 1000
	h.keys(ebiten.KeyEscape)
	check.ErrorIf(t, h.panel != "menu", "no menu: %q", h.panel)
}

// Looking at your dice leaves the face you marked as it was.
func TestLookAtDiceWhileCarving(t *testing.T) {
	h := carvingGame(t, `enchant="keen"`)
	h.press("spot", h.spotOf(3, 5))
	marked := h.inspect
	h.keys(ebiten.KeyF)
	check.ErrorIf(t, h.panel != "dice", "no dice: %q", h.panel)
	h.pointAt("inspectDie", h.view.Dice[1].ID)
	check.ErrorIf(t, !strings.Contains(h.dieText(), "Keen"), "%q", h.dieText())
	h.pointAt("inspectDie", h.view.Dice[0].ID)
	check.ErrorIf(t, h.dieText() != "Warm: Gain some.", "%q", h.dieText())
	h.press("inspectDie", h.view.Dice[1].ID) // looking changes nothing
	h.press("close", 0)
	check.ErrorIf(t, h.panel != "" || h.inspect != marked, "%q %+v", h.panel, h.inspect)
}

// With nowhere to put it, you find out before you take it.
func TestNoSpotWarning(t *testing.T) {
	h := handsOn(t, `{room="forge", dice={"cinder","cinder","cinder","cinder"}, `+fmt.Sprintf(carvings, `mark="ember"`, "chest", "")+`}`)
	text := h.dialogueText(cellOf("reward.benefit"))
	check.ErrorIf(t, !strings.Contains(text, engine.NoSpot), "%q", text)
}

// The stack warns you before you go in.
func TestRoomWarnings(t *testing.T) {
	for _, c := range []struct {
		room engine.Room
		want string
	}{{engine.Room{}, "[]"}, {engine.Room{NoRoom: true}, "[{bag Won’t fit}]"}, {engine.Room{NoSpot: true}, "[{die No spot}]"}, {engine.Room{NoRoom: true, NoSpot: true}, "[{bag Won’t fit} {die No spot}]"}} {
		got := fmt.Sprint(warnings(c.room))
		check.ErrorIf(t, got != c.want, "%s, not %s", got, c.want)
	}
}
