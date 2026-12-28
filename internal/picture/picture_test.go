package picture

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

func TestHalvingMixesEveryFourDots(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 5, 2)) // the last column's left out
	img.SetRGBA(0, 0, color.RGBA{200, 0, 0, 200})
	img.SetRGBA(1, 1, color.RGBA{0, 100, 0, 100})
	img.SetRGBA(3, 0, color.RGBA{0, 0, 40, 40})
	half := halved(img)
	check.FatalIf(t, half.Rect != image.Rect(0, 0, 2, 1), "it's %v", half.Rect)
	if a, b := half.RGBAAt(0, 0), half.RGBAAt(1, 0); a != (color.RGBA{50, 25, 0, 75}) || b != (color.RGBA{0, 0, 10, 10}) {
		t.Errorf("got %v and %v", a, b)
	}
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

// Even translucent edges, odd dimensions and every smaller level must
// reach the GPU unchanged when switching to packaged artwork.
func TestPreparedPixels(t *testing.T) {
	pic := image.NewNRGBA(image.Rect(0, 0, 93, 117))
	for i := range pic.Pix {
		pic.Pix[i] = byte(i*83 + i/7)
	}
	var raw, packed bytes.Buffer
	check.NoError(t, png.Encode(&raw, pic))
	files := fstest.MapFS{"a.png": {Data: raw.Bytes()}}
	want, err := Read(files, "a")
	check.NoError(t, err)
	check.NoError(t, Pack(&packed, files, "a.png"))
	files = fstest.MapFS{"a.rgba": {Data: packed.Bytes()}}
	got, err := Read(files, "a")
	check.NoError(t, err)
	check.FatalIf(t, !reflect.DeepEqual(got, want), "packaging changed pixels or sizes")
	files["a.rgba"].Data = packed.Bytes()[:packed.Len()-1]
	_, err = Read(files, "a")
	check.FatalIf(t, err == nil, "accepted truncated pixels")
}

// One transparent pixel means an overlay must keep drawing the scene below.
func TestPreparedBackdrop(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, Background, 1))
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	for _, alpha := range []byte{255, 254} {
		img.Pix[len(img.Pix)-1] = alpha
		var raw, packed bytes.Buffer
		check.NoError(t, png.Encode(&raw, img))
		files := fstest.MapFS{"hall.png": {Data: raw.Bytes()}}
		check.NoError(t, Pack(&packed, files, "hall.png"))
		got, err := Read(fstest.MapFS{"hall.rgba": {Data: packed.Bytes()}}, "hall")
		check.NoError(t, err)
		check.ErrorIf(t, got.Backdrop != (alpha == 255), "alpha %d gave backdrop %t", alpha, got.Backdrop)
	}
}
