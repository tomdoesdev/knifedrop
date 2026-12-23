package sim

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
	GoDown // to the next level

	CommandKinds // how many there are
)

type Command struct {
	Kind    CommandKind
	Index   int      // which card in your hand, item on your belt, or item you found
	Target  Rank     // where it's aimed, if the card needs a target
	Discard []int    // which cards in your hand you give up to clear a card
	On      Slot     // which gear to apply an item to
	Item    CardID   // what to drop, eat, or learn
	Replace CardID   // the card a technique takes the place of
	Way     Way      // what to do with a card that gives you a choice
	Find    []CardID // which cards to find with it
	Num     int      // which of the row's cards, or 0 to pick none
	Place   int      // where in the row, from 1
}
