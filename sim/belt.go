package sim

import (
	"cmp"
	"slices"
)

// Your belt is the one thing that works in the board and in a fight. It belongs to
// the board. A fight is given items to use, and never sees the cards they're from.

// usualBelt is how many slots there are if nobody in particular is wearing it.
const usualBelt = 3

// BeltSlots is how many things their belt holds. It's full when they set off, so
// that's however many they start with.
func (id AdventurerID) BeltSlots() int { return cmp.Or(len(id.Kind().Belt), usualBelt) }

// InFight is the item this card is in a fight, or nothing if it's only for the board.
func (c *DelveCard) InFight() CardID {
	items := c.Kind().InFight
	if len(items) == 0 {
		return ""
	}
	return items[min(c.Level, len(items))-1]
}

// charges is how many uses it had to begin with, or 0 if it only ever had one.
func (c *DelveCard) charges() int {
	if c.InFight() == "" {
		return 0
	}
	return c.InFight().Kind().Charges
}

// UsesLeft is how many more times you could use it, or 0 if it only ever had one.
func (c *DelveCard) UsesLeft() int { return max(0, c.charges()-c.Spent) }

// Which is the number that tells two of the same item apart. On a run, it's the
// number of the card in the board.
func (c Card) Which() int { return cmp.Or(c.From, c.Num) }

// ready is everything on your belt that you could use in a fight.
func (d *Delve) ready(you *Person) []Card {
	var items []Card
	for _, c := range d.Belt {
		if c == nil || c.InFight() == "" {
			continue
		}
		item := you.newCard(c.InFight())
		item.From, item.Spent = c.Num, c.Spent
		items = append(items, item)
	}
	return items
}

// keep empties the slot of anything you used up in a fight.
func (d *Delve) keep(left []Card) {
	for slot, c := range d.Belt {
		if c == nil || c.InFight() == "" {
			continue
		}
		i := slices.IndexFunc(left, func(item Card) bool { return item.From == c.Num })
		if i < 0 {
			d.Belt[slot] = nil
			continue
		}
		c.Spent = left[i].Spent
	}
}
