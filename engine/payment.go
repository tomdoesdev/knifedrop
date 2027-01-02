package engine

import "cmp"

// Price ranks a payment. Leave the dice that you're holding until last. Then
// spend the lowest total first, then the fewest dice, then the fewest marks,
// then the fewest enchants. Tray order breaks a tie.
type price struct{ held, sum, count, marked, enchanted int }

func priceOf(rolls []Roll, c Command) price {
	var p price
	for _, d := range rolls {
		if c.Pays(d.ID) {
			if d.Held {
				p.held++
			}
			p.sum += d.Value
			p.count++
			p.marked += min(1, len(d.MarkID))
			p.enchanted += min(1, len(d.Enchant))
		}
	}
	return p
}

func (p price) less(q price) bool {
	return cmp.Or(cmp.Compare(p.held, q.held), cmp.Compare(p.sum, q.sum), cmp.Compare(p.count, q.count), cmp.Compare(p.marked, q.marked), cmp.Compare(p.enchanted, q.enchanted)) < 0
}

// Cheapest is what you'd pay with if you don't choose the dice. It only ranks
// what the engine already offers. Without any offers, it's an empty command.
func Cheapest(rolls []Roll, offers []Command) Command {
	var best Command
	var cost price
	for i, c := range offers {
		if p := priceOf(rolls, c); i == 0 || p.less(cost) {
			best, cost = c, p
		}
	}
	return best
}
