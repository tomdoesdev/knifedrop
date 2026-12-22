package sim

import "fmt"

type EventKind int

const (
	TurnStarted    EventKind = iota // Amount is the round
	CardPlayed                      // Name is the card
	CardCleared                     // Name is the negative card
	Overexerted                     // Amount is how many stacks you have now
	BlockGained                     // Amount
	EnemyHurt                       // Name, Target, Amount
	EnemyDied                       // Name, Target
	EnemyPushed                     // Name, Target is where it ended up
	EnemyMoved                      // Name, Target is where it ended up
	EnemyWaited                     // Name wanted to move, but the row was full
	EnemyPrepared                   // Name, Text is what it did
	PlayerAttacked                  // Name is the attacker, Amount got through, Blocked didn't
	CardAdded                       // Name is a card an enemy put in your discard pile
	Reshuffled                      // the discard pile became the draw pile
	FightEnded                      // Name is the outcome, Amount is the round
)

// Event is one thing that happened. Which fields are set depends on the kind.
type Event struct {
	Kind    EventKind
	Name    string
	Target  Square
	Amount  int
	Blocked int
	Text    string
}

// String describes the event to the player.
func (e Event) String() string {
	switch e.Kind {
	case TurnStarted:
		return fmt.Sprintf("Round %d.", e.Amount)
	case CardPlayed:
		return fmt.Sprintf("You play %s.", e.Name)
	case CardCleared:
		return fmt.Sprintf("You clear the %s.", e.Name)
	case Overexerted:
		return "You overexert yourself! Enemies will hit harder for the rest of the fight."
	case BlockGained:
		return fmt.Sprintf("You gain %d block.", e.Amount)
	case EnemyHurt:
		return fmt.Sprintf("The %s takes %d damage.", e.Name, e.Amount)
	case EnemyDied:
		return fmt.Sprintf("The %s dies.", e.Name)
	case EnemyPushed:
		return fmt.Sprintf("The %s is pushed to %s.", e.Name, e.Target)
	case EnemyMoved:
		return fmt.Sprintf("The %s moves to %s.", e.Name, e.Target)
	case EnemyWaited:
		return fmt.Sprintf("The %s has nowhere to go, and waits.", e.Name)
	case EnemyPrepared:
		return fmt.Sprintf("The %s %s.", e.Name, e.Text)
	case PlayerAttacked:
		return fmt.Sprintf("The %s attacks: you take %d damage and block %d.", e.Name, e.Amount, e.Blocked)
	case CardAdded:
		return fmt.Sprintf("A %s goes into your discard pile.", e.Name)
	case Reshuffled:
		return "You shuffle your discard pile into your draw pile."
	case FightEnded:
		if e.Name == string(Won) {
			return fmt.Sprintf("You won in round %d.", e.Amount)
		}
		return fmt.Sprintf("You died in round %d.", e.Amount)
	}
	return fmt.Sprintf("Unknown event %d.", e.Kind)
}

func (f *Fight) emit(e Event) { f.events = append(f.events, e) }

func (f *Fight) takeEvents() []Event {
	events := f.events
	f.events = nil
	return events
}
