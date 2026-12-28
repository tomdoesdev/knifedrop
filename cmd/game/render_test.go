package main

import (
	"image"
	"image/color"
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
	a := app{kit: &kit{gallery: newGallery(nil)}, over: "deck", now: panelFade}
	check.ErrorIf(t, a.covered(), "can't skip a scene without an opaque backdrop")
	a.kit.opaque["halls/stone"] = true
	check.ErrorIf(t, !a.covered(), "the deck covers the scene")
	a.opened = a.now
	check.ErrorIf(t, a.covered(), "the deck is fading in")
	a.now += panelFade
	a.over = "map"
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
	frame := func(p pen, panel string, want int) {
		t.Helper()
		layer.paint(p, row, panel, func(pen) { draws++ })
		layer.tidy()
		check.ErrorIf(t, draws != want, "redrew %d times, want %d", draws, want)
	}
	frame(p, "", 1)
	frame(p, "", 1)
	frame(p, "map", 2)
	row = &player.Row{}
	frame(p, "map", 3)
	frame(p.sized(.8), "map", 4)
	p.on = screen.SubImage(image.Rect(4, 6, 80, 54)).(*ebiten.Image)
	frame(p, "map", 5)
	frame(p, "map", 5)
	frame(p.faded(.5), "map", 6)
	check.ErrorIf(t, layer.img != nil, "an unused map still owns a screen-sized texture")
}

// Decoding in place must treat translucent edges like a fresh RGBA copy.
func TestPremultiply(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 256, 1))
	var want [256]color.RGBA
	for i := range want {
		c := color.NRGBA{187, 82, 255, uint8(i)}
		src.SetNRGBA(i, 0, c)
		want[i] = color.RGBAModel.Convert(c).(color.RGBA)
	}
	img := premultiply(src)
	for i, c := range want {
		check.ErrorIf(t, img.RGBAAt(i, 0) != c, "alpha %d gave %v, want %v", i, img.RGBAAt(i, 0), c)
	}
}

// Leaving a scene drops both resident copies and pending uploads. A
// later visit should read the original again.
func TestForgetScene(t *testing.T) {
	g := newGallery(drawn(t, 64, 40))
	first := g.find("a")
	g.prepare("another", "keep")
	g.coming["another"].sizes()
	g.forget("a")
	check.ErrorIf(t, len(g.smaller)+len(g.ready) != 0, "old pictures are still resident")
	check.ErrorIf(t, len(g.order) != 1 || g.order[0] != "keep" || len(g.coming) != 1, "pending: %v", g.order)
	check.ErrorIf(t, g.find("a") == first, "reused a released texture")
}
