package sim

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// You pay for cards with dice. You roll them as your turn
// starts, and lose any you haven't used when it ends. docs/dice.md says why.

const (
	dieSides    = 6
	mostDice    = 8 // that you can roll each turn, or there'd be too many ways to pay for a card
	mostSockets = 3
)

// Die is one you've rolled.
type Die struct {
	Num   int // no two in a fight are the same
	Kind  DieKindID
	Shows int
	On    []Enchanted // everything on it, whichever side is up

	numbers [dieSides]int
	up      int // which side is, from 1
	own     int // which of your own dice it is, from 1, or 0 if you only have it for now
}

// number is what's on a side.
func (d Die) number(side int) int {
	if side == 0 {
		return 0 // you haven't rolled it
	}
	return d.numbers[side-1]
}

func (d *Die) turn(side int) { d.up, d.Shows = side, d.number(side) }

// opposite is the side underneath, so that a 1 is under a 6.
func (d Die) opposite() int { return dieSides + 1 - d.up }

// showing is every side with this number.
func (d Die) showing(n int) []int {
	return slices.DeleteFunc([]int{1, 2, 3, 4, 5, 6}, func(side int) bool { return d.number(side) != n })
}

// like is whether two dice are the same in every way that matters.
func (d Die) like(o Die) bool {
	return d.Kind == o.Kind && d.up == o.up && d.numbers == o.numbers && slices.Equal(d.On, o.On)
}

func (d Die) clone() Die {
	d.On = slices.Clone(d.On)
	return d
}

func cloneRolled(dice []Die) []Die { return project(dice, Die.clone) }

// face is what a card gets to know about it.
func (d Die) Face() Face { return Face{d.Shows, d.Working()} }

// Face is what a die has to offer a card.
type Face struct {
	Shows int             `json:"shows"`
	On    []EnchantmentID `json:"on,omitempty"` // the enchantments that are working
}

// Same is whether a card couldn't tell them apart.
func (a Face) Same(b Face) bool { return a.Shows == b.Shows && slices.Equal(a.On, b.On) }

func sumOfFaces(faces []Face) int { return sumOf(faces, func(a Face) int { return a.Shows }) }

// tray is all of your dice. It's empty if nobody's rolling any.
type tray struct {
	Dice     []Die // the ones you haven't used this turn
	Kept     []Die // set aside for next turn
	Borrowed bool  // you've taken one from your next turn
	lent     int   // which of your own dice that is, from 1. You won't have it next turn
	repaying bool  // you did that last turn, so you rolled fewer
	perTurn  int
	coming   int                   // how many you'll roll next, before later
	later    int                   // how many more you'll roll next turn than usual, which can be fewer
	used     int                   // how many you've put on cards this turn, before the one you're playing
	made     int                   // how many in this fight, to number the next one
	onCards  map[int][]Die         // that you've charged a card with, or are playing it with, by the card's number
	paying   int                   // the number of the card you're playing
	passing  []fleetingEnchantment // enchantments that end, from the oldest
	unrolled bool                  // you have no dice yet this turn
	awaiting []Deed                // effects that enchant whatever you roll next
	supposed int                   // the side that every die comes up on, for a preview, or 0
	luck     *rand.Rand            // apart from the cards, so rolling never changes what you draw
}

// diceStream keeps rolls apart from shuffles, which are stream 0 of the same seed.
const diceStream = 1

func newTray(seed uint64, perTurn int) tray {
	return tray{perTurn: perTurn, coming: perTurn, luck: rand.New(rand.NewPCG(seed, diceStream))}
}

// fork is a separate copy that doesn't know what you'll roll.
func (t tray) fork(seed uint64) tray {
	t.Dice, t.Kept, t.luck = slices.Clone(t.Dice), slices.Clone(t.Kept), rand.New(rand.NewPCG(seed, diceStream))
	t.onCards = maps.Clone(t.onCards)
	return t
}

// detach is for a copy that anyone could keep or change. Enchanting a die replaces what's on it, so a prediction can
// share that instead.
func (t *tray) detach() {
	t.Dice, t.Kept = cloneRolled(t.Dice), cloneRolled(t.Kept)
	for card, dice := range t.onCards {
		t.onCards[card] = cloneRolled(dice)
	}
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
	ErrNoSide    = errors.New("that die doesn't have a side like that")
	ErrTooHurt   = errors.New("you don't have enough health to raise it that far")
)

// RollsDice is whether you pay with dice in this fight. Someone who has none can play anything for nothing. That's only
// for trying things out, because everyone in the game has some.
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
			f.rolled(f.roll(slices.Repeat([]upcomingDie{{OwnDie: OwnDie{Kind: PlainDie}}}, n)))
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

// SetDice turns your dice to show what you say, to set up a fight exactly. The first is your first one, and so on, and
// any more than you have are plain. If you name an enchantment too, it's on that die for the rest of the fight.
func (f *Fight) SetDice(dice []DieRef) error {
	if !f.RollsDice() {
		return ErrNoDice
	}
	f.Dice, f.passing = nil, nil
	for i, r := range dice {
		own := upcomingDie{OwnDie: OwnDie{Kind: PlainDie}}
		if i < len(f.OwnDice) {
			own = upcomingDie{f.OwnDice[i], i + 1}
		}
		d, err := f.exactly(own, r)
		if err != nil {
			return err
		}
		f.addDie(d)
	}
	f.remakeDice()
	return nil
}

// RollThese swaps your dice for others and rolls them, with the sides you say up, to try some out. The game itself
// never does this. It returns what happened.
func (f *Fight) RollThese(own []OwnDie, up []int) ([]Event, error) {
	if !f.RollsDice() || len(own) != len(up) {
		return nil, ErrNoDice
	}
	f.OwnDice, f.Dice, f.passing = cloneDice(own), nil, nil
	for i, o := range own {
		if err := cmp.Or(o.Check(f.Catalog), errorIf(up[i] < 1 || up[i] > dieSides, ErrNoSide)); err != nil {
			return nil, err
		}
		d := o.die(f.Catalog)
		d.own = i + 1
		d.turn(up[i])
		f.addDie(d)
	}
	f.rolled(slices.Clone(f.Dice))
	f.settle()
	return f.takeEvents(), nil
}

func (f *Fight) exactly(own upcomingDie, r DieRef) (Die, error) {
	d := own.die(f.Catalog)
	d.own = own.own
	sides := d.showing(r.Shows)
	if len(sides) == 0 {
		return d, fmt.Errorf("a die can't show %d", r.Shows)
	}
	d.turn(sides[0])
	d.Num = f.made + 1 // which it's about to be
	for _, name := range r.With {
		e := Enchanted{ID: EnchantmentID(name)}
		if e.ID.Known(f.Catalog) && !e.ID.kind(f.Catalog).onDie() {
			e.Side = d.up
		}
		if err := e.check(f.Catalog); err != nil {
			return d, err
		}
		f.enchantDie(d, e, 0)
	}
	return d, nil
}

func (f *Fight) addDie(d Die) Die {
	f.made++
	d.Num = f.made
	f.Dice = append(f.Dice, d)
	return d
}

// clearDice is a new turn. You lose what you didn't use, and get back what you kept.
func (f *Fight) clearDice() {
	f.Dice, f.Kept = f.Kept, nil
	f.repaying, f.Borrowed, f.used = f.Borrowed, false, 0
	f.wearOff()
	f.unrolled = true
}

// rollDice is your dice for this turn. The only ones you have already are any you kept.
func (f *Fight) rollDice() {
	if f.RollsDice() {
		first := f.made + 1
		f.roll(f.upcoming(f.yours(), diceBetween(f.coming+f.later), f.Dice))
		f.later, f.lent, f.unrolled = 0, 0, false
		f.rollIsReady()
		f.rolled(slices.DeleteFunc(slices.Clone(f.Dice), func(d Die) bool { return d.Num < first }))
	}
}

func (f *Fight) roll(dice []upcomingDie) []Die {
	var rolled []Die
	for _, own := range dice {
		d := own.die(f.Catalog)
		d.own = own.own
		if d.turn(1 + f.luck.IntN(dieSides)); f.supposed > 0 {
			d.turn(f.supposed)
		}
		rolled = append(rolled, f.addDie(d))
	}
	f.emit(Event{Kind: DiceRolled, Dice: rolled, Text: f.diceSay(rolled), Amount: len(rolled)})
	return rolled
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

// Up is the side that's up, from 1 to 6.
func (d Die) Up() int { return d.up }

func shown(dice []Die) []Face { return project(dice, Die.Face) }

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
	dice := f.putOn(c.Num, c.Dice)
	card := &f.Hand[cardIndex(f.Hand, c.Num)]
	card.Charge += min(f.DiceCost(*card).Left(), sumOfFaces(shown(dice)))
	f.used += len(c.Dice)
	e := cardEvent(f.Catalog, CardCharged, *card)
	e.Amount, e.Blocked, e.Dice = card.Charge, f.DiceCost(*card).Charge, dice
	f.emit(e)
	f.diceDo(onDieSpent, dice)
	f.settle()
}

// Payments is every different way to pay for a card with the dice you have, from the lowest. Two dice that are the
// same in every way are the same choice.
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

// diceSets is every different set of n dice you could choose.
func (f *Fight) diceSets(n int) [][]int {
	dice := slices.SortedStableFunc(slices.Values(plainestFirst(f.Dice)), func(a, b Die) int { return a.Shows - b.Shows })
	first := func(d Die) int { return slices.IndexFunc(dice, d.like) }
	slices.SortStableFunc(dice, func(a, b Die) int { return cmp.Compare(first(a), first(b)) })
	kinds := project(dice, first)
	return project(chooseMore(nil, kinds, n), func(some []int) []int {
		var nums []int
		for i, kind := range some { // the next one that's just like it
			nums = append(nums, dice[kind+countWhere(some[:i], func(k int) bool { return k == kind })].Num)
		}
		return nums
	})
}

// Suggest pays for a card with the lowest dice that work, if you haven't chosen any. If something enchants a die you
// choose, it's the lowest one left. It leaves anything else alone.
func (f *Fight) Suggest(c Command) Command { return f.suggestDie(f.kindFor(c), f.SuggestPayment(c)) }

// SuggestPayment only chooses the dice that pay for a card.
func (f *Fight) SuggestPayment(c Command) Command {
	if c.Kind != PlayCard || len(c.Dice) > 0 || !f.RollsDice() {
		return c
	}
	if i := cardIndex(f.Hand, c.Num); i >= 0 {
		card := f.Hand[i]
		dice := plainestFirst(f.Dice)
		at, _ := f.diceCostOn(card, f.playedTarget(card, c.Target)).Cheapest(shown(dice), 0)
		c.Dice = project(at, func(i int) int { return dice[i].Num })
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
		for _, way := range f.waysWithDice(c) {
			ways = append(ways, f.waysToPick(f.kindFor(c), way)...)
		}
	}
	for _, card := range f.Hand {
		for _, one := range f.diceSets(1) {
			ways = append(ways, Command{Kind: Charge, Num: card.Num, Dice: one})
		}
	}
	return append(ways, f.waysToBorrow()...)
}

func (f *Fight) waysWithDice(c Command) []Command {
	switch {
	case c.Kind == UseAbility:
		return f.waysToBend(c)
	case c.Kind != PlayCard:
		return []Command{c}
	}
	return project(f.Payments(CardByNumber(f.Hand, c.Num), c.Target), func(nums []int) Command {
		c.Dice = nums
		return c
	})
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
