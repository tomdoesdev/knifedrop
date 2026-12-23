package sim

type CommandKind int

const (
	PlayCard  CommandKind = iota
	ClearCard             // deal with a negative card by discarding others
	UseBelt
	UseAbility
	EndTurn

	// These are for between fights, and belong to a Run.
	Rest
	Eat    // something, while you rest
	Learn  // one of the techniques you're offered
	Refuse // all of them

	// And these are for the row of cards.
	PlaceCard // in the row, or on top of something there
	TakeBack
	GiveUp // turn a card face down, for the Keeper, or back up
	Buckle // move a tool from your hand to your belt
	WalkOn // to the next card in the row
	PickCard
	TakePath // to another stop on the map
	OpenUp   // whatever's at this one

	CommandKinds // how many there are
)

type Command struct {
	Kind    CommandKind
	Index   int      // which card in your hand, or item on your belt
	Target  Rank     // where it's aimed, if the card needs a target
	Discard []int    // which cards in your hand you give up to clear a card
	On      Slot     // which gear to apply an item to
	Item    CardID   // what to eat or learn
	Replace CardID   // the card a technique takes the place of
	Way     Way      // what to do with a card that gives you a choice
	Find    []CardID // which cards to find with it
	Num     int      // which of the row's cards, or 0 to pick none. For a path, which stop it goes to
	Place   int      // where in the row, from 1
}
