package sim

import (
	"errors"
	"slices"
)

var (
	ErrNoChoice   = errors.New("choose what to do with that card")
	ErrNoDraw     = errors.New("your draw pile is empty")
	ErrWrongCount = errors.New("choose the number of cards that it lets you find")
	ErrNotInDraw  = errors.New("that isn't in your draw pile")
)

// Finds is how many cards you'd get to choose. It's fewer if your draw pile is
// nearly empty.
func (f *Fight) Finds(c Choices) int { return min(c.Find, len(f.Draw)) }

// CanChoose says why one of a card's choices would do nothing now, or returns nil.
func (f *Fight) CanChoose(c Choices, w Way) error {
	switch {
	case !slices.Contains(c.Ways(), w):
		return ErrNoChoice
	case w == Find && len(f.Draw) == 0:
		return ErrNoDraw
	case w == Heal && f.Health >= f.MaxHealth():
		return ErrFullHealth
	}
	return nil
}

// checkChoice also checks which cards you've asked for.
func (f *Fight) checkChoice(card CardKind, c playInput) error {
	if err := f.CanChoose(card.Choose, c.Way); err != nil || c.Way != Find {
		return err
	}
	if len(c.Find) != f.Finds(card.Choose) {
		return ErrWrongCount
	}
	for i, num := range c.Find {
		if slices.Contains(c.Find[:i], num) || cardIndex(f.Draw, num) < 0 {
			return ErrNotInDraw
		}
	}
	return nil
}

// A repeat targets the original copies. A card already taken by the
// first use cannot be found again or replaced by a different copy.
func (f *Fight) carryOutChoice(c Choices) {
	switch f.chosen.Way {
	case Find:
		for _, num := range f.chosen.Find {
			i := cardIndex(f.Draw, num)
			if i < 0 {
				continue
			}
			card := takeOut(&f.Draw, i)
			f.Hand = append(f.Hand, card)
			f.emit(cardEvent(f.Catalog, CardFound, card))
		}
	case Heal:
		f.heal(c.Heal)
	}
}
