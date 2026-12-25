package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // what the pictures are
	"io/fs"
	"log"
	"runtime"
	"slices"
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
	smaller map[*ebiten.Image][]*ebiten.Image
	coming  map[string]*reading
	order   []string      // that they were asked for
	readers chan struct{} // as many as can be read at once
}

// reading is a picture on its way. Whoever asks for it first reads it, and anyone else waits.
type reading struct {
	sizes func() []*image.RGBA // the biggest first, or nothing if there's no picture
	done  atomic.Bool
}

func newGallery(files fs.FS) gallery {
	return gallery{
		files: files, ready: map[string]*ebiten.Image{}, smaller: map[*ebiten.Image][]*ebiten.Image{},
		coming: map[string]*reading{}, readers: make(chan struct{}, min(4, max(1, runtime.NumCPU()-1))),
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
	g.hang(name, r.sizes())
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
		sizes := g.coming[name].sizes()
		g.hang(name, sizes)
		for _, each := range sizes {
			hung += len(each.Pix)
		}
	}
}

func (g *gallery) hang(name string, sizes []*image.RGBA) {
	if g.coming[name] != nil {
		delete(g.coming, name)
		g.order = slices.DeleteFunc(g.order, func(each string) bool { return each == name })
	}
	g.ready[name] = nil
	if len(sizes) == 0 {
		return
	}
	img := ebiten.NewImageFromImage(sizes[0])
	g.ready[name] = img
	for _, each := range sizes[1:] {
		g.smaller[img] = append(g.smaller[img], ebiten.NewImageFromImage(each))
	}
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
	b, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	from, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	size := from.Bounds().Size()
	img := image.NewRGBA(image.Rect(0, 0, size.X, size.Y))
	draw.Draw(img, img.Rect, from, from.Bounds().Min, draw.Src)
	if size.X >= background {
		return []*image.RGBA{img}, nil
	}
	return shrunk(img), nil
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
	for i := range half.Pix {
		x, y, part := i%half.Stride/4, i/half.Stride, i%4
		at := 2*y*img.Stride + 8*x + part
		below := at + img.Stride
		all := int(img.Pix[at]) + int(img.Pix[at+4]) + int(img.Pix[below]) + int(img.Pix[below+4])
		half.Pix[i] = uint8((all + 2) / 4)
	}
	return half
}
