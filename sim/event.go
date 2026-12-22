package sim

type EventKind int

const (
	TurnStarted    EventKind = iota // Amount is the round
	CardPlayed                      // Name is the card
	CardCleared                     // Name is the negative card
	Overexerted                     // Amount is how many stacks you have now
	BlockGained                     // Amount
	EnemyHurt                       // Name, Target, Amount
	EnemyDied                       // Name, Target
	PlayerAttacked                  // Name is the attacker, Amount got through, Blocked didn't
	CardAdded                       // Name is a card an enemy put in your discard pile
	Reshuffled                      // the discard pile became the draw pile
	FightEnded                      // see Fight.Outcome
)

// Event is one thing that happened. Which fields are set depends on the kind.
type Event struct {
	Kind    EventKind
	Name    string
	Target  Square
	Amount  int
	Blocked int
}

func (f *Fight) emit(e Event) { f.events = append(f.events, e) }

func (f *Fight) takeEvents() []Event {
	events := f.events
	f.events = nil
	return events
}
