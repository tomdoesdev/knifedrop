package sim

import "slices"

type CommandKind int

const (
	PlayCard  CommandKind = iota
	ClearCard             // deal with a negative card by discarding others
	Activate
	UseAbility
	Shift // something you've put in the line
	EndTurn

	// These are for between fights, and belong to a Run.
	Equip
	Unequip
	Merge // spares into a piece of your own
	Imbue // a card, with a memory fragment

	// And these are for the board.
	WalkOn    // to the next thing on the board that needs you
	PickCard  // or a memory fragment, if that's what you're choosing
	Reroll    // to choose from others
	TakePath  // to another stop on the map
	OpenUp    // whatever's at this one
	TakeOffer // from this one. Index is which, and Num or Fragment is what it's for

	SelectSlot // Place is the original slot, numbered bottom-up from one.
	ReplaceSlot
	ForceSlot
	UndoPick
	CommitLine

	CommandKinds // how many there are in a real game

	// This one is for testing. It isn't one of the kinds above, so nothing ever suggests it to a player.
	Cheating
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

// Preserve an empty stair selection after undo, including its saved JSON shape.
func cloneCommands(commands []Command) []Command {
	out := slices.Clone(commands)
	for i, c := range out {
		out[i] = c.clone()
	}
	return out
}

// An operation pairs permission with execution. A preview runs only the
// check, while a live command or replay follows it with the matching change.
type operation[T, C any] struct {
	check func(*T, C) error
	do    func(*T, C)
}
