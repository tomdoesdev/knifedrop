package sim

type EventKind int

const (
	TurnStarted     EventKind = iota // Amount is the round
	CardPlayed                       // Name is the card
	CardCleared                      // Name is the negative card
	Overexerted                      // Name is the card it puts in your deck
	BlockGained                      // Amount
	EnemyHurt                        // Name, Target, Amount
	EnemyDied                        // Name, Target
	EnemyPushed                      // Name, Target is where it ended up
	EnemyDragged                     // Name, Target is where it ended up
	AuraGained                       // Name, or nobody for you, Text is the aura, Amount is the total if it stacks
	AuraEnded                        // Name, or nobody for you, Text is the aura
	AuraRefused                      // Name, or nobody for you, couldn't get Text
	AuraHurt                         // Name, or nobody for you, Text is the effect, Amount
	EnemyLostTurn                    // Name, Text is the aura
	EnemyMoved                       // Name, Target is where it ended up
	EnemyWaited                      // Name wanted to move, but the row was full
	EnemyPrepared                    // Name, Text is what it did
	PlayerAttacked                   // Name is the attacker, Amount got through, Blocked didn't
	CardAdded                        // Name is a card an enemy put in your discard pile
	Reshuffled                       // the discard pile became the draw pile
	ItemUsed                         // Name, Amount is how many uses are left, if it had several
	ItemTaken                        // Name joins your hand next turn
	ItemApplied                      // Name, Text is the slot
	ItemDropped                      // Name
	Rummaged                         // Text is what you found
	PipsFreed                        // Amount, because you're carrying less
	NoiseMade                        // Amount of attention. If an effect did it, Text is which, and Name is who, or nobody for you
	Healed                           // Amount
	HealthPaid                       // Amount, for playing a card
	ExertionLowered                  // Amount
	AbilityUsed                      // Text

	// These come from a run, not a fight.
	FightStarted      // Amount is its number. In a dungeon, Text is the floor
	Ambushed          // Name, Target
	ItemFound         // Name
	StillStrained     // Amount is how many Strains you've come out of the fight with
	StrainRested      // Amount is how many are left
	Ate               // Name is the card it puts in your deck, and Amount is how many
	CardFound         // Name
	BecameExhausted   // Amount is your new maximum health
	TechniquesOffered // Amount is how many
	TechniqueLearned  // Name, Text is the card it took the place of
	Rested
	IdolFound
	IdolTaken
	Hunted      // the Keeper has you
	RunEnded    // Name is the outcome, Amount is the last fight. In a dungeon, Text is the floor
	PlayedAgain // Name, because it filled the bar
	BreathKept  // a kill saved you from being winded
	FightEnded  // Name is the outcome, Amount is the round
	EnemyJoined // Name, Target
	EnemyHealed // Name, Amount

	// These are from exploring.
	FloorEntered // Name, Amount is how deep it is
	DoorBashed
	ItemPickedUp // Name
	ItemPutDown  // Name
	GearWorn     // Name, Text is what you left behind for it
	DoorUnlocked
	WallFaded
	ItemSeen     // Name
	ItemsHere    // Name is all of them
	PackSeen     // Name is everyone in it, Text is its mood
	PackAlerted  // Name is everyone in it, or nobody if you can't see them
	PackLost     // Name is everyone in it
	CaughtAsleep // you get a free turn
	Prayed       // Amount is how much attention it took away
	HuntBegan
	KeeperFollowed

	// These are from a dungeon made of cards.
	WentDown         // Amount is the level
	RoundBegan       // Amount
	RoundOver        // Amount is how many cards you're holding
	WayBlocked       // Name is an obstacle you held for too long
	CardGrew         // Name, Amount is its new level
	ThreatChanged    // Amount, Blocked is what it is now
	ThreatRose       // Amount is the level it reached
	ForcedDown       // you had no key
	LevelDone        // Amount
	KeeperMet        // Name
	TreasureLeft     // Amount is how many you had to leave behind
	GroundTrodden    // Name
	CardReached      // Name
	CardSkipped      // Name
	CardGivenUp      // Name
	CardLeft         // Name is what's there now, Amount is its level
	KeyTurned        // you leave the level
	FireOut          // Name
	FavourGained     // Amount, in percent
	Wounded          // Amount, outside a fight
	GoldFound        // Amount
	StrainGained     // Amount, outside a fight
	ToolBack         // Name goes back into the deck
	FragmentFound    // Amount, out of Blocked
	KeyMade          //
	CardsOffered     // for the deck
	CardChosen       // Name
	TreasureGathered // Name
	CollarFound      // Amount
	RowMatters       // Text is how it changed the fight that's starting
)

// Event is one thing that happened. Which fields are set depends on the kind.
//
// Names are only for telling the player. To show what happened, use Who and
// Card, because there could be two Skeletons, or two Slashes.
type Event struct {
	Kind    EventKind
	Name    string
	Who     Subject // the enemy it's about. It's You for anything about you, or nobody
	Card    Card    // the card or item it's about
	Target  Square
	Amount  int
	Blocked int
	Text    string
}

// cardEvent is something that happened to a card or item.
func cardEvent(kind EventKind, c Card) Event { return Event{Kind: kind, Card: c, Name: c.Kind().Name} }

func (f *Fight) emit(e Event) { f.events = append(f.events, e) }

// tell adds an event about someone, and fills in who they are.
func (f *Fight) tell(who Subject, e Event) {
	e.Who, e.Name = who, f.nameOf(who)
	f.emit(e)
}

func (f *Fight) takeEvents() []Event {
	events := f.events
	f.events = nil
	return events
}
