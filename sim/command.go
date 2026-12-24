package sim

type CommandKind int

const (
	PlayCard  CommandKind = iota
	ClearCard             // deal with a negative card by discarding others
	UseBelt
	UseAbility
	Shift     // something you've put in the line
	DropCards // when you draw more than you can hold
	EndTurn

	// These are for between fights, and belong to a Run.
	Rest
	Eat      // something, while you rest
	Remember // a talent
	OpenTree

	// And these are for the board.
	PlaceCard // in the board, or on top of something there
	TakeBack
	GiveUp // turn a card face down, for the Keeper, or back up
	Buckle // move a tool from your hand to your belt
	WalkOn // to the next card in the board
	PickCard
	TakePath // to another stop on the map
	OpenUp   // whatever's at this one

	CommandKinds // how many there are
)

type Command struct {
	Kind    CommandKind
	Index   int      // which card in your hand, item on your belt, or thing in the line, by its number
	Target  Rank     // where it's aimed, if the card needs a target
	Discard []int    // which cards in your hand you give up, to clear a card or because it's too full
	Item    CardID   // what to eat
	Talent  TalentID // what to remember
	Tree    TreeID   // which to open
	Way     Way      // what to do with a card that gives you a choice
	Find    []CardID // which cards to find with it
	Num     int      // which of the board's cards, or 0 to pick none. For a path, which stop it goes to
	Place   int      // where in the board, from 1
}
