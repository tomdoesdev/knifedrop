package content

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// A cost is either a simultaneous set of sockets, a contribution over
// time, or free. Conditional bonuses are evaluated only after payment.
type Cost struct {
	Sockets []Socket
	Charge  int
}
type Socket struct {
	Low, High    int
	Parity, Mark string
	Same         bool // shows the same number as the cost's other matching dice
}

// Shown is what a die shows. A zero value is an empty socket.
type Shown struct {
	Value int
	Mark  string
}

// ParseCost is shared by the loader, editor and decision enumerator.
// A charge accepts a single roll per contribution until the target is met.
func ParseCost(s string) (Cost, bool) {
	if s == "free" {
		return Cost{}, true
	}
	if v, ok := strings.CutPrefix(s, "charge:"); ok {
		n, err := strconv.Atoi(v)
		return Cost{Charge: n, Sockets: []Socket{{Low: 1, High: 6}}}, err == nil && n >= 1 && n <= 999
	}
	var c Cost
	for _, item := range strings.Split(s, " and ") {
		slots, ok := sockets(item)
		if !ok {
			return Cost{}, false
		}
		c.Sockets = append(c.Sockets, slots...)
	}
	return c, len(c.Sockets) <= 3
}

// Dice that match need two sockets or more, so there's never room for two
// sets of them in one cost.
func sockets(item string) ([]Socket, bool) {
	if n, ok := strings.CutPrefix(item, "match:"); ok {
		count, err := strconv.Atoi(n)
		if err != nil || count < 2 || count > 3 {
			return nil, false
		}
		return slices.Repeat([]Socket{{Low: 1, High: 6, Same: true}}, count), true
	}
	slot, ok := socket(item)
	return []Socket{slot}, ok
}

func socket(item string) (Socket, bool) {
	slot := Socket{Low: 1, High: 6}
	switch item {
	case "any":
		return slot, true
	case "high":
		slot.Low = 4
		return slot, true
	case "odd", "even":
		slot.Parity = item
		return slot, true
	}
	if mark, ok := strings.CutPrefix(item, "mark:"); ok {
		slot.Mark = mark
		return slot, mark != ""
	}
	return numeric(item)
}

func numeric(item string) (Socket, bool) {
	a, b, has := strings.Cut(item, "-")
	if !has {
		b = a
	}
	low, err := strconv.Atoi(a)
	high, e := strconv.Atoi(b)
	return Socket{Low: low, High: high}, err == nil && e == nil && low > 0 && low <= high && high <= 6
}

func (s Socket) Fits(value int, mark string) bool {
	if value < s.Low || value > s.High || s.Mark != "" && s.Mark != mark {
		return false
	}
	switch s.Parity {
	case "odd":
		return value%2 == 1
	case "even":
		return value%2 == 0
	default:
		return true
	}
}

// Seated says if each die suits its own socket, and if the matching ones
// agree. Empty sockets don't count against it.
func Seated(sockets []Socket, dice [3]Shown) bool {
	same := 0
	for i, d := range dice {
		if d.Value != 0 && (i >= len(sockets) || !sockets[i].takes(d, &same)) {
			return false
		}
	}
	return true
}

// Takes remembers the number of the first matching die for the others.
func (s Socket) takes(d Shown, same *int) bool {
	if s.Same {
		*same = cmp.Or(*same, d.Value)
	}
	return s.Fits(d.Value, d.Mark) && (!s.Same || *same == d.Value)
}

// The orders are the ways to put up to three dice in their sockets. The one that
// changes nothing comes first.
var orders = [...][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {2, 1, 0}, {1, 2, 0}, {2, 0, 1}}

// Pays tries every order, so a socket that takes anything can't steal the die
// that another one needs.
func (c Cost) Pays(dice [3]Shown) bool {
	return slices.ContainsFunc(orders[:], func(o [3]int) bool {
		return Seated(c.Sockets, [3]Shown{dice[o[0]], dice[o[1]], dice[o[2]]})
	})
}

func (p *Pack) checkCost(v *checks, id string, card Card) {
	c, ok := ParseCost(card.Cost)
	v.want(ok, id, "unknown cost "+card.Cost)
	for _, s := range c.Sockets {
		if s.Mark != "" {
			refs(v, id, p.Marks, s.Mark)
		}
	}
	if card.Enchant != "" {
		refs(v, id, p.Marks, card.Enchant)
	}
}

// DamageAt keeps the extra reward independent of the legal target list.
func (c Card) DamageAt(rank int) int {
	for _, r := range c.BonusRanks {
		if r == rank {
			return c.Damage + c.RankBonus
		}
	}
	return c.Damage
}
