package main

import (
	"cmp"
	"errors"
	"image"
	"io/fs"
	"log"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/picture"
)

// gallery is the pictures from assets/look. Reading a big one takes longer than a frame, so
// prepare reads them in the background before they're needed. Asking for one that isn't ready
// still works, and only takes longer.
//
// Each picture comes with smaller copies of itself. The engine would make those by itself, but it
// puts each one in whatever texture it can find. One small symbol can then keep a texture of 4 MB
// from ever being let go.
type gallery struct {
	files    fs.FS
	ready    map[string]*texture
	wanted   map[string]bool // includes the incoming scene while the old one fades
	resident int             // bytes of uploaded source pixels, including reduced copies
	frame    int
	opaque   map[string]bool // which backdrops can hide a whole scene
	smaller  map[*ebiten.Image][]*ebiten.Image
	coming   map[string]*reading
	order    []string      // that they were asked for
	readers  chan struct{} // as many as can be read at once
}

type texture struct {
	img         *ebiten.Image
	bytes, used int
}

// reading is a picture on its way. Whoever asks for it first reads it, and anyone else waits.
type reading struct {
	sizes  func() []*image.RGBA // the biggest first, or nothing if there's no picture
	opaque bool
	done   atomic.Bool
}

func newGallery(files fs.FS) gallery {
	return gallery{
		files: files, opaque: map[string]bool{}, ready: map[string]*texture{}, wanted: map[string]bool{}, smaller: map[*ebiten.Image][]*ebiten.Image{},
		coming: map[string]*reading{}, readers: make(chan struct{}, min(4, max(1, runtime.GOMAXPROCS(0)-1))),
	}
}

// prepare starts reading pictures that'll be needed soon.
func (g *gallery) prepare(names ...string) {
	for _, name := range names {
		g.wanted[name] = true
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
		sizes, err := picture.Read(files, name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Print(err)
		}
		if len(sizes) > 0 && sizes[0].Rect.Dx() >= picture.Background {
			r.opaque = sizes[0].Opaque()
		}
		return sizes
	})
	return r
}

// find is a picture, or nothing if nobody's drawn it. The game works either way.
func (g *gallery) find(name string) *ebiten.Image {
	if t := g.ready[name]; t != nil {
		t.used = g.frame
		return t.img
	}
	r := g.coming[name]
	if r == nil {
		r = g.reading(name)
	}
	g.hang(name, r)
	return g.ready[name].img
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
	t := &texture{used: g.frame}
	g.ready[name] = t
	if len(sizes) == 0 {
		return
	}
	// Keep large art out of the shared atlas. A single persistent icon
	// can otherwise pin an entire atlas after its scene has gone.
	img := ebiten.NewImageFromImageWithOptions(sizes[0], &ebiten.NewImageFromImageOptions{
		Unmanaged: max(sizes[0].Rect.Dx(), sizes[0].Rect.Dy()) > 512,
	})
	t.img = img
	for _, size := range sizes {
		t.bytes += len(size.Pix)
	}
	g.resident += t.bytes
	for _, each := range sizes[1:] {
		g.smaller[img] = append(g.smaller[img], ebiten.NewImageFromImage(each))
	}
}

// Retire scene and encounter art only once the outgoing screen has
// finished drawing. Reuse shared actors and any already requested art.
// A cancelled decode cannot put a stale texture back in the gallery.
func (k *kit) retire(leaveRun bool) {
	if leaveRun {
		k.cards.clear()
		k.edged.clear()
	}
	g := &k.gallery
	for name := range g.ready {
		if g.expired(name, leaveRun) {
			g.drop(name)
		}
	}
	g.order = slices.DeleteFunc(g.order, func(name string) bool {
		if !g.expired(name, leaveRun) {
			return false
		}
		delete(g.coming, name)
		return true
	})
}

func (g *gallery) expired(name string, leaveRun bool) bool {
	if g.wanted[name] {
		return false
	}
	group, _, _ := strings.Cut(name, "/")
	switch group {
	case "symbols":
		return false
	case "halls", "doors", "cell", "stops", "rooms", "people", "board", "placed", "map":
		return true
	}
	return leaveRun
}

// Keep the active scene, recently drawn effects and imminent uploads.
// A large visible hand can exceed the budget until it leaves the screen.
const textureBudget = 128 << 20

func (g *gallery) tidy(budget int) {
	if g.resident > budget {
		g.evict(budget)
	}
	g.frame++
}

func (g *gallery) evict(budget int) {
	var away []string
	for name, t := range g.ready {
		if !g.wanted[name] && t.used < g.frame {
			away = append(away, name)
		}
	}
	slices.SortFunc(away, func(a, b string) int { return cmp.Compare(g.ready[a].used, g.ready[b].used) })
	for _, name := range away {
		g.drop(name)
		if g.resident <= budget {
			break
		}
	}
}

func (g *gallery) drop(name string) {
	t := g.ready[name]
	delete(g.ready, name)
	delete(g.opaque, name)
	g.resident -= t.bytes
	g.release(t.img)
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
