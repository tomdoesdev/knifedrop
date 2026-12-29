package main

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
	"knifedrop/player"
)

// The pixel budget changes the resolution, never the aspect ratio or the
// positions of controls relative to the visible play area.
func TestRenderResolution(t *testing.T) {
	for _, tc := range []struct{ limit, w, h, wantW, wantH int }{
		{0, 3840, 2160, 3840, 2160},
		{1280, 3840, 2160, 1280, 720},
		{1280, 1920, 1200, 1280, 800},
		{1280, 1024, 768, 1024, 768},
	} {
		a := app{maxWidth: tc.limit}
		w, h := a.resolution(float64(tc.w), float64(tc.h))
		check.ErrorIf(t, w != tc.wantW || h != tc.wantH, "%+v rendered at %dx%d", tc, w, h)
		k, x, y := a.fit()
		check.ErrorIf(t, x+wide*k/2 != float64(w)/2 || y+high*k/2 != float64(h)/2, "%+v off centre", tc)
	}
}

// Translucent mod art and the first frames of a panel still reveal the scene.
func TestOnlyOpaquePanelsHideTheScene(t *testing.T) {
	a := app{}
	a.kit = &kit{gallery: newGallery(nil)}
	a.openDeck()
	a.now = panelFade
	check.ErrorIf(t, a.covered(), "can't skip a scene without an opaque backdrop")
	a.kit.opaque["halls/stone"] = true
	check.ErrorIf(t, !a.covered(), "the deck covers the scene")
	a.panels[0].opened = a.now
	check.ErrorIf(t, a.covered(), "the deck is fading in")
	a.now += panelFade
	a.openMap()
	if _, deck := a.top().(*deckPanel); !deck {
		t.Fatal("missing map replaced the deck")
	}
	a.view.Row = &player.Row{}
	a.openMap()
	a.now += panelFade
	a.view.Row = nil
	check.ErrorIf(t, a.covered(), "there's no map to show")
	a.view.Row = &player.Row{}
	check.ErrorIf(t, !a.covered(), "the map covers the scene")
}

// The path layer must survive idle frames and change when the view,
// choices, or pixel coordinates change, even if the window doesn't resize.
func TestMapLayerLifetime(t *testing.T) {
	var layer pathLayer
	row := &player.Row{}
	screen := ebiten.NewImage(90, 60)
	defer screen.Deallocate()
	p := pen{on: screen, alpha: 1}
	draws := 0
	frame := func(p pen, panel overlay, want int) {
		t.Helper()
		layer.paint(p, row, panel, func(pen) { draws++ })
		layer.tidy()
		check.ErrorIf(t, draws != want, "redrew %d times, want %d", draws, want)
	}
	frame(p, nil, 1)
	frame(p, nil, 1)
	frame(p, &mapPanel{}, 2)
	row = &player.Row{}
	frame(p, &mapPanel{}, 3)
	frame(p.sized(.8), &mapPanel{}, 4)
	p.on = screen.SubImage(image.Rect(4, 6, 80, 54)).(*ebiten.Image)
	frame(p, &mapPanel{}, 5)
	frame(p, &mapPanel{}, 5)
	frame(p.faded(.5), &mapPanel{}, 6)
	check.ErrorIf(t, layer.img != nil, "an unused map still owns a screen-sized texture")
}

// Leaving a scene drops both resident copies and pending uploads. A
// later visit should read the original again.
func TestForgetScene(t *testing.T) {
	k := kit{gallery: newGallery(drawn(t, 64, 40))}
	g := &k.gallery
	first := g.find("a")
	g.prepare("people/departing", "keep")
	g.coming["people/departing"].read()
	delete(g.wanted, "people/departing")
	k.retire(false)
	g.tidy(0)
	check.FatalIf(t, g.resident == 0, "evicted visible art")
	g.tidy(0)
	check.FatalIf(t, g.resident != 0, "leaked texture bytes")
	check.ErrorIf(t, len(g.smaller)+len(g.ready) != 0, "old pictures are still resident")
	check.ErrorIf(t, len(g.order) != 1 || g.order[0] != "keep" || len(g.coming) != 1, "pending: %v", g.order)
	check.ErrorIf(t, g.find("a") == first, "reused a released texture")
}

// Only the ending and shared symbols survive a run, even below budget.
func TestFinishedRunReleasesDeck(t *testing.T) {
	k := kit{gallery: newGallery(nil), cards: newAlbum[string](mostCards)}
	for _, name := range []string{"cards/hit", "frames/card", "symbols/heart", "halls/won"} {
		k.ready[name] = &texture{}
	}
	k.wanted["halls/won"] = true
	k.cards.get("hit", func() *ebiten.Image { return ebiten.NewImage(16, 16) })
	k.retire(false)
	check.FatalIf(t, len(k.cards.pages) != 1 || k.ready["cards/hit"] == nil, "lost deck between rooms")
	a := &app{}
	a.kit = &k
	scene := a.destination(player.View{Ending: "done"}, nil)
	a.fliers = []flier{{}}
	scene.tick()
	check.FatalIf(t, len(k.cards.pages) != 1, "dropped a card in flight")
	a.fliers = nil
	scene.tick()
	check.ErrorIf(t, len(k.cards.pages) > 0 || len(k.ready) != 2 || k.ready["symbols/heart"] == nil || k.ready["halls/won"] == nil, "retained %v", k.ready)
}
