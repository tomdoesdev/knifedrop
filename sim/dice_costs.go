package sim

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// What a card takes: sockets that a die goes in, or a charge that builds up. dice_paying.go puts dice in them.

// Parity is for a socket that only takes odd or even numbers.
type Parity string

const (
	Odd  Parity = "odd"
	Even Parity = "even"
)

// Socket is a place on a card for one die.
type Socket struct {
	From   int    `json:"from,omitempty"` // the lowest number it takes
	To     int    `json:"to,omitempty"`   // the highest, or 0 if there isn't one
	Parity Parity `json:"parity,omitempty"`

	With   EnchantmentID `json:"with,omitempty"` // it has to be working on the die, whatever that shows
	Name   string        `json:"name,omitempty"` // what that's called
	Symbol string        `json:"symbol,omitempty"`
	Bad    bool          `json:"bad,omitempty"`
}

func (s Socket) takes(a Face) bool {
	return s.takesNumber(a.Shows) && (s.With == "" || slices.Contains(a.On, s.With))
}

func (s Socket) takesNumber(n int) bool {
	switch s.Parity {
	case Odd:
		return n%2 == 1
	case Even:
		return n%2 == 0
	}
	return n >= s.From && (s.To == 0 || n <= s.To)
}

// cheaper takes lower numbers. There's nothing lower than odd or even.
func (s Socket) cheaper(by int) Socket {
	if s.Parity == "" {
		most := s.To
		if most == 0 {
			most = dieSides
		}
		s.From = min(max(1, s.From-by), most)
	}
	return s
}

func (s Socket) String() string {
	number := s.number()
	if s.With == "" {
		return number
	}
	return strings.TrimSpace(cmp.Or(s.Name, string(s.With)) + " " + number)
}

// AnyNumber is whether it takes every number, so it only cares about an enchantment if it has one.
func (s Socket) AnyNumber() bool { return s.Parity == "" && s.From <= 1 && s.To == 0 }

func (s Socket) number() string {
	switch {
	case s.With != "" && s.AnyNumber():
		return ""
	case s.Parity != "":
		return string(s.Parity)
	case s.To == 0 && s.From >= dieSides, s.From == s.To:
		return strconv.Itoa(s.From)
	case s.To == 0:
		return fmt.Sprintf("%d or higher", s.From)
	}
	return fmt.Sprintf("%d to %d", s.From, s.To)
}

// seats is which socket each die goes in, in any order. There can be sockets left over, but not dice.
func seats(sockets []Socket, shows []Face, used []int) ([]int, bool) {
	if len(used) == len(shows) {
		return used, true
	}
	for i := range sockets {
		if all, ok := seatIn(sockets, shows, used, i); ok {
			return all, true
		}
	}
	return nil, false
}

// seatIn puts the next die in one socket, and then finds somewhere for the rest.
func seatIn(sockets []Socket, shows []Face, used []int, i int) ([]int, bool) {
	if slices.Contains(used, i) || !sockets[i].takes(shows[len(used)]) {
		return nil, false
	}
	return seats(sockets, shows, append(slices.Clone(used), i))
}

// DiceCost is what a card takes. It has sockets, or a charge, or neither if it's free.
type DiceCost struct {
	Sockets []Socket `json:"sockets,omitempty"`
	Charge  int      `json:"charge,omitempty"` // what has to add up before it happens
	Held    int      `json:"held,omitempty"`   // how much of that it has already
}

// Size is roughly how many dice it takes, to compare it with other costs.
func (p DiceCost) Size() int { return len(p.Sockets) + (p.Charge+averageDie-1)/averageDie }

// Left is how much more charge it needs.
func (p DiceCost) Left() int { return max(0, p.Charge-p.Held) }

func (p DiceCost) String() string {
	switch {
	case p.Charge > 0:
		return fmt.Sprintf("charge %d of %d", p.Held, p.Charge)
	case len(p.Sockets) > 0:
		return strings.Join(project(p.Sockets, Socket.String), " and ")
	}
	return "free"
}

// check says why some dice wouldn't pay for it.
func (p DiceCost) check(shows []Face) error {
	if p.Charge == 0 {
		return cmp.Or(errorIf(len(shows) > len(p.Sockets), ErrSpareDie), errorIf(len(shows) < len(p.Sockets) || !p.fits(shows), ErrWrongDice))
	}
	return cmp.Or(errorIf(p.Left() > 0, ErrNotFull), errorIf(len(shows) > 0, ErrSpareDie))
}

// charge says why some dice couldn't go towards it. The last one can be more than it needs.
func (p DiceCost) charge(shows []Face) error {
	switch {
	case p.Left() == 0:
		return ErrFull
	case len(shows) == 0:
		return ErrChooseDie
	}
	least := slices.MinFunc(shows, func(a, b Face) int { return a.Shows - b.Shows }).Shows
	return errorIf(sumOfFaces(shows)-least >= p.Left(), ErrSpareDie)
}

func (p DiceCost) fits(shows []Face) bool {
	_, ok := p.Seats(shows)
	return ok
}

// Seats is which socket each die goes in, by what it shows. It's false if any of them can't have one of its own. You
// might not have filled every socket yet.
func (p DiceCost) Seats(shows []Face) ([]int, bool) { return seats(p.Sockets, shows, nil) }

// Pays is whether these dice are exactly what it takes.
func (p DiceCost) Pays(shows []Face) bool { return p.check(shows) == nil }

// Cheapest is the lowest dice that pay for it, by where they are in the list. If they show the same, it's the ones with
// fewer enchantments. It always uses the first few, which you've already chosen.
func (p DiceCost) Cheapest(shows []Face, chosen int) (at []int, ok bool) {
	face := func(i int) Face { return shows[i] }
	lower := func(a, b []int) int {
		value := func(i int) int { return shows[i].Shows }
		special := func(i int) int { return len(shows[i].On) }
		return cmp.Or(cmp.Compare(sumOf(a, value), sumOf(b, value)), cmp.Compare(len(a), len(b)), cmp.Compare(sumOf(a, special), sumOf(b, special)))
	}
	for _, some := range setsWith(len(shows), chosen) {
		if p.Pays(project(some, face)) && (!ok || lower(some, at) < 0) {
			at, ok = some, true
		}
	}
	return at, ok
}

// setsWith is every way to choose from n things, if you have to choose the first few.
func setsWith(n, first int) [][]int {
	all := [][]int{nil}
	for i := range n {
		more := slices.Clone(all)
		for j := range more {
			more[j] = append(slices.Clone(more[j]), i)
		}
		if i < first {
			all = nil
		}
		all = append(all, more...)
	}
	return all
}

// DiceCost is what a card takes now, whoever you aim it at.
func (f *Fight) DiceCost(card Card) DiceCost { return f.diceCostOn(card, You) }

// diceCostOn is the same if you aim it at someone.
func (f *Fight) diceCostOn(card Card, target Subject) DiceCost {
	if !f.RollsDice() {
		return DiceCost{}
	}
	cost := f.kind(card).diceCost(f.cheaper(card, target))
	if cost.Charge > 0 {
		cost.Held = card.Charge
	}
	return cost
}

// CostVaries is whether what a card costs depends on who you aim it at now.
func (f *Fight) CostVaries(card Card) bool {
	kind := f.kind(card)
	if !kind.Targeted || len(f.Enemies) < 2 {
		return false
	}
	cost := func(e Enemy) string { return f.diceCostOn(card, e.Subject()).String() }
	usual := cost(f.Enemies[0])
	return slices.ContainsFunc(f.Enemies[1:], func(e Enemy) bool { return cost(e) != usual })
}

// DiceCost is what a card takes before anything changes it.
func (c CardKind) DiceCost() DiceCost { return c.diceCost(0) }

func (c CardKind) diceCost(cheaper int) DiceCost {
	switch {
	case c.Item():
		return DiceCost{}
	case c.Charge > 0:
		return DiceCost{Charge: max(1, c.Charge-cheaper)}
	case len(c.Sockets) > 0:
		return DiceCost{Sockets: project(c.Sockets, func(s Socket) Socket { return s.cheaper(cheaper) })}
	}
	return DiceCost{}
}

// DiceCostAt is the same for whoever's in a rank.
func (f *Fight) DiceCostAt(card Card, at Rank) DiceCost {
	return f.diceCostOn(card, f.playedTarget(card, at))
}

// readCost reads what a card costs, written the way you'd say it. It's free if it doesn't say.
func (in *interpreter) readCost(d *definition, c *CardKind) {
	if !d.has("cost") {
		return
	}
	text := d.text("cost")
	cost, ok := diceCostOf(text)
	d.reject(!ok, "cost can't be %q. Write a die it takes, such as \"3+\", \"1-6\", \"odd\" or \"even\". For 2 dice, write \"odd and even\". It can also be \"charge 12\" or \"free\"", text)
	for i, s := range cost.Sockets {
		if s.With != "" {
			e, known := in.enchantments[s.With]
			d.reject(!known, "cost: there's no enchantment called %q", s.With)
			cost.Sockets[i].Name, cost.Sockets[i].Symbol, cost.Sockets[i].Bad = e.Name, e.Symbol, e.Bad
		}
	}
	c.Sockets, c.Charge = cost.Sockets, cost.Charge
	c.Cost = cost.Size()
}

// averageDie turns a charge into a rough number of dice, to compare it with other costs.
const averageDie = 4

// diceCostOf reads a cost in dice, such as "odd and even" or "charge 12".
func diceCostOf(text string) (DiceCost, bool) {
	if text == "free" {
		return DiceCost{}, true
	}
	if n, charged := strings.CutPrefix(text, "charge "); charged {
		charge, err := strconv.Atoi(n)
		return DiceCost{Charge: charge}, err == nil && charge > 0
	}
	var p DiceCost
	for _, each := range strings.Split(text, " and ") {
		s, ok := socketOf(each)
		if !ok {
			return DiceCost{}, false
		}
		p.Sockets = append(p.Sockets, s)
	}
	return p, len(p.Sockets) <= mostSockets
}

// costWords are for the rest of a cost, so an enchantment can't be called any of them.
var costWords = []string{"free", "charge", "and", string(Odd), string(Even)}

var isID = regexp.MustCompile(`^[a-z][a-z0-9_]*$`).MatchString

// socketOf reads what one die has to be, such as "4+", "wolf", or "wolf 4+" for both.
func socketOf(text string) (Socket, bool) {
	name, number, both := strings.Cut(text, " ")
	if !isID(name) || slices.Contains(costWords, name) {
		return numberOf(text)
	}
	var s Socket
	ok := true
	if both {
		s, ok = numberOf(number)
	}
	s.With = EnchantmentID(name)
	return s, ok
}

// numberOf reads "3+" for that number or higher, "1-3" for a range, "6" for only that number, and "odd" or "even".
func numberOf(text string) (Socket, bool) {
	if p := Parity(text); p == Odd || p == Even {
		return Socket{Parity: p}, true
	}
	if from, higher := strings.CutSuffix(text, "+"); higher {
		n, ok := dieSide(from)
		return Socket{From: n}, ok
	}
	first, last, ranged := strings.Cut(text, "-")
	from, a := dieSide(first)
	if !ranged {
		return Socket{From: from, To: from}, a
	}
	to, b := dieSide(last)
	return Socket{From: from, To: to}, a && b && from <= to
}

func dieSide(text string) (int, bool) {
	n, err := strconv.Atoi(text)
	return n, err == nil && n >= 1 && n <= dieSides
}
