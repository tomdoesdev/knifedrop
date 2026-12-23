// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// The exact rules are in docs/combat-prototype.md.
package sim

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	handSize = 5
	minDraw  = 2 // however many cards are stuck in your hand

	BarSize   = 10 // filling the exertion bar overexerts you
	windedBar = 5  // where the bar drops to while you catch your breath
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
	Winded   bool // you're spending this turn catching your breath
	breath   int  // what you'll recover at the start of your next turn

	AbilityUsed bool
	QuickUsed   bool
	Nimble      bool // this turn, using your belt doesn't need your quick action

	Belt    []Card          // items you can use, which are never part of your deck
	Applied map[Slot]CardID // the ones applied to your gear

	Hand      []Card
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
	Threat     int
	Gear       []GearKind
	Deck       []CardID // cards that aren't on any gear
	Belt       []CardID // for a single fight. On a run, it comes from the row
	Baggage    []CardID
	Lasting    []Lasting
}

// NewFight shuffles everything and starts your first turn. The same seed,
// setup, enemies, and commands always give the same fight.
func NewFight(seed uint64, s Setup, enemies []Enemy) (*Fight, []Event) {
	you := newPerson(s)
	return startFight(seed, you, you.newCards(s.Belt), enemies)
}

func startFight(seed uint64, you *Person, belt []Card, enemies []Enemy) (*Fight, []Event) {
	f := &Fight{
		Person:  you,
		Belt:    belt,
		Applied: map[Slot]CardID{},
		Outcome: Ongoing,
		rng:     rand.New(rand.NewPCG(seed, 0)),
	}
	for _, g := range you.Worn {
		f.Draw = append(f.Draw, g.Cards...)
	}
	f.Draw = append(f.Draw, you.Added...)
	f.Draw = append(f.Draw, you.newCards(you.auraCards())...)
	f.shuffle(f.Draw)
	for _, e := range enemies {
		f.join(e)
	}
	f.bringAuras()
	you.Lasting, you.Added = nil, nil // the fight has them now
	f.startTurn()
	return f, f.takeEvents()
}

// giveBack returns what lasts after winning: the cards that stay in your deck, and
// any auras that outlast the fight.
func (f *Fight) giveBack() {
	for _, card := range slices.Concat(f.Hand, f.Draw, f.Discard) {
		if card.Kind().Lasts {
			f.Added = append(f.Added, card)
		}
	}
	for _, g := range f.grants {
		if g.on == You && g.aura.Kind().Outlasts() {
			f.Lasting = append(f.Lasting, Lasting{g.aura, g.from.name, g.stacks})
		}
	}
}

// bringAuras gives you what you already had when the fight began.
func (f *Fight) bringAuras() {
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks)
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
	case UseBelt:
		f.useItem(c)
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
	switch c.Kind {
	case PlayCard:
		return f.canPlay(c)
	case ClearCard:
		return f.canClear(c)
	case UseBelt:
		return f.canUseItem(c)
	case UseAbility:
		return f.canUseAbility()
	case EndTurn:
		return nil
	}
	if c.Kind < CommandKinds {
		return ErrInFight
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) startTurn() {
	f.Round++
	f.Block = 0
	f.QuickUsed, f.Nimble = false, false
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	f.aurasPass()
	if f.Outcome != Ongoing {
		return
	}
	if f.Winded {
		over := max(0, f.Exertion-BarSize)
		f.Exertion = windedBar + over
		f.enemiesChoose()
		return // you draw nothing
	}
	if f.Round > 1 {
		f.Exertion = max(0, f.Exertion-f.breath)
	}
	f.enemiesChoose()
	stuck := 0
	for _, card := range f.Hand {
		if card.Kind().Stuck {
			stuck++
		}
	}
	f.draw(max(minDraw, handSize-stuck))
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
func (f *Fight) NextBar() int { return max(0, f.Exertion-f.Recovery()) }

// NextBarAfter is the same, but if you played a card first. It can't know what
// that card might draw.
func (f *Fight) NextBarAfter(card Card, target Rank) int {
	if !card.Kind().fromGear() {
		return f.NextBar()
	}
	return max(0, f.Exertion+f.Cost(card, target)-(f.Recovery()-1))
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
		return int(a.At - b.At)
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
