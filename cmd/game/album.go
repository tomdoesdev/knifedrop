package main

import (
	"cmp"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// How many of each are kept. The busiest fights in scenarios/ have about 20 cards on the screen,
// and there could be a hand of 8 flying off as well. Each can take nearly 3 MB. Numbers with an
// edge are tiny, and there's one for everyone in a fight.
const (
	mostCards  = 32
	mostCarved = 64
)

// album is pictures that were put together while playing, by what's on them. A screen that shows
// more than it usually keeps still keeps all of its own.
type album[on comparable] struct {
	pages map[on]*page
	most  int
	drawn int // how many times the screen's been drawn
}

type page struct {
	sizes [4]*ebiten.Image // full size and up to three reductions, as requested
	used  int              // when it was last on the screen
}

func newAlbum[on comparable](most int) album[on] { return album[on]{pages: map[on]*page{}, most: most} }

// get draws a page on first use and marks it visible for this frame.
// Offscreen pages can be evicted only after every draw has been counted.
func (b *album[on]) get(key on, draw func() *ebiten.Image) *page {
	p := b.pages[key]
	if p == nil {
		p = &page{sizes: [4]*ebiten.Image{draw()}}
		b.pages[key] = p
	}
	p.used = b.drawn
	return p
}

// tidy lets go of the pages that have been off the screen for longest, if there are too many.
// It keeps every one that's on it now, or they'd have to be put together again each time. Call it
// once the screen's been drawn.
func (b *album[on]) tidy() {
	if over := len(b.pages) - b.most; over > 0 {
		b.drop(over)
	}
	b.drawn++
}

func (b *album[on]) drop(n int) {
	var away []on
	for key, each := range b.pages {
		if each.used < b.drawn {
			away = append(away, key)
		}
	}
	slices.SortFunc(away, func(x, y on) int { return cmp.Compare(b.pages[x].used, b.pages[y].used) })
	for _, key := range away[:min(n, len(away))] {
		b.pages[key].letGo()
		delete(b.pages, key)
	}
}

// A new run starts with new physical copies. Release the composed art
// and number labels together while the old scene is hidden.
func (b *album[on]) clear() {
	for _, p := range b.pages {
		p.letGo()
	}
	clear(b.pages)
}

func (p *page) letGo() {
	for _, img := range p.sizes {
		if img != nil {
			img.Deallocate()
		}
	}
}
