// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// The exact rules are in docs/combat-prototype.md.
package sim

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	handSize = 5
	minDraw  = 2 // however many cards are stuck in your hand

	BarSize    = 10 // filling the exertion bar overexerts you
	MaxBlocked = 7
	windedBar  = 5 // where the bar drops to while you catch your breath
)

type Outcome string

const (
	Ongoing Outcome = "ongoing"
	Won     Outcome = "won"
	Lost    Outcome = "lost"
)

// Fight is the whole state of one fight. Everything except the random source is
// plain data.
type Fight struct {
	*Person // you, shared with the run

	Round   int
	Block   int
	Enemies []Enemy // only the living ones, in the order they act
	Outcome Outcome

	Exertion int  // how full the bar is. It can go past BarSize
	Blocked  int  // pips that always count as full
	Winded   bool // you're spending this turn catching your breath
	breath   int  // what you'll recover at the start of your next turn

	AbilityUsed bool
	Nimble      bool // the next item you take by rummaging is silent

	QuickUsed bool
	Taken     int // by rummaging this fight, because each is louder than the last

	Bag     []Card          // the items you could find by rummaging, with the next one first
	OnShow  int             // how many of them you're choosing from now, from the front
	Dropped []Card          // yours again if you win
	Applied map[Slot]CardID // items applied to your gear
	onBelt  []Card          // what was on your belt as the fight began
	packed  []Card          // and what was in your baggage

	Hand      []Card
	Aside     []Card // joins your hand next turn, without taking up a draw
	Draw      []Card // the top is the end of the slice
	Discard   []Card
	Graveyard []Card

	grants []grant // everyone's auras
	joined Subject // the last number given to an enemy

	rng      *rand.Rand
	events   []Event // what the current command has done so far
	using    Card    // the card or item that's happening now
	bonus    int     // the extra damage it does
	onto     Slot    // the gear it's being applied to
	chosen   Command // which of a card's choices you made
	source   source  // what's giving out auras now
	cause    string  // the effect that's happening now
	reacting int     // how many auras have set each other off
}

type CommandKind int

const (
	PlayCard    CommandKind = iota
	ClearCard               // deal with a negative card by discarding others
	TakeItem                // one that you found by rummaging
	TakeNothing             // that you found by rummaging
	UseBelt
	Rummage
	DropItem
	UseAbility
	EndTurn

	// These are for between fights, and belong to a Run.
	Rest
	Eat // something, while you rest
	TakeIdol
	NextFight
	Learn  // one of the techniques you're offered
	Refuse // all of them

	// And these are for exploring a dungeon.
	Step // or attack whoever's in the way
	BashDoor
	PickUp
	Wear // something lying here, instead of what you have
	PutDown
	Wait
	Pray
	UseStairs // which is how you leave, on the first floor

	// And these are for a dungeon made of cards.
	PlaceCard // in the row, or on top of something there
	TakeBack
	GiveUp // turn a card face down, for the Keeper, or back up
	Buckle // move a tool from your hand to your belt
	WalkOn // to the next card in the row
	PickCard
	GoDown // to the next level

	CommandKinds // how many there are, so tests can tell if they've missed one
)

type Command struct {
	Kind    CommandKind
	Index   int       // which card in your hand, item on your belt, or item you found
	Target  Square    // where it's aimed, if the card needs a target
	Discard []int     // which cards in your hand you give up to clear a card
	On      Slot      // which gear to apply an item to
	Item    CardID    // what to drop, pick up, eat, or learn
	Gear    string    // what to use instead of what you have
	Replace CardID    // the card a technique takes the place of
	Way     Way       // what to do with a card that gives you a choice
	Find    []CardID  // which cards to find with it
	Dir     Direction // where to step, or which door to bash
	Num     int       // which of the row's cards, or 0 to pick none
	Place   int       // where in the row, from 1
}

var (
	ErrFightOver  = errors.New("the fight is over")
	ErrNoCard     = errors.New("there's no card there")
	ErrUnplayable = errors.New("that card can't be played")
	ErrNoTarget   = errors.New("there's no enemy there")
	ErrTooHurt    = errors.New("that would take the last of your health")
	ErrWinded     = errors.New("you're still catching your breath")
	ErrNotClear   = errors.New("that card doesn't need clearing")
	ErrBadDiscard = errors.New("you can only discard other cards that you could play")
)

// Setup is who you are, and what you bring.
type Setup struct {
	Adventurer AdventurerID
	Health     int
	MaxHealth  int      // before any auras lower it
	Added      []CardID // cards in your deck that last until you deal with them
	Attention  int
	Gear       []GearKind
	Deck       []CardID // cards that aren't on any gear
	Pack       []CardID // every combat item, apart from the belt
	Belt       []CardID
	Baggage    []CardID
	Lasting    []Lasting
}

// NewFight shuffles everything and starts your first turn. The same seed,
// setup, enemies, and commands always give the same fight.
func NewFight(seed uint64, s Setup, enemies []Enemy) (*Fight, []Event) {
	return startFight(seed, newPerson(s), enemies)
}

func startFight(seed uint64, you *Person, enemies []Enemy) (*Fight, []Event) {
	f := &Fight{
		Person:  you,
		Bag:     you.Pack,
		Applied: map[Slot]CardID{},
		Outcome: Ongoing,
		onBelt:  slices.Clone(you.Belt),
		packed:  slices.Clone(you.Baggage),
		rng:     rand.New(rand.NewPCG(seed, 0)),
	}
	for _, g := range you.Worn {
		f.Draw = append(f.Draw, g.Cards...)
	}
	f.Draw = append(f.Draw, you.Added...)
	f.Draw = append(f.Draw, you.newCards(you.auraCards())...)
	for range PipsFor(f.Weight()) - MaxBlocked {
		f.Draw = append(f.Draw, f.newCard(Strain))
	}
	f.shuffle(f.Draw)
	for _, e := range enemies {
		f.join(e)
	}
	f.shuffle(f.Bag)
	f.loadUp()
	you.Pack, you.Lasting, you.Added = nil, nil, nil // the fight has them now
	f.startTurn()
	return f, f.takeEvents()
}

// giveBack returns what you still have after winning. Only used consumables are
// gone, so anything you drew or dropped goes back where it was.
func (f *Fight) giveBack() {
	for _, card := range slices.Concat(f.Bag, f.Hand, f.Aside, f.Draw, f.Discard, f.Dropped) {
		switch {
		case card.Kind().Lasts:
			f.Added = append(f.Added, card)
		case !card.Kind().Item():
		case indexOfSame(f.onBelt, card) >= 0:
			f.Belt = append(f.Belt, card)
		case indexOfSame(f.packed, card) >= 0:
			f.Baggage = append(f.Baggage, card)
		default:
			f.Pack = append(f.Pack, card)
		}
	}
	for _, g := range f.grants {
		if g.on == You && g.aura.Kind().Outlasts() {
			f.Lasting = append(f.Lasting, Lasting{g.aura, g.from.name, g.stacks})
		}
	}
}

// Apply checks the command, changes the fight, and reports what happened.
// If the command isn't allowed, it returns an error and changes nothing.
func (f *Fight) Apply(c Command) ([]Event, error) {
	if err := f.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case PlayCard:
		f.play(c)
	case ClearCard:
		f.clear(c)
	case TakeItem:
		f.take(c)
	case TakeNothing:
		f.takeNothing()
	case UseBelt:
		f.useItem(takeOut(&f.Belt, c.Index), c)
	case Rummage:
		f.rummage()
	case DropItem:
		f.drop(c)
	case UseAbility:
		f.useAbility()
	case EndTurn:
		f.endTurn()
	}
	return f.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (f *Fight) Check(c Command) error {
	if f.Outcome != Ongoing {
		return ErrFightOver
	}
	if f.OnShow > 0 && c.Kind != TakeItem && c.Kind != TakeNothing {
		return ErrChoosing
	}
	switch c.Kind {
	case PlayCard:
		return f.canPlay(c)
	case ClearCard:
		return f.canClear(c)
	case TakeItem:
		return f.canTake(c)
	case TakeNothing:
		if f.OnShow == 0 {
			return ErrNoItem
		}
		return nil
	case UseBelt:
		if !within(f.Belt, c.Index) {
			return ErrNoItem
		}
		return f.canUseItem(f.Belt[c.Index], c)
	case Rummage:
		return f.canRummage()
	case DropItem:
		return f.canDrop(c)
	case UseAbility:
		return f.canUseAbility()
	case EndTurn:
		return nil
	case Rest, Eat, TakeIdol, NextFight, Learn, Refuse, Step, BashDoor, PickUp, Wear, PutDown, Wait, Pray, UseStairs,
		PlaceCard, TakeBack, GiveUp, Buckle, WalkOn, PickCard, GoDown:
		return ErrInFight
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) startTurn() {
	f.Round++
	f.Block = 0
	f.QuickUsed = false
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	if f.Round > longFight {
		f.makeNoise(1)
	}
	f.aurasPass()
	if f.Outcome != Ongoing {
		return
	}
	if f.Winded {
		over := max(0, f.Exertion-BarSize)
		f.Exertion = max(windedBar, f.Blocked) + over
		f.enemiesChoose()
		f.pickUpAside()
		return // you draw nothing
	}
	if f.Round > 1 {
		f.Exertion = max(f.Blocked, f.Exertion-f.breath)
	}
	f.enemiesChoose()
	stuck := 0
	for _, card := range f.Hand {
		if card.Kind().Stuck {
			stuck++
		}
	}
	f.draw(max(minDraw, handSize-stuck))
	f.pickUpAside()
}

// Recovery is how much exertion you'd get back if your turn ended now. Every
// card from your gear that you leave unplayed is a chance to breathe.
func (f *Fight) Recovery() int { return f.Adventurer.Kind().Recovery + f.breaths() }

func (f *Fight) breaths() int {
	n := 0
	for _, card := range f.Hand {
		switch k := card.Kind(); {
		case k.NoBreath:
			return 0
		case k.fromGear():
			n++
		}
	}
	return n
}

// NextBar is how full the bar would be next turn if you stopped now.
func (f *Fight) NextBar() int { return max(f.Blocked, f.Exertion-f.Recovery()) }

// NextBarAfter is the same, but if you played a card first. It can't know what
// that card might draw.
func (f *Fight) NextBarAfter(card Card, target Square) int {
	if !card.Kind().fromGear() {
		return f.NextBar()
	}
	return max(f.Blocked, f.Exertion+f.Cost(card, target)-(f.Recovery()-1))
}

func (f *Fight) endTurn() {
	f.Winded = false
	if i := f.Sheds(); i >= 0 {
		card := takeOut(&f.Hand, i)
		f.Graveyard = append(f.Graveyard, card)
		f.emit(cardEvent(CardCleared, card))
	}
	f.enemiesAct()
}

// enemiesAct finishes your turn, lets the enemies act, and starts the next one.
func (f *Fight) enemiesAct() {
	f.breath = f.Recovery()
	f.Hand = slices.DeleteFunc(f.Hand, func(card Card) bool {
		if card.Kind().Stuck {
			return false
		}
		f.Discard = append(f.Discard, card)
		return true
	})

	// The order is fixed before anyone moves, so everyone acts exactly once.
	slices.SortFunc(f.Enemies, func(a, b Enemy) int {
		return cmp.Or(a.At.Row-b.At.Row, a.At.Col-b.At.Col)
	})
	for _, e := range slices.Clone(f.Enemies) { // an aura could kill one of them on the way
		if i := f.enemyNumbered(e.num); i >= 0 {
			f.enemyActs(&f.Enemies[i])
		}
		if f.settle() {
			return
		}
	}
	f.startTurn()
}

// settle ends the fight if anything has decided it, and says whether it's over.
func (f *Fight) settle() bool {
	switch {
	case f.Outcome != Ongoing:
	case f.Health <= 0:
		f.finish(Lost)
	case len(f.Enemies) == 0:
		f.finish(Won)
	}
	return f.Outcome != Ongoing
}

func (f *Fight) finish(o Outcome) {
	f.Outcome = o
	f.Health = max(0, f.Health)
	f.emit(Event{Kind: FightEnded, Name: string(o), Amount: f.Round})
}
