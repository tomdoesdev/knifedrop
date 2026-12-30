package sim

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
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

// Up is the side that's up, from 1 to 6.
func (d Die) Up() int { return d.up }

func shown(dice []Die) []Face { return project(dice, Die.Face) }
