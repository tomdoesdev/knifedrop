package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
	"testing/fstest"
)

// drawn is a folder with one picture in it, called a.png.
func drawn(t *testing.T, w, h int) fstest.MapFS {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return fstest.MapFS{"a.png": {Data: b.Bytes()}}
}

func TestPicturesAreFoundHoweverTheyWereRead(t *testing.T) {
	g := newGallery(drawn(t, 64, 40))
	g.prepare("a", "nobody drew this", "a")
	if len(g.order) != 2 {
		t.Errorf("each picture should be read once: %q", g.order)
	}
	img := g.find("a")
	if img == nil || g.find("a") != img || g.find("nobody drew this") != nil {
		t.Error("it should find the one that's there, and only that")
	}
	if len(g.order)+len(g.coming) != 0 {
		t.Errorf("nothing should still be on its way: %q", g.order)
	}
	g.prepare("a")
	if len(g.order) != 0 {
		t.Error("it's already here, so there's nothing to read")
	}
}

func TestPreparedPicturesAreHungOnceTheyAreRead(t *testing.T) {
	g := newGallery(drawn(t, 64, 40))
	g.prepare("a")
	g.coming["a"].sizes() // waits for it
	g.hangSome()
	if g.ready["a"] == nil {
		t.Error("it's been read, so it should be ready")
	}
}

func TestTheSmallestCopyThatIsBigEnough(t *testing.T) {
	g := newGallery(drawn(t, 64, 40))
	img := g.find("a")
	for scale, want := range map[float64]int{2: 64, .5: 64, .49: 32, .25: 32, .2: 16, .01: 16} {
		if got := g.sized(img, scale).Bounds().Dx(); got != want {
			t.Errorf("at %v, it should be %d wide, and not %d", scale, want, got)
		}
	}
}

func TestBackgroundsHaveNoCopies(t *testing.T) {
	g := newGallery(drawn(t, background, 20))
	if n := len(g.smaller[g.find("a")]); n != 0 {
		t.Errorf("it has %d", n)
	}
}

func TestHalvingMixesEveryFourDots(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 5, 2)) // the last column's left out
	img.SetRGBA(0, 0, color.RGBA{200, 0, 0, 200})
	img.SetRGBA(1, 1, color.RGBA{0, 100, 0, 100})
	img.SetRGBA(3, 0, color.RGBA{0, 0, 40, 40})
	half := halved(img)
	if half.Rect != image.Rect(0, 0, 2, 1) {
		t.Fatalf("it's %v", half.Rect)
	}
	if a, b := half.RGBAAt(0, 0), half.RGBAAt(1, 0); a != (color.RGBA{50, 25, 0, 75}) || b != (color.RGBA{0, 0, 10, 10}) {
		t.Errorf("got %v and %v", a, b)
	}
}
