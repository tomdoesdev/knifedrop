package content

import (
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
		slot, ok := socket(item)
		if !ok {
			return Cost{}, false
		}
		c.Sockets = append(c.Sockets, slot)
	}
	return c, len(c.Sockets) <= 3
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

// Targeting legality is independent of a rank bonus.
func (c Card) Targeted() bool {
	if c.Aim || c.Damage > 0 || c.Delay > 0 || c.Interrupt || c.Dispel {
		return true
	}
	for _, e := range c.Effects {
		if e.When == "played" && ActionOf(e.Op).Targeted {
			return true
		}
	}
	return false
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
