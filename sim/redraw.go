package sim

import (
	"errors"
	"slices"
)

var (
	ErrRedrawn   = errors.New("you can only redraw once each fight")
	ErrBadRedraw = errors.New("you can only redraw cards of your own that are in your hand")
)

func (c Command) redraw() ([]int, error) {
	nums := take(&c.Discard)
	return nums, c.noArguments()
}

// CanRedraw is whether you could still swap some of your hand for other cards. You can once a fight.
func (f *Fight) CanRedraw() bool {
	return f.Outcome == Ongoing && !f.redrawn && slices.ContainsFunc(f.Hand, f.redrawable)
}

func (f *Fight) redrawable(c Card) bool { return !c.Bonus(f.Catalog) }

func (f *Fight) canRedraw(nums []int) error {
	if f.redrawn {
		return ErrRedrawn
	}
	found := countWhere(f.Hand, func(c Card) bool { return f.redrawable(c) && slices.Contains(nums, c.Num) })
	return errorIf(len(nums) == 0 || found != len(nums), ErrBadRedraw)
}

// redraw deals the new cards before the old ones go back, so you only get one back if there's nothing else to draw.
func (f *Fight) redraw(nums []int) {
	f.redrawn = true
	var back, kept []Card
	for _, c := range f.Hand {
		if slices.Contains(nums, c.Num) {
			back = append(back, c)
		} else {
			kept = append(kept, c)
		}
	}
	f.Hand = kept
	others := min(len(back), len(f.Draw)+len(f.Discard))
	f.draw(others)
	f.Draw = slices.Concat(f.Draw, back) // a new pile, because a preview shares the old one
	f.shuffle(f.Draw)
	f.draw(len(back) - others)
	f.emit(Event{Kind: CardsRedrawn, Amount: len(back)})
}
