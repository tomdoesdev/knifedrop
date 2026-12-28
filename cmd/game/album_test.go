package main

import (
	"fmt"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/internal/check"
)

// show is drawing a screen with these cards on it. It says how many had to be put together.
func show(b *album[string], from, to int) int {
	fresh := 0
	for i := from; i < to; i++ {
		b.get(fmt.Sprint(i), func() *ebiten.Image {
			fresh++
			return ebiten.NewImage(1, 1)
		})
	}
	b.tidy()
	return fresh
}

func TestOldCardsAreLetGo(t *testing.T) {
	b := newAlbum[string](mostCards)
	for i := range 10 * mostCards {
		show(&b, i, i+5)
	}
	check.ErrorIf(t, len(b.pages) != mostCards, "it kept %d cards, and not %d", len(b.pages), mostCards)
	if n := show(&b, 10*mostCards-1, 10*mostCards+4); n != 0 {
		t.Errorf("%d of the last cards it showed were gone", n)
	}
}

// A deck can be bigger than the album. It mustn't be put together again each time it's drawn.
func TestABigScreenKeepsItsCards(t *testing.T) {
	b := newAlbum[string](mostCards)
	show(&b, 0, 5)
	show(&b, 5, 5+3*mostCards)
	for range 3 {
		if n := show(&b, 5, 5+3*mostCards); n != 0 {
			t.Fatalf("%d cards had to be put together again", n)
		}
	}
	show(&b, 0, 5)
	check.ErrorIf(t, len(b.pages) != mostCards, "it kept %d cards after the big screen closed, and not %d", len(b.pages), mostCards)
}
