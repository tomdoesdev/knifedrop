package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/cmd/rebuild/internal/dialog"
	"knifedrop/engine"
)

// Geometry assertions use stable fixtures. Separate integration tests load
// the shipped Lua sheets and validate them without fixing their positions.
func testSheet(t *testing.T, name string) dialog.Sheet {
	t.Helper()
	sheets, err := dialog.Load(previewFiles(t))
	if err != nil {
		t.Fatal(err)
	}
	return sheets[name]
}

// Keyboard focus must follow exact button identities, even after resizing.
// A page drawn under an overlay cannot accept a stale activation.
func TestDialogueFocus(t *testing.T) {
	var a app
	a.view.Decision = engine.Pick
	a.area("inspectOffer", 10, 30, 60, 200, 300)
	a.area("keep", 10, 30, 400, 200, 80)
	a.area("keep", 20, 270, 400, 200, 80)
	a.focusControls(0)
	a.area("menu", 0, 1800, 0, 60, 60)
	a.key(ebiten.KeyTab)
	a.key(ebiten.KeyArrowRight)
	if !a.highlighted("keep", 20) {
		t.Fatal("focused another copy")
	}
	a.zones[2].y += 80
	a.key(ebiten.KeyArrowLeft)
	if !a.highlighted("keep", 10) {
		t.Fatal("lost focus after resize")
	}
	a.receive(input{x: 305, y: 500})
	if !a.highlighted("keep", 20) {
		t.Fatal("pointer did not reclaim focus")
	}
	a.click(zone{kind: "menu"})
	if a.dialogueKey(ebiten.KeyEnter) || a.view.Decision != engine.Pick {
		t.Fatal("menu consumed a paid choice")
	}
}

// Releasing the mouse before the next draw must not click through a
// freshly opened panel, including one opened by a keyboard shortcut.
func TestDialogueBlocksHeldClick(t *testing.T) {
	var a app
	a.view.Decision = engine.Table
	a.area("enter", 1, 0, 0, 400, 400)
	a.held = a.under()
	a.key(ebiten.KeyE)
	if a.panel != "gear" || a.under().kind != "" || a.held.kind != "" {
		t.Fatal("retained a live target beneath Equipment")
	}
}

// Editing a skin must never change which copy is shown. Compare several
// pages and make sure the empty state does not try to read a missing item.
func TestEquipmentPage(t *testing.T) {
	a := sandboxGame(t)
	s := testSheet(t, "equipment")
	for _, c := range s.Compose(0).Cells {
		if c.Index != -1 {
			t.Fatal("empty gear has a row")
		}
	}
	a.view.Gear = []engine.Item{{Name: "A"}, {Name: "B"}, {Name: "C"}, {Name: "D"}}
	a.page = 1
	if got := firstGearName(a, s); got != "D" {
		t.Fatalf("second page starts with %q", got)
	}
}

// Read the same binding used by the item list, including the page offset.
func firstGearName(a *app, s dialog.Sheet) string {
	page := s.Page(len(a.view.Gear), a.page)
	for _, c := range page.Cells {
		if c.Index == 0 && c.Node.Value == "item.name" {
			entry, _ := page.Bind(c)
			return a.dialogueText(entry)
		}
	}
	return ""
}

// The shared pen transform must cover the edges of the visible action.
// Use the same logical point across window sizes and pixel densities.
func TestDialogueButtonsResize(t *testing.T) {
	a := sandboxGame(t)
	a.view.Decision = engine.Pick
	s := testSheet(t, "keep_one")
	plan := s.Compose(3)
	for _, size := range [][3]int{{960, 540, 1}, {1280, 800, 2}, {1024, 768, 2}, {1600, 720, 1}} {
		w, h := a.resolution(size[0], size[1], float64(size[2]))
		a.fitScreen(w, h)
		x, y, k := plan.Place(s.Anchor, a.region(s.Anchor.Region))
		p := pen{}.sized(float64(w)/wide).to(x, y).sized(k)
		a.zones = nil
		for _, c := range plan.Cells {
			if c.Node.Action != "offer.keep" {
				continue
			}
			q := p.to(c.X+c.W/2, c.Y+c.H/2)
			width := min(c.W-12, 460.)
			a.panelArea(q, "keep", engine.ID(c.Index+1), -width/2, -48, width, 96)
			checkPointer(t, a, q, width/2-4, 41, "keep")
			checkPointer(t, a, q, width/2+4, 41, "")
		}
	}
}

// Focus follows the drawn controls in their actual order. Neither the HUD
// nor the dialog underneath a modal should leak into its tab sequence.
func TestDialogFocusUsesOnlyDrawnControls(t *testing.T) {
	var a app
	a.studio = &layoutPreview{}
	a.area("menu", 0, 0, 0, 50, 50)
	a.area("newControl", 3, 0, 80, 50, 50)
	a.area("page", 2, 0, 180, 50, 50)
	a.focusControls(1)
	a.key(ebiten.KeyTab)
	if !a.highlighted("newControl", 3) {
		t.Fatal("dialog action needed a keyboard whitelist")
	}
	a.key(ebiten.KeyArrowLeft)
	if !a.highlighted("page", 2) {
		t.Fatal("focus escaped to HUD")
	}
	a.openPanel("menu")
	if a.dialogueKey(ebiten.KeyEnter) {
		t.Fatal("underlying dialog remained active")
	}
}

// The entire grid collapses only when the deck is read-only. Restore the
// original cached layout as soon as one eligible copy becomes available.
func TestReadOnlyDeckReflow(t *testing.T) {
	var a app
	sheet := testSheet(t, "deck")
	view := a.dialoguePage(sheet, "deck", 9)
	for _, c := range view.Cells {
		if c.Node.Action == "entry.upgrade" {
			t.Fatal("invisible upgrade reserved space")
		}
	}
	a.choices = []engine.Command{{Action: "upgrade", Source: 7, Branch: 1}}
	enabled := a.dialoguePage(sheet, "deck", 9)
	if enabled.Height <= view.Height || enabled.Pages != view.Pages {
		t.Fatal("reflow changed paging or lost the upgrade row")
	}
}
