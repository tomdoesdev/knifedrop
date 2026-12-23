package sim

import (
	"errors"
	"slices"
)

var (
	ErrNoChoice    = errors.New("choose what to do with that card")
	ErrNoDraw      = errors.New("your draw pile is empty")
	ErrWrongCount  = errors.New("choose as many cards as it lets you find")
	ErrNotInDraw   = errors.New("that isn't in your draw pile")
	ErrNotStrained = errors.New("you have no Strain to clear")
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
	case w == Clear && f.Strains() == 0:
		return ErrNotStrained
	case w == Heal && f.Health >= f.MaxHealth():
		return ErrFullHealth
	}
	return nil
}

// checkChoice also checks which cards you've asked for.
func (f *Fight) checkChoice(card CardKind, c Command) error {
	if err := f.CanChoose(card.Choose, c.Way); err != nil || c.Way != Find {
		return err
	}
	if len(c.Find) != f.Finds(card.Choose) {
		return ErrWrongCount
	}
	left := slices.Clone(f.Draw)
	for _, id := range c.Find {
		i := indexOf(left, id)
		if i < 0 {
			return ErrNotInDraw
		}
		takeOut(&left, i)
	}
	return nil
}

// carryOutChoice does the one you chose.
func (f *Fight) carryOutChoice(c Choices) {
	switch f.chosen.Way {
	case Find:
		for _, id := range f.chosen.Find {
			card := takeOut(&f.Draw, indexOf(f.Draw, id))
			f.Hand = append(f.Hand, card)
			f.emit(cardEvent(CardFound, card))
		}
	case Clear:
		for range c.Clear {
			f.clearStrain()
		}
	case Heal:
		f.heal(c.Heal)
	}
}

// clearStrain gets rid of one, starting with any you're holding.
func (f *Fight) clearStrain() {
	for _, pile := range []*[]Card{&f.Hand, &f.Draw, &f.Discard} {
		if i := indexOf(*pile, Strain); i >= 0 {
			card := takeOut(pile, i)
			f.Graveyard = append(f.Graveyard, card)
			f.emit(cardEvent(CardCleared, card))
			return
		}
	}
}
