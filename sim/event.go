package sim

import (
	"fmt"
	"strings"
)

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
	FightStarted   // Amount is its number
	Ambushed       // Name, Target
	ItemFound      // Name
	FatigueGained  // Amount
	FatigueCleared // Amount is your new maximum health
	Rested
	IdolFound
	IdolTaken
	Hunted      // attention is full
	RunEnded    // Name is the outcome, Amount is the last fight
	PlayedAgain // Name, because it filled the bar
	BreathKept  // a kill saved you from being winded
	FightEnded  // Name is the outcome, Amount is the round
	EnemyJoined // Name, Target
	EnemyHealed // Name, Amount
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

// who starts a sentence about an enemy, or about you.
func (e Event) who(verb string) string {
	if e.Name != "" {
		return fmt.Sprintf("The %s %s", e.Name, verb)
	}
	return "You " + map[string]string{"is": "are", "takes": "take"}[verb]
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
	case EnemyDragged:
		return fmt.Sprintf("The %s is dragged to %s.", e.Name, e.Target)
	case AuraGained:
		if e.Amount > 1 {
			return fmt.Sprintf("%s %s (%d).", e.who("is"), strings.ToLower(e.Text), e.Amount)
		}
		return fmt.Sprintf("%s %s.", e.who("is"), strings.ToLower(e.Text))
	case AuraEnded:
		return fmt.Sprintf("%s no longer %s.", e.who("is"), strings.ToLower(e.Text))
	case AuraRefused:
		return fmt.Sprintf("%s safe from %s.", e.who("is"), strings.ToLower(e.Text))
	case AuraHurt:
		return fmt.Sprintf("%s %d damage from %s.", e.who("takes"), e.Amount, strings.ToLower(e.Text))
	case EnemyLostTurn:
		return fmt.Sprintf("The %s is %s, and loses its turn.", e.Name, strings.ToLower(e.Text))
	case ItemUsed:
		return fmt.Sprintf("You use the %s.", e.Name)
	case ItemTaken:
		return fmt.Sprintf("You take the %s. It's on top of your draw pile.", e.Name)
	case ItemApplied:
		return fmt.Sprintf("It's on your %s for the rest of the fight.", e.Text)
	case ItemDropped:
		return fmt.Sprintf("You drop the %s.", e.Name)
	case Rummaged:
		return "You rummage through your satchel."
	case PipsFreed:
		return fmt.Sprintf("You're carrying less, which frees %d of the bar.", e.Amount)
	case NoiseMade:
		if e.Text != "" {
			return fmt.Sprintf("%s %s: +%d attention.", e.who("is"), strings.ToLower(e.Text), e.Amount)
		}
		return fmt.Sprintf("You make some noise: +%d attention.", e.Amount)
	case Healed:
		return fmt.Sprintf("You heal %d.", e.Amount)
	case ExertionLowered:
		return fmt.Sprintf("Your exertion drops by %d.", e.Amount)
	case AbilityUsed:
		return fmt.Sprintf("You use %s.", e.Name)
	case ItemSnatched:
		return fmt.Sprintf("You take the %s without a sound. It's in your hand.", e.Name)
	case FightStarted:
		return fmt.Sprintf("Fight %d.", e.Amount)
	case Ambushed:
		return fmt.Sprintf("The noise has drawn a %s, at %s.", e.Name, e.Target)
	case ItemFound:
		return fmt.Sprintf("You find a %s.", e.Name)
	case FatigueGained:
		return fmt.Sprintf("You pushed yourself too hard: +%d Fatigue.", e.Amount)
	case FatigueCleared:
		return fmt.Sprintf("You shake off some Fatigue. You can heal up to %d again.", e.Amount)
	case Rested:
		return "You stop to rest."
	case IdolFound:
		return "Among the bones, there's a golden idol."
	case IdolTaken:
		return "You take the golden idol. It's very heavy."
	case Hunted:
		return "The whole dungeon has heard you. The Keeper is here."
	case RunEnded:
		if e.Name == string(Won) {
			return "You made it out."
		}
		return fmt.Sprintf("Your run ends in fight %d.", e.Amount)
	case PlayedAgain:
		return fmt.Sprintf("You give it everything, and %s happens again.", e.Name)
	case BreathKept:
		return "The kill steadies you. You keep your breath."
	case EnemyJoined:
		return fmt.Sprintf("The %s joins the fight, at %s.", e.Name, e.Target)
	case EnemyHealed:
		return fmt.Sprintf("The %s heals %d.", e.Name, e.Amount)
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
