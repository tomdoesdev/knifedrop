package sim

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
	Imbue // a card, with a memory fragment

	// And these are for the board.
	PlaceCard // in the board, or on top of something there
	TakeBack
	WalkOn     // to the next thing on the board that needs you
	PickCard   // or a memory fragment, if that's what you're choosing
	Reroll     // to choose from others
	TakePath   // to another stop on the map
	OpenUp     // whatever's at this one
	TakeOffer  // from this one. Index is which, and Num or Fragment is what it's for
	ResetBoard // put every card back where it was before you moved any

	SelectSlot // Place is the original slot, numbered bottom-up from one.
	ReplaceSlot
	ForceSlot
	UndoPick
	CommitLine

	CommandKinds // how many there are
)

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
}
