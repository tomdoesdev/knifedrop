package main

import (
	"cmp"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// mostCards is how many are kept. The busiest fights in scenarios/ have about 20 on the screen,
// and there could be a hand of 8 flying off as well. Each can take 4 MB. A screen that shows
// more than this still keeps all of its own.
const mostCards = 32

// album is the cards that have been put together, by what's on them.
type album struct {
	pages map[string]*page
	drawn int // how many times the screen's been drawn
}

type page struct {
	img  *ebiten.Image
	used int // when it was last on the screen
}

func newAlbum() album { return album{pages: map[string]*page{}} }

// find is a card, or nothing if it has to be put together.
func (b *album) find(key string) *ebiten.Image {
	found := b.pages[key]
	if found == nil {
		return nil
	}
	found.used = b.drawn
	return found.img
}

func (b *album) keep(key string, img *ebiten.Image) { b.pages[key] = &page{img, b.drawn} }

// tidy lets go of the cards that have been off the screen for longest, if there are too many.
// It keeps every one that's on it now, or they'd have to be put together again each time. Call it
// once the screen's been drawn.
func (b *album) tidy() {
	if over := len(b.pages) - mostCards; over > 0 {
		b.drop(over)
	}
	b.drawn++
}

func (b *album) drop(n int) {
	var away []string
	for key, each := range b.pages {
		if each.used < b.drawn {
			away = append(away, key)
		}
	}
	slices.SortFunc(away, func(x, y string) int { return cmp.Compare(b.pages[x].used, b.pages[y].used) })
	for _, key := range away[:min(n, len(away))] {
		b.pages[key].img.Deallocate()
		delete(b.pages, key)
	}
}
