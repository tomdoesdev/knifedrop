package main

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // what the pictures are
	"io/fs"
	"log"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
)

// gallery is the pictures from assets/look. Reading a big one takes longer than a frame, so
// prepare reads them in the background before they're needed. Asking for one that isn't ready
// still works, and only takes longer.
//
// Each picture comes with smaller copies of itself. The engine would make those by itself, but it
// puts each one in whatever texture it can find. One small symbol can then keep a texture of 4 MB
// from ever being let go.
type gallery struct {
	files   fs.FS
	ready   map[string]*ebiten.Image // by file, or nothing if there isn't one
	opaque  map[string]bool          // which backdrops can hide a whole scene
	smaller map[*ebiten.Image][]*ebiten.Image
	coming  map[string]*reading
	order   []string      // that they were asked for
	readers chan struct{} // as many as can be read at once
}

// reading is a picture on its way. Whoever asks for it first reads it, and anyone else waits.
type reading struct {
	sizes  func() []*image.RGBA // the biggest first, or nothing if there's no picture
	opaque bool
	done   atomic.Bool
}

func newGallery(files fs.FS) gallery {
	return gallery{
		files: files, opaque: map[string]bool{}, ready: map[string]*ebiten.Image{}, smaller: map[*ebiten.Image][]*ebiten.Image{},
		coming: map[string]*reading{}, readers: make(chan struct{}, min(4, max(1, runtime.GOMAXPROCS(0)-1))),
	}
}

// prepare starts reading pictures that'll be needed soon.
func (g *gallery) prepare(names ...string) {
	for _, name := range names {
		_, ready := g.ready[name]
		if ready || g.coming[name] != nil {
			continue
		}
		r := g.reading(name)
		g.coming[name], g.order = r, append(g.order, name)
		go func() {
			g.readers <- struct{}{}
			r.sizes()
			<-g.readers
		}()
	}
}

func (g *gallery) reading(name string) *reading {
	files, r := g.files, &reading{}
	r.sizes = sync.OnceValue(func() []*image.RGBA {
		defer r.done.Store(true)
		sizes, err := readPicture(files, name+".png")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Print(err)
		}
		if len(sizes) > 0 && sizes[0].Rect.Dx() >= background {
			r.opaque = sizes[0].Opaque()
		}
		return sizes
	})
	return r
}

// find is a picture, or nothing if nobody's drawn it. The game works either way.
func (g *gallery) find(name string) *ebiten.Image {
	if img, ok := g.ready[name]; ok {
		return img
	}
	r := g.coming[name]
	if r == nil {
		r = g.reading(name)
	}
	g.hang(name, r)
	return g.ready[name]
}

// hangSome gives the engine whatever's been read, but only a little each time, because that's
// slow as well.
func (g *gallery) hangSome() {
	const most = 4 << 20 // bytes
	for hung := 0; hung < most; {
		i := slices.IndexFunc(g.order, func(name string) bool { return g.coming[name].done.Load() })
		if i < 0 {
			return
		}
		name := g.order[i]
		r := g.coming[name]
		g.hang(name, r)
		for _, each := range r.sizes() {
			hung += len(each.Pix)
		}
	}
}

func (g *gallery) hang(name string, r *reading) {
	sizes := r.sizes()
	if r.opaque {
		g.opaque[name] = true
	}
	if g.coming[name] != nil {
		delete(g.coming, name)
		g.order = slices.DeleteFunc(g.order, func(each string) bool { return each == name })
	}
	g.ready[name] = nil
	if len(sizes) == 0 {
		return
	}
	// A hall can grow the shared atlas by hundreds of megabytes, then
	// a single icon can keep that texture alive after leaving the hall.
	img := ebiten.NewImageFromImageWithOptions(sizes[0], &ebiten.NewImageFromImageOptions{
		Unmanaged: sizes[0].Rect.Dx() > 1024,
	})
	g.ready[name] = img
	for _, each := range sizes[1:] {
		g.smaller[img] = append(g.smaller[img], ebiten.NewImageFromImage(each))
	}
}

// forget releases a scene's textures together with their smaller copies.
// A reader already decoding one may finish, but cannot upload it later.
func (g *gallery) forget(prefix string) {
	for name, img := range g.ready {
		if strings.HasPrefix(name, prefix) {
			delete(g.ready, name)
			delete(g.opaque, name)
			g.release(img)
		}
	}
	g.order = slices.DeleteFunc(g.order, func(name string) bool {
		if !strings.HasPrefix(name, prefix) {
			return false
		}
		delete(g.coming, name)
		return true
	})
}

func (g *gallery) release(img *ebiten.Image) {
	if img == nil {
		return
	}
	for _, small := range g.smaller[img] {
		small.Deallocate()
	}
	delete(g.smaller, img)
	img.Deallocate()
}

// sized is whichever copy of a picture is best at this scale. It's the smallest one that's still
// at least as big as it'll be drawn.
func (g *gallery) sized(img *ebiten.Image, scale float64) *ebiten.Image {
	for _, each := range g.smaller[img] {
		if scale >= .5 {
			break
		}
		img, scale = each, scale*2
	}
	return img
}

// Backgrounds this wide are hardly ever drawn small enough to need a smaller copy, and it'd be big.
const background = 2000

func readPicture(files fs.FS, name string) ([]*image.RGBA, error) {
	file, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	from, _, decodeErr := image.Decode(file)
	err = errors.Join(decodeErr, file.Close())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	img := premultiply(from)
	if img.Rect.Dx() >= background {
		return []*image.RGBA{img}, nil
	}
	return shrunk(img), nil
}

// premultiply takes ownership of the decoder's pixels. PNGs normally
// arrive in one of these two four-byte formats. Reuse that buffer even
// when alpha needs converting, saving a full-size copy per background.
func premultiply(from image.Image) *image.RGBA {
	var dst *image.RGBA
	switch src := from.(type) {
	case *image.RGBA:
		return src
	case *image.NRGBA:
		dst = &image.RGBA{Pix: src.Pix, Stride: src.Stride, Rect: src.Rect}
	default:
		dst = image.NewRGBA(from.Bounds())
	}
	draw.Draw(dst, dst.Rect, from, from.Bounds().Min, draw.Src)
	return dst
}

// shrunk is a picture, and copies of it that are each half as big as the last.
func shrunk(img *image.RGBA) []*image.RGBA {
	const copies, smallest = 3, 8
	sizes := []*image.RGBA{img}
	for range copies {
		if min(img.Rect.Dx(), img.Rect.Dy()) < 2*smallest {
			break
		}
		img = halved(img)
		sizes = append(sizes, img)
	}
	return sizes
}

// halved makes one dot from every four.
func halved(img *image.RGBA) *image.RGBA {
	half := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx()/2, img.Rect.Dy()/2))
	// Walk adjacent pixel pairs in each row. Width and height round
	// down, so neither an odd edge nor row padding enters the average.
	for y := range half.Rect.Dy() {
		top := img.Pix[2*y*img.Stride:]
		bottom := top[img.Stride:]
		row := half.Pix[y*half.Stride:]
		for x := range half.Rect.Dx() {
			a, b := top[x*8:][:8], bottom[x*8:][:8]
			for i := range 4 {
				sum := int(a[i]) + int(a[i+4]) + int(b[i]) + int(b[i+4])
				row[x*4+i] = uint8((sum + 2) / 4)
			}
		}
	}
	return half
}
