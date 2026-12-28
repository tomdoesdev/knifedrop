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
	TakePath  CommandKind = 13 // to another stop on the map
	OpenUp    CommandKind = 14 // whatever's at this one
	TakeOffer CommandKind = 15 // from this one. Index is which, and Num or Fragment is what it's for

	SelectSlot  CommandKind = 16 // Place is the original slot, numbered bottom-up from one.
	ReplaceSlot CommandKind = 17
	ForceSlot   CommandKind = 18
	UndoPick    CommandKind = 19
	CommitLine  CommandKind = 20

	CommandKinds CommandKind = 21 // how many there are in a real game

	// This one is for testing. It isn't one of the kinds above, so nothing ever suggests it to a player.
	Cheating CommandKind = 22
)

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
	Kind     CommandKind
	Index    int        // which card in your hand, equipped item, or thing in the line, by its number
	Target   Rank       // where it's aimed, if the card needs a target
	Discard  []int      // which cards in your hand you give up, to clear a card
	Fragment FragmentID // which to imbue a card with, or copy
	Way      Way        // what to do with a card that gives you a choice
	Find     []CardID   // which cards to find with it
	Num      int        // a board card, path stop, or one of your own cards
	Place    int        // where in the board, from 1
	Give     []CardID   // spares to swap for what a stop is selling, instead of paying
	Cheat    *Cheat     `json:",omitempty"` // for testing
}

// clone gives a command its own selections. The UI can reuse a draft as
// soon as it submits it, and editing a save must never rewrite a live run.
func (c Command) clone() Command {
	c.Discard, c.Find, c.Give = slices.Clone(c.Discard), slices.Clone(c.Find), slices.Clone(c.Give)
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

// Decode at the registry boundary. Both permission and execution see the
// same fields, including in a forecast or a replay of saved commands.
func handle[S, P any](read func(Command) P, check func(*S, P) error, do func(*S, P)) operation[S, Command] {
	return operation[S, Command]{
		func(s *S, c Command) error { return check(s, read(c)) },
		func(s *S, c Command) { do(s, read(c)) },
	}
}

type playInput struct {
	Index  int
	Target Rank
	Way    Way
	Find   []CardID
}
type clearInput struct {
	Index   int
	Discard []int
}
type aimInput struct {
	Index  int
	Target Rank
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
}

// SlotPick is all the board needs to remember when projecting or undoing a path.
type SlotPick struct {
	Kind       CommandKind
	Place, Num int
}

func (c Command) play() playInput   { return playInput{c.Index, c.Target, c.Way, c.Find} }
func (c Command) clear() clearInput { return clearInput{c.Index, c.Discard} }
func (c Command) aim() aimInput     { return aimInput{c.Index, c.Target} }
func (c Command) gear() gearInput   { return gearInput{c.Kind, c.Num} }
func (c Command) imbue() imbueInput { return imbueInput{c.Num, c.Fragment} }
func (c Command) offer() purchase   { return purchase{c.Index, c.Num, c.Fragment, c.Give} }
func (c Command) slot() SlotPick    { return SlotPick{c.Kind, c.Place, c.Num} }

var errArguments = errors.New("unexpected command arguments")

// Reject stray wire fields instead of silently dropping them. Zero is the
// first index and rank, so their presence alone is never required.
func (c Command) checkFields() error {
	switch c.Kind {
	case PlayCard:
		if c.Way == Find {
			c.Find = nil
		}
		c.Index, c.Target, c.Way = 0, 0, ""
	case ClearCard:
		c.Index, c.Discard = 0, nil
	case Activate, Shift:
		c.Index, c.Target = 0, 0
	case UseAbility:
		c.Target = 0
	case Equip, Unequip, Merge, PickCard, TakePath:
		c.Num = 0
	case Imbue:
		c.Num, c.Fragment = 0, ""
	case TakeOffer:
		c.Index, c.Num, c.Fragment, c.Give = 0, 0, "", nil
	case ReplaceSlot, ForceSlot:
		c.Place, c.Num = 0, 0
	case SelectSlot:
		c.Place = 0
	case Cheating:
		c.Cheat = nil
	}
	return errorIf(c.unused(), errArguments)
}

func (c Command) unused() bool {
	return c.Index != 0 || c.Target != 0 || c.Way != "" || c.Num != 0 || c.Place != 0 || c.Fragment != "" ||
		c.Cheat != nil || len(c.Discard)+len(c.Give)+len(c.Find) != 0
}
