package sim

type EventKind int

const (
	TurnStarted     EventKind = iota // Amount is the round
	CardPlayed                       // Name is the card
	CardCleared                      // Name is the negative card
	Overexerted                      // Amount is how many stacks you have now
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
	ItemUsed                         // Name
	ItemTaken                        // Name went from the satchel onto your draw pile
	ItemApplied                      // Name, Text is the slot
	ItemDropped                      // Name
	Rummaged                         // the satchel shows new items
	PipsFreed                        // Amount, because you're carrying less
	NoiseMade                        // Amount of attention. If an effect did it, Text is which, and Name is who, or nobody for you
	Healed                           // Amount
	ExertionLowered                  // Amount
	AbilityUsed                      // Text
	ItemSnatched                     // Name went from the satchel straight to your hand

	// These come from a run, not a fight.
	FightStarted   // Amount is its number. In a dungeon, Text is the room
	Ambushed       // Name, Target
	ItemFound      // Name
	FatigueGained  // Amount
	FatigueCleared // Amount is your new maximum health
	Rested
	IdolFound
	IdolTaken
	Hunted      // attention is full
	RunEnded    // Name is the outcome, Amount is the last fight. In a dungeon, Text is the room
	PlayedAgain // Name, because it filled the bar
	BreathKept  // a kill saved you from being winded
	FightEnded  // Name is the outcome, Amount is the round
	EnemyJoined // Name, Target
	EnemyHealed // Name, Amount

	// These are from exploring.
	RoomEntered // Name
	DoorBashed
	ItemPickedUp // Name
	ItemPutDown  // Name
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
