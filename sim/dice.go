package sim

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// Some adventurers pay for cards with dice, and not with exertion. You roll them as your turn
// starts, and lose any you haven't used when it ends. docs/dice-plan.md says why.

const (
	dieSides    = 6
	mostDice    = 8 // that you can roll each turn, or there'd be too many ways to pay for a card
	mostSockets = 3
)

// Die is one you've rolled. It has faces of its own, so that one could be different from the rest.
type Die struct {
	Num   int // no two in a fight are the same
	Shows int
	faces [dieSides]int // from the lowest
}

var plainFaces = [dieSides]int{1, 2, 3, 4, 5, 6}

func (d Die) highest() int { return d.faces[dieSides-1] }

// opposite is what's on the other side, so that a 1 is under a 6.
func (d Die) opposite() int { return d.faces[0] + d.highest() - d.Shows }

// tray is all of your dice. It's empty for anyone who uses exertion.
type tray struct {
	Dice     []Die // the ones you haven't used this turn
	Kept     []Die // set aside for next turn
	Borrowed bool  // you've taken one from your next turn
	repaying bool  // you did that last turn, so you rolled fewer
	perTurn  int
	coming   int        // how many you'll roll next, before later
	later    int        // how many more you'll roll next turn than usual, which can be fewer
	used     int        // how many you've put on cards this turn, before the one you're playing
	rolled   int        // how many in this fight, to number the next one
	luck     *rand.Rand // apart from the cards, so rolling never changes what you draw
}

// diceStream keeps rolls apart from shuffles, which are stream 0 of the same seed.
const diceStream = 1

func newTray(seed uint64, perTurn int) tray {
	return tray{perTurn: perTurn, coming: perTurn, luck: rand.New(rand.NewPCG(seed, diceStream))}
}

// fork is a separate copy that doesn't know what you'll roll.
func (t tray) fork(seed uint64) tray {
	t.Dice, t.Kept, t.luck = slices.Clone(t.Dice), slices.Clone(t.Kept), rand.New(rand.NewPCG(seed, diceStream))
	return t
}

var (
	ErrNoDice    = errors.New("you don't roll dice")
	ErrNoDie     = errors.New("you don't have a die like that")
	ErrWrongDice = errors.New("those dice don't fit that card")
	ErrSpareDie  = errors.New("you don't need all of those dice")
	ErrNoCharge  = errors.New("you can't charge that card")
	ErrChooseDie = errors.New("choose at least 1 die")
	ErrNotFull   = errors.New("fill that card before you play it")
	ErrFull      = errors.New("that card is already full, so you can play it")
	ErrBorrowed  = errors.New("you've already borrowed a die this turn")
	ErrRepaying  = errors.New("you borrowed a die last turn, so you can't borrow one now")
	ErrSameDice  = errors.New("those dice already match")
	ErrRaise     = errors.New("choose a higher number that's on the die")
	ErrTooHurt   = errors.New("you don't have enough health to raise it that far")
)

// RollsDice is whether you pay with dice in this fight.
func (f *Fight) RollsDice() bool { return f.perTurn > 0 }

// NextDice is how many you'd have next turn, if you ended this one now.
func (f *Fight) NextDice() int {
	if !f.RollsDice() {
		return 0
	}
	return diceBetween(f.comingDice()+f.later) + len(f.Kept)
}

// comingDice counts what your auras do. They're counted as your turn ends, because some don't last until the next one.
func (f *Fight) comingDice() int {
	return f.perTurn - oneIf(f.Borrowed) + f.extra(You, MoreDice) - f.extra(You, FewerDice)
}

// diceBetween is always at least 1 die, so you can do something.
func diceBetween(dice int) int { return min(max(1, dice), mostDice) }

// DiceUsed is how many you've put on cards this turn. It doesn't count a card's own dice until it's done.
func (f *Fight) DiceUsed() int { return f.used }

// HasBorrowed is whether you've borrowed a die this turn, or did last turn.
func (f *Fight) HasBorrowed() bool { return f.Borrowed || f.repaying }

// rollMore gives you more dice now, or next turn if this one's over.
func (f *Fight) rollMore(n int) {
	switch {
	case !f.RollsDice():
	case f.away:
		f.later += n
	default:
		if n = min(n, mostDice-len(f.Dice)); n > 0 {
			f.roll(n)
		}
	}
}

// rollFewer takes some dice from your next turn.
func (f *Fight) rollFewer(n int) {
	if f.RollsDice() {
		f.later -= n
		f.emit(Event{Kind: DiceLost, Amount: n})
	}
}

// SetDice swaps the dice you have for ones that show these numbers, to set up a fight exactly.
func (f *Fight) SetDice(shows []int) error {
	if !f.RollsDice() {
		return ErrNoDice
	}
	f.Dice = nil
	for _, n := range shows {
		if !slices.Contains(plainFaces[:], n) {
			return fmt.Errorf("a die can't show %d", n)
		}
		f.addDie(n)
	}
	return nil
}

func (f *Fight) addDie(shows int) Die {
	f.rolled++
	d := Die{Num: f.rolled, Shows: shows, faces: plainFaces}
	f.Dice = append(f.Dice, d)
	return d
}

// clearDice is a new turn. You lose what you didn't use, and get back what you kept.
func (f *Fight) clearDice() {
	f.Dice, f.Kept = f.Kept, nil
	f.repaying, f.Borrowed, f.used = f.Borrowed, false, 0
}

func (f *Fight) rollDice() {
	if f.RollsDice() {
		f.roll(diceBetween(f.coming + f.later))
		f.later = 0
	}
}

func (f *Fight) roll(n int) {
	var rolled []Die
	for range n {
		rolled = append(rolled, f.addDie(plainFaces[f.luck.IntN(dieSides)]))
	}
	f.emit(Event{Kind: DiceRolled, Dice: rolled, Text: numbersOn(rolled), Amount: n})
}

func numbersOn(dice []Die) string {
	return strings.Join(project(dice, func(d Die) string { return strconv.Itoa(d.Shows) }), ", ")
}

func (f *Fight) canBorrow() error {
	switch {
	case !f.RollsDice():
		return ErrNoDice
	case f.Borrowed:
		return ErrBorrowed
	case f.repaying:
		return ErrRepaying
	}
	return nil
}

// CanBorrow is whether you could take a die from your next turn now.
func (f *Fight) CanBorrow() bool { return f.Outcome == Ongoing && f.canBorrow() == nil }

func (f *Fight) borrow() {
	f.Borrowed = true
	f.emit(Event{Kind: DieBorrowed})
	f.roll(1)
}

// chosenDice finds dice by their numbers, in the order you chose them.
func (f *Fight) chosenDice(nums []int) ([]Die, error) {
	var dice []Die
	for i, num := range nums {
		d, ok := find(f.Dice, func(d Die) bool { return d.Num == num })
		if !ok || slices.Contains(nums[:i], num) {
			return nil, ErrNoDie
		}
		dice = append(dice, d)
	}
	return dice, nil
}

func (f *Fight) spendDice(nums []int) {
	f.Dice = slices.DeleteFunc(slices.Clone(f.Dice), func(d Die) bool { return slices.Contains(nums, d.Num) })
}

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
}

func (s Socket) takes(n int) bool {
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
	switch {
	case s.Parity != "":
		return string(s.Parity)
	case s.To == 0 && s.From >= dieSides, s.From == s.To:
		return strconv.Itoa(s.From)
	case s.To == 0:
		return fmt.Sprintf("%d or higher", s.From)
	}
	return fmt.Sprintf("%d to %d", s.From, s.To)
}

// seats is which socket each number goes in, in any order. There can be sockets left over, but not numbers.
func seats(sockets []Socket, shows []int, used []int) ([]int, bool) {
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

// seatIn puts the next number in one socket, and then finds somewhere for the rest.
func seatIn(sockets []Socket, shows []int, used []int, i int) ([]int, bool) {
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
func (p DiceCost) check(shows []int) error {
	if p.Charge == 0 {
		return cmp.Or(errorIf(len(shows) > len(p.Sockets), ErrSpareDie), errorIf(len(shows) < len(p.Sockets) || !p.fits(shows), ErrWrongDice))
	}
	return cmp.Or(errorIf(p.Left() > 0, ErrNotFull), errorIf(len(shows) > 0, ErrSpareDie))
}

// charge says why some dice couldn't go towards it. The last one can be more than it needs.
func (p DiceCost) charge(shows []int) error {
	switch {
	case p.Left() == 0:
		return ErrFull
	case len(shows) == 0:
		return ErrChooseDie
	}
	return errorIf(sumOf(shows, func(n int) int { return n })-slices.Min(shows) >= p.Left(), ErrSpareDie)
}

func (p DiceCost) fits(shows []int) bool {
	_, ok := p.Seats(shows)
	return ok
}

// Seats is which socket each die goes in, by what it shows. It's false if any of them can't have one of its own. You
// might not have filled every socket yet.
func (p DiceCost) Seats(shows []int) ([]int, bool) { return seats(p.Sockets, shows, nil) }

// Pays is whether these dice are exactly what it takes.
func (p DiceCost) Pays(shows []int) bool { return p.check(shows) == nil }

// Cheapest is the lowest dice that pay for it, by where they are in the list. It always uses the first few, which
// you've already chosen.
func (p DiceCost) Cheapest(shows []int, chosen int) (at []int, ok bool) {
	value := func(i int) int { return shows[i] }
	lower := func(a, b []int) int {
		return cmp.Or(cmp.Compare(sumOf(a, value), sumOf(b, value)), cmp.Compare(len(a), len(b)))
	}
	for _, some := range setsWith(len(shows), chosen) {
		if p.Pays(project(some, value)) && (!ok || lower(some, at) < 0) {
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

// DiceCost is what a card takes before anything changes it.
func (c CardKind) DiceCost() DiceCost { return c.diceCost(0) }

// diceCost is one die that shows the cost in exertion or higher, for a card that doesn't say.
func (c CardKind) diceCost(cheaper int) DiceCost {
	switch {
	case c.Item():
		return DiceCost{}
	case c.Charge > 0:
		return DiceCost{Charge: max(1, c.Charge-cheaper)}
	case len(c.Sockets) > 0:
		return DiceCost{Sockets: project(c.Sockets, func(s Socket) Socket { return s.cheaper(cheaper) })}
	case c.Cost > 0:
		return DiceCost{Sockets: []Socket{Socket{From: c.Cost}.cheaper(cheaper)}}
	}
	return DiceCost{}
}

// DiceCostAt is the same for whoever's in a rank.
func (f *Fight) DiceCostAt(card Card, at Rank) DiceCost {
	return f.diceCostOn(card, f.playedTarget(card, at))
}

// canPay checks the dice for a card you're about to play.
func (f *Fight) canPay(card Card, target Subject, nums []int) error {
	if !f.RollsDice() {
		return errorIf(len(nums) > 0, ErrNoDice)
	}
	dice, err := f.chosenDice(nums)
	if err != nil {
		return err
	}
	return f.diceCostOn(card, target).check(shown(dice))
}

func shown(dice []Die) []int { return project(dice, func(d Die) int { return d.Shows }) }

func (f *Fight) canCharge(c chargeInput) error {
	i := cardIndex(f.Hand, c.Num)
	switch {
	case !f.RollsDice():
		return ErrNoDice
	case i < 0:
		return ErrNoCard
	}
	p, k := f.DiceCost(f.Hand[i]), f.kind(f.Hand[i])
	if p.Charge == 0 || k.Play == nil || k.Has(Unplayable) {
		return ErrNoCharge
	}
	dice, err := f.chosenDice(c.Dice)
	if err != nil {
		return err
	}
	return p.charge(shown(dice))
}

// charge puts some dice towards a card. It stays in your hand, even once it's full.
func (f *Fight) charge(c chargeInput) {
	dice, _ := f.chosenDice(c.Dice)
	card := &f.Hand[cardIndex(f.Hand, c.Num)]
	card.Charge += min(f.DiceCost(*card).Left(), sumOf(dice, func(d Die) int { return d.Shows }))
	f.spendDice(c.Dice)
	f.used += len(c.Dice)
	e := cardEvent(f.Catalog, CardCharged, *card)
	e.Amount, e.Blocked, e.Dice = card.Charge, f.DiceCost(*card).Charge, dice
	f.emit(e)
}

// Payments is every different way to pay for a card with the dice you have, from the lowest. Two dice that show the
// same number are the same choice.
func (f *Fight) Payments(card Card, at Rank) [][]int {
	p := f.diceCostOn(card, f.playedTarget(card, at))
	var ways [][]int
	for _, nums := range f.diceSets(len(p.Sockets)) {
		if dice, _ := f.chosenDice(nums); p.check(shown(dice)) == nil {
			ways = append(ways, nums)
		}
	}
	slices.SortStableFunc(ways, func(a, b []int) int { return f.total(a) - f.total(b) })
	return ways
}

func (f *Fight) total(nums []int) int {
	return sumOf(f.Dice, func(d Die) int { return countIf(slices.Contains(nums, d.Num), d.Shows) })
}

// diceSets is every different set of n numbers you could choose.
func (f *Fight) diceSets(n int) [][]int {
	all := shown(f.Dice)
	slices.Sort(all)
	return project(chooseMore(nil, all, n), func(shows []int) []int { return f.diceShowing(shows) })
}

// diceShowing finds dice that show these numbers, or as many as it can.
func (f *Fight) diceShowing(shows []int) []int {
	var nums []int
	for _, n := range shows {
		if d, ok := find(f.Dice, func(d Die) bool { return d.Shows == n && !slices.Contains(nums, d.Num) }); ok {
			nums = append(nums, d.Num)
		}
	}
	return nums
}

// DiceShowing finds dice by what they show, for anything that names them that way.
func (f *Fight) DiceShowing(shows []int) ([]int, error) {
	nums := f.diceShowing(shows)
	return nums, invalidIf(len(nums) < len(shows), "you don't have a die for each of %v. You have %v", shows, shown(f.Dice))
}

// Suggest pays for a card with the lowest dice that work, if you haven't chosen any. It leaves
// anything else alone.
func (f *Fight) Suggest(c Command) Command {
	if c.Kind != PlayCard || len(c.Dice) > 0 || c.Way == Absorb || !f.RollsDice() {
		return c
	}
	if i := cardIndex(f.Hand, c.Num); i >= 0 {
		card := f.Hand[i]
		at, _ := f.diceCostOn(card, f.playedTarget(card, c.Target)).Cheapest(shown(f.Dice), 0)
		c.Dice = project(at, func(i int) int { return f.Dice[i].Num })
	}
	return c
}

// Affords is whether you have the dice to play a card, whoever you'd aim it at.
func (f *Fight) Affords(card Card) bool {
	return !f.RollsDice() || len(f.Payments(card, 0)) > 0
}

// withDice turns each command into every way of doing it with the dice you have.
func (f *Fight) withDice(all []Command) []Command {
	if !f.RollsDice() {
		return all
	}
	var ways []Command
	for _, c := range all {
		ways = append(ways, f.waysWithDice(c)...)
	}
	for _, card := range f.Hand {
		for _, one := range f.diceSets(1) {
			ways = append(ways, Command{Kind: Charge, Num: card.Num, Dice: one})
		}
	}
	return append(ways, Command{Kind: Borrow})
}

func (f *Fight) waysWithDice(c Command) []Command {
	switch {
	case c.Kind == UseAbility:
		return f.waysToBend(c)
	case c.Kind != PlayCard || c.Way == Absorb:
		return []Command{c}
	}
	return project(f.Payments(CardByNumber(f.Hand, c.Num), c.Target), func(nums []int) Command {
		c.Dice = nums
		return c
	})
}

// readCost reads what a card costs. Text is a cost in dice, written the way you'd say it. A number is a cost in exertion,
// which only content for testing still uses.
func (d *definition) readCost(c *CardKind) {
	if d.fields.RawGetString("cost").Type() != lua.LTString {
		c.Cost = d.number("cost", 0)
		return
	}
	text := d.text("cost")
	cost, ok := diceCostOf(text)
	d.reject(!ok, "cost can't be %q. Write a die it takes, such as \"3+\", \"1-6\", \"odd\" or \"even\". For 2 dice, write \"odd and even\". It can also be \"charge 12\" or \"free\"", text)
	c.Sockets, c.Charge = cost.Sockets, cost.Charge
	c.Cost = len(cost.Sockets) + (cost.Charge+averageDie-1)/averageDie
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

// socketOf reads "3+" for that number or higher, "1-3" for a range, "6" for only that number, and "odd" or "even".
func socketOf(text string) (Socket, bool) {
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
