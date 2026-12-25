package sim

import (
	"errors"
	"slices"
)

// ErrNothingMoved is for resetting a board that you haven't changed.
var ErrNothingMoved = errors.New("everything's already where it started")

// Layout is where every card was as you began setting out the board, so you can go back to it.
// The cards are copies, because putting tools and monsters on top of each other changes them.
type Layout struct {
	Row  []*DelveCard `json:"row"`
	Hand []*DelveCard `json:"hand"`
	Belt []*DelveCard `json:"belt"`
}

func (l *Layout) clone() *Layout {
	if l == nil {
		return nil
	}
	return &Layout{Row: cloneCards(l.Row), Hand: cloneCards(l.Hand), Belt: cloneCards(l.Belt)}
}

// remember keeps how the board is now, for if you reset it. Nothing but moving cards can
// change them before you set off.
func (d *Delve) remember() {
	d.Start = (&Layout{Row: d.Row, Hand: d.Hand, Belt: d.Belt}).clone()
}

// canReset is only while you're setting out the board. A save from before there was a way to
// reset doesn't know how its board started.
func (d *Delve) canReset() error {
	switch {
	case d.Phase != Placing || d.Start == nil:
		return ErrNotNow
	case samePlaces(d.Row, d.Start.Row) && samePlaces(d.Hand, d.Start.Hand) && samePlaces(d.Belt, d.Start.Belt):
		return ErrNothingMoved
	}
	return nil
}

// reset puts every card back where it was when you began setting out the board.
func (d *Delve) reset() {
	was := d.Start.clone()
	d.Row, d.Hand, d.Belt = was.Row, was.Hand, was.Belt
}

// samePlaces is whether the same cards are in the same places, with the same on top of them.
func samePlaces(a, b []*DelveCard) bool {
	return slices.EqualFunc(a, b, func(c, o *DelveCard) bool {
		if c == nil || o == nil {
			return c == o
		}
		return slices.EqualFunc(c.stack(), o.stack(), func(c, o *DelveCard) bool { return c.Num == o.Num })
	})
}
