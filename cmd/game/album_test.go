package main

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// show is drawing a screen with these cards on it. It says how many had to be put together.
func (b *album) show(from, to int) int {
	fresh := 0
	for i := from; i < to; i++ {
		key := fmt.Sprint(i)
		if b.find(key) == nil {
			b.keep(key, ebiten.NewImage(1, 1))
			fresh++
		}
	}
	b.tidy()
	return fresh
}

func TestOldCardsAreLetGo(t *testing.T) {
	b := newAlbum()
	for i := range 10 * mostCards {
		b.show(i, i+5)
	}
	if len(b.pages) != mostCards {
		t.Errorf("it kept %d cards, and not %d", len(b.pages), mostCards)
	}
	if n := b.show(10*mostCards-1, 10*mostCards+4); n != 0 {
		t.Errorf("%d of the last cards it showed were gone", n)
	}
}

// A deck can be bigger than the album. It mustn't be put together again each time it's drawn.
func TestABigScreenKeepsItsCards(t *testing.T) {
	b := newAlbum()
	b.show(0, 5)
	b.show(5, 5+3*mostCards)
	for range 3 {
		if n := b.show(5, 5+3*mostCards); n != 0 {
			t.Fatalf("%d cards had to be put together again", n)
		}
	}
	b.show(0, 5)
	if len(b.pages) != mostCards {
		t.Errorf("it kept %d cards after the big screen closed, and not %d", len(b.pages), mostCards)
	}
}
