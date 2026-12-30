package sim

import (
	"errors"
	"slices"
)

// Command numbers are written to saves. Their order has no gameplay meaning.
type CommandKind int

const (
	PlayCard   CommandKind = 0
	ClearCard  CommandKind = 1 // deal with a negative card by discarding others
	Activate   CommandKind = 2
	UseAbility CommandKind = 3
	Shift      CommandKind = 4 // something you've put in the line
	EndTurn    CommandKind = 5

	// These are for between fights, and belong to a Run.
	Equip   CommandKind = 6
	Unequip CommandKind = 7
	Merge   CommandKind = 8 // spares into a piece of your own
	Imbue   CommandKind = 9 // a card, with a memory fragment

	// And these are for the board.
	WalkOn    CommandKind = 10 // to the next thing on the board that needs you
	PickCard  CommandKind = 11 // or a memory fragment, if that's what you're choosing
	Reroll    CommandKind = 12 // to choose from others
	TakeOffer CommandKind = 15 // from the stop you're at. Offer is which, and Num or Fragment is what it's for

	SelectSlot  CommandKind = 16 // Place is the original slot, numbered bottom-up from one.
	ReplaceSlot CommandKind = 17
	ForceSlot   CommandKind = 18
	UndoPick    CommandKind = 19
	CommitLine  CommandKind = 20

	Redraw CommandKind = 21 // Discard is the cards in your hand to swap for others

	// This one is for testing, so nothing ever suggests it to a player.
	Cheating CommandKind = 22

	Charge CommandKind = 23 // Dice go towards a card. It waits for you to play it
	Borrow CommandKind = 24 // a die from your next turn

	UseStack   CommandKind = 25
	PassStack  CommandKind = 26
	UseTool    CommandKind = 27
	LeaveStop  CommandKind = 28
	FaceKeeper CommandKind = 29

	CommandKinds CommandKind = 30 // how many there are
)

// Retired is whether only old recordings have it. These two were for the map, and their numbers can't mean anything else.
func (k CommandKind) Retired() bool { return k == 13 || k == 14 }

// Real is whether it can come up in a game.
func (k CommandKind) Real() bool { return !k.Retired() && k != Cheating }

// PicksSlot identifies the choices that can be replayed on a stair.
func (k CommandKind) PicksSlot() bool {
	return k == SelectSlot || k == ReplaceSlot || k == ForceSlot
}

// The command registry determines which inputs the fight can resolve.
func (k CommandKind) combat() bool {
	_, ok := fightCommands[k]
	return ok
}

// Command is the wire format used by clients and recordings. Handlers
// receive only the typed selection for their own operation.
type Command struct {
	Kind     CommandKind `json:"kind"`
	Num      int         `json:"num,omitempty"` // physical card, or reward choice
	Target   Rank        `json:"target,omitempty"`
	Way      Way         `json:"way,omitempty"`
	Find     []int       `json:"find,omitempty"`    // copy numbers in the draw pile
	Discard  []int       `json:"discard,omitempty"` // copy numbers in hand
	Dice     []int       `json:"dice,omitempty"`    // numbers of the dice themselves, not what they show
	To       int         `json:"to,omitempty"`      // what to raise a die to, or which of your own dice to borrow, from 1
	Side     int         `json:"side,omitempty"`    // which side to turn a die to, if a few of them have that number, or to enchant
	Die      int         `json:"die,omitempty"`     // the number of the one to enchant
	Place    int         `json:"place,omitempty"`   // stair slot, from one
	Stack    int         `json:"stack,omitempty"`   // one-based pile
	Source   int         `json:"source,omitempty"`  // expected top copy, so a second click cannot take its successor
	Tool     string      `json:"tool,omitempty"`    // equipped exploration item
	Offer    int         `json:"offer,omitempty"`   // shop index
	Fragment FragmentID  `json:"fragment,omitempty"`
	Give     []CardID    `json:"give,omitempty"` // interchangeable equipment spares
	Cheat    *Cheat      `json:"cheat,omitempty"`
}

// clone gives a command its own selections. The UI can reuse a draft as
// soon as it submits it, and editing a save must never rewrite a live run.
func (c Command) clone() Command {
	c.Discard, c.Find, c.Give, c.Dice = slices.Clone(c.Discard), slices.Clone(c.Find), slices.Clone(c.Give), slices.Clone(c.Dice)
	if c.Cheat != nil {
		c.Cheat = new(*c.Cheat)
	}
	return c
}

// Replay data cannot share mutable selections with the submitting client.
func cloneCommands(commands []Command) []Command {
	out := slices.Clone(commands)
	for i, c := range out {
		out[i] = c.clone()
	}
	return out
}

// An operation pairs permission with execution. Clients can ask for legality
// alone. Predictions, live commands and replays all use the same change.
type operation[T, C any] struct {
	check func(*T, C) error
	do    func(*T, C)
}

// Each reader consumes exactly the fields of one operation. Reject leftovers
// before running a rule so recording, prediction and play accept the same input.
func handle[S, P any](read func(Command) (P, error), check func(*S, P) error, do func(*S, P)) operation[S, Command] {
	return operation[S, Command]{
		func(s *S, c Command) error {
			input, err := read(c)
			if err != nil {
				return err
			}
			return check(s, input)
		},
		func(s *S, c Command) {
			input, _ := read(c) // only checked commands reach execution
			do(s, input)
		},
	}
}

// The command is a private copy. Clearing a field here never edits the caller's draft.
func take[T any](field *T) T {
	v := *field
	var zero T
	*field = zero
	return v
}

type playInput struct {
	Num    int
	Target Rank
	Way    Way
	Find   []int
	Dice   []int
	pickedDie
}
type chargeInput struct {
	Num  int
	Dice []int
}
type abilityInput struct {
	Target Rank
	Dice   []int
	To     int
	pickedDie
}
type clearInput struct {
	Num     int
	Discard []int
}
type aimInput struct {
	Num    int
	Target Rank
}
type itemInput struct {
	aimInput
	pickedDie
}
type gearInput struct {
	Kind CommandKind
	Num  int
}
type imbueInput struct {
	Num      int
	Fragment FragmentID
}
type purchase struct {
	Index, Num int
	Fragment   FragmentID
	Give       []CardID
	Die        chosenPart
}

// SlotPick is all the board needs to remember when projecting or undoing a path.
type SlotPick struct {
	Kind       CommandKind
	Place, Num int
}

func (c Command) play() (playInput, error) {
	p := playInput{Num: take(&c.Num), Target: take(&c.Target), Way: take(&c.Way), Dice: take(&c.Dice), pickedDie: c.picked()}
	if p.Way == Find {
		p.Find = take(&c.Find)
	}
	return p, c.noArguments()
}

func (c Command) clear() (clearInput, error) {
	p := clearInput{take(&c.Num), take(&c.Discard)}
	return p, c.noArguments()
}

func (c Command) aim() (aimInput, error) {
	p := aimInput{take(&c.Num), take(&c.Target)}
	return p, c.noArguments()
}

func (c Command) item() (itemInput, error) {
	p := itemInput{aimInput{take(&c.Num), take(&c.Target)}, c.picked()}
	return p, c.noArguments()
}

func (c *Command) picked() pickedDie { return pickedDie{take(&c.Die), take(&c.Side)} }

func (c Command) ability() (abilityInput, error) {
	p := abilityInput{take(&c.Target), take(&c.Dice), take(&c.To), c.picked()}
	return p, c.noArguments()
}

func (c Command) charge() (chargeInput, error) {
	p := chargeInput{take(&c.Num), take(&c.Dice)}
	return p, c.noArguments()
}

func (c Command) borrowing() (borrowInput, error) {
	p := borrowInput{take(&c.To)}
	return p, c.noArguments()
}

func (c Command) gear() (gearInput, error) {
	p := gearInput{c.Kind, take(&c.Num)}
	return p, c.noArguments()
}

func (c Command) imbue() (imbueInput, error) {
	p := imbueInput{take(&c.Num), take(&c.Fragment)}
	return p, c.noArguments()
}

func (c Command) offer() (purchase, error) {
	p := purchase{take(&c.Offer), take(&c.Num), take(&c.Fragment), take(&c.Give), chosenPart{take(&c.Die), take(&c.Side)}}
	return p, c.noArguments()
}

func (c Command) pick() (int, error) {
	n := take(&c.Num)
	return n, c.noArguments()
}

// Only a replacement or a forced pick spends a card from the board hand.
func (c Command) slot() (SlotPick, error) {
	p := SlotPick{Kind: c.Kind}
	if c.Kind.PicksSlot() {
		p.Place = take(&c.Place)
		if c.Kind != SelectSlot {
			p.Num = take(&c.Num)
		}
	}
	return p, c.noArguments()
}

var errArguments = errors.New("unexpected command arguments")

// Any argument left over after decoding belongs to a different operation.
func (c Command) noArguments() error {
	extra := c.Offer != 0 || c.Target != 0 || c.Way != "" || c.Num != 0 || c.Place != 0 || c.To != 0 || c.Side != 0 || c.Die != 0 || c.Fragment != "" ||
		c.Stack != 0 || c.Source != 0 || c.Tool != "" || c.Cheat != nil || len(c.Discard)+len(c.Give)+len(c.Find)+len(c.Dice) != 0
	return errorIf(extra, errArguments)
}
