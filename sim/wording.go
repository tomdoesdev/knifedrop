package sim

import (
	"fmt"
	"strings"
)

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
		return "You overexert yourself! A Strain goes on top of your draw pile."
	case BlockGained:
		return fmt.Sprintf("You gain %d block.", e.Amount)
	case EnemyHurt:
		return fmt.Sprintf("The %s takes %d damage.", e.Name, e.Amount)
	case EnemyDied:
		return fmt.Sprintf("The %s dies.", e.Name)
	case EnemyPushed:
		return fmt.Sprintf("The %s is pushed to %s.", e.Name, e.Target.Place())
	case EnemyDragged:
		return fmt.Sprintf("The %s is dragged to %s.", e.Name, e.Target.Place())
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
		if e.Amount > 0 {
			return fmt.Sprintf("You use the %s. Uses left: %d.", e.Name, e.Amount)
		}
		return fmt.Sprintf("You use the %s.", e.Name)
	case ItemTaken:
		return fmt.Sprintf("You get the %s ready for next turn.", e.Name)
	case ItemApplied:
		return fmt.Sprintf("It's on your %s for the rest of the fight.", e.Text)
	case ItemDropped:
		return fmt.Sprintf("You drop the %s.", e.Name)
	case Rummaged:
		return fmt.Sprintf("You rummage through your pack, and find: %s.", e.Text)
	case PipsFreed:
		return fmt.Sprintf("You're carrying less, which frees %d of the bar.", e.Amount)
	case NoiseMade:
		if e.Text != "" {
			return fmt.Sprintf("%s %s: +%d attention.", e.who("is"), strings.ToLower(e.Text), e.Amount)
		}
		return fmt.Sprintf("You make some noise: +%d attention.", e.Amount)
	case HealthPaid:
		return fmt.Sprintf("It costs you %d health.", e.Amount)
	case Healed:
		return fmt.Sprintf("You heal %d.", e.Amount)
	case ExertionLowered:
		return fmt.Sprintf("Your exertion drops by %d.", e.Amount)
	case AbilityUsed:
		return fmt.Sprintf("You use %s.", e.Name)
	case FloorEntered:
		return fmt.Sprintf("Floor %d: the %s.", e.Amount, strings.ToLower(e.Name))
	case DoorUnlocked:
		return "The iron door grinds open."
	case WallFaded:
		return "You walk into the wall, and it isn't there any more."
	case ItemSeen:
		return fmt.Sprintf("You see %s.", article(e.Name))
	case ItemsHere:
		return fmt.Sprintf("Here: %s.", e.Name)
	case PackSeen:
		return fmt.Sprintf("You see %s, %s.", e.Name, e.Text)
	case PackAlerted:
		if e.Name == "" {
			return "Something in the dark knows you're here."
		}
		return fmt.Sprintf("You've been noticed by %s!", e.Name)
	case PackLost:
		return fmt.Sprintf("You've lost %s.", e.Name)
	case CaughtAsleep:
		return "You catch them asleep, and get a free turn."
	case Prayed:
		return fmt.Sprintf("You kneel, and the dungeon forgets you a little: -%d attention.", e.Amount)
	case HuntBegan:
		return "Everything goes quiet. The Keeper is coming for you. Run."
	case KeeperFollowed:
		return "The Keeper comes after you."
	case DoorBashed:
		return "You bash the door down. Everyone heard that."
	case ItemPickedUp:
		return fmt.Sprintf("You pick up the %s.", e.Name)
	case GearWorn:
		if e.Text == "" {
			return fmt.Sprintf("You take the %s.", e.Name)
		}
		return fmt.Sprintf("You take the %s, and leave your %s here.", e.Name, e.Text)
	case ItemPutDown:
		return fmt.Sprintf("You put down the %s.", e.Name)
	case FightStarted:
		if e.Text != "" {
			return "You're in a fight!"
		}
		return fmt.Sprintf("Fight %d.", e.Amount)
	case Ambushed:
		return fmt.Sprintf("The noise has drawn a %s, at %s.", e.Name, e.Target)
	case ItemFound:
		return fmt.Sprintf("You find a %s.", e.Name)
	case StillStrained:
		return fmt.Sprintf("You pushed yourself too hard. Strain in your deck until you rest: %d.", e.Amount)
	case Ate:
		return fmt.Sprintf("You eat well: %d %s cards for your deck.", e.Amount, e.Name)
	case CardFound:
		return fmt.Sprintf("You find a %s.", e.Name)
	case StrainRested:
		return fmt.Sprintf("Some of the Strain eases. You have %d left.", e.Amount)
	case BecameExhausted:
		return fmt.Sprintf("You're exhausted. Your Strain is gone, but for the rest of the run, you can't have more than %d health.", e.Amount)
	case TechniquesOffered:
		return "You've learned from that. There's a technique you could work on."
	case TechniqueLearned:
		return fmt.Sprintf("You learn %s, in place of %s.", e.Name, e.Text)
	case Rested:
		return "You stop to rest."
	case IdolFound:
		return "Among the bones, there's a golden idol."
	case IdolTaken:
		return "You take the golden idol. It's very heavy."
	case Hunted:
		return "The Keeper has you."
	case RunEnded:
		if e.Name == string(Won) {
			return "You made it out."
		}
		if e.Text != "" {
			return fmt.Sprintf("Your run ends in the %s.", strings.ToLower(e.Text))
		}
		return fmt.Sprintf("Your run ends in fight %d.", e.Amount)
	case PlayedAgain:
		return fmt.Sprintf("You give it everything, and %s happens again.", e.Name)
	case BreathKept:
		return "The kill steadies you. You keep your breath."
	case EnemyJoined:
		return fmt.Sprintf("The %s joins the fight, at %s.", e.Name, e.Target.Place())
	case EnemyHealed:
		return fmt.Sprintf("The %s heals %d.", e.Name, e.Amount)
	case EnemyMoved:
		return fmt.Sprintf("The %s moves to %s.", e.Name, e.Target.Place())
	case EnemyWaited:
		return fmt.Sprintf("The %s has nowhere to go, and waits.", e.Name)
	case EnemyPrepared:
		return fmt.Sprintf("The %s %s.", e.Name, e.Text)
	case PlayerAttacked:
		return fmt.Sprintf("The %s attacks: you take %d damage and block %d.", e.Name, e.Amount, e.Blocked)
	case CardAdded:
		return fmt.Sprintf("A %s goes into your discard pile.", e.Name)
	case WentDown:
		return fmt.Sprintf("Level %d of the dungeon.", e.Amount)
	case RoundBegan:
		return fmt.Sprintf("Round %d. Set out the row.", e.Amount)
	case RoundOver:
		return fmt.Sprintf("The round ends, and you're holding %d.", e.Amount)
	case WayBlocked:
		return fmt.Sprintf("You've held the %s for too long. It blocks your way.", e.Name)
	case CardGrew:
		return fmt.Sprintf("%s: now level %d.", e.Name, e.Amount)
	case ThreatChanged:
		return fmt.Sprintf("Threat %+d, to %d.", e.Amount, e.Blocked)
	case ThreatRose:
		return fmt.Sprintf("Threat level %d. The Keeper shuffles in some nasty cards.", e.Amount)
	case ForcedDown:
		return "There's nothing left here, and you have no key. You force your way down."
	case LevelDone:
		return fmt.Sprintf("Level %d is behind you.", e.Amount)
	case KeeperMet:
		return fmt.Sprintf("The Keeper is here: %s. This is your last row.", e.Name)
	case TreasureLeft:
		return fmt.Sprintf("Treasure you had to leave behind: %d.", e.Amount)
	case GroundTrodden:
		return fmt.Sprintf("You come across a %s.", e.Name)
	case CardReached:
		return fmt.Sprintf("Next: %s.", e.Name)
	case CardSkipped:
		return fmt.Sprintf("You get past the %s without any trouble.", e.Name)
	case CardGivenUp:
		return fmt.Sprintf("You give up the %s. The Keeper grows stronger.", e.Name)
	case CardLeft:
		return fmt.Sprintf("Now there's a level %d %s there.", e.Amount, e.Name)
	case KeyTurned:
		return "The key turns. You leave the rest of this level behind."
	case FireOut:
		return fmt.Sprintf("Water has put out the %s.", e.Name)
	case FavourGained:
		return fmt.Sprintf("The Goddess hears you. %d%% more boons, and fewer banes, for the rest of this level.", e.Amount)
	case Wounded:
		return fmt.Sprintf("You lose %d health.", e.Amount)
	case GoldFound:
		return fmt.Sprintf("You find %d gold.", e.Amount)
	case StrainGained:
		return fmt.Sprintf("It wears you out. Strain added to your deck: %d.", e.Amount)
	case ToolBack:
		return fmt.Sprintf("The %s goes back into the deck.", e.Name)
	case FragmentFound:
		return fmt.Sprintf("You find a key fragment: %d of %d.", e.Amount, e.Blocked)
	case KeyMade:
		return "The fragments make a key. It's in your hand."
	case CardsOffered:
		return "You can add a card to the deck."
	case CardChosen:
		return fmt.Sprintf("You shuffle the %s into the deck.", e.Name)
	case TreasureGathered:
		return fmt.Sprintf("You gather up the %s.", e.Name)
	case CollarFound:
		return fmt.Sprintf("Collars that make the Keeper easier to hurt: %d.", e.Amount)
	case RowMatters:
		return e.Text + "."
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

// who starts a sentence about an enemy, or about you.
func (e Event) who(verb string) string {
	if e.Name != "" {
		return fmt.Sprintf("The %s %s", e.Name, verb)
	}
	return "You " + map[string]string{"is": "are", "takes": "take"}[verb]
}

// Plan describes what an enemy will do when you end your turn.
func (f *Fight) Plan(e Enemy) string {
	m := e.Next()
	a, loses := f.losesTurn(e)
	switch {
	case loses:
		return strings.ToLower(a.Name) + ", loses its turn"
	case m.advance:
		return "moves to the front"
	}
	stacks := ""
	if m.stacks > 1 {
		stacks = fmt.Sprintf("%d ", m.stacks)
	}
	if m.Prepares != "" {
		var does []string
		if m.aura != "" {
			does = append(does, "others are "+stacks+strings.ToLower(m.aura.Kind().Name))
		}
		if m.text != "" {
			does = append(does, m.text)
		}
		return strings.TrimSuffix(m.Prepares+": "+strings.Join(does, ", "), ": ")
	}
	plan := fmt.Sprintf("hits for %d", f.damageFrom(e, m))
	if m.aura != "" {
		plan += " + " + stacks + m.aura.Kind().Name
	}
	if m.Card != "" {
		plan += " + " + m.Card.Kind().Name
	}
	if m.text != "" {
		plan += ", " + m.text
	}
	if m.Retreat {
		plan += ", then slips back"
	}
	return plan
}

// named is for whatever gives it out. Once someone has it, the time left
// matters more.
func (a Aura) named(stacks int) string {
	name := strings.ToLower(a.Name)
	if stacks > 1 {
		name = fmt.Sprintf("%d %s", stacks, name)
	}
	if a.Lasts == 1 {
		name += " for a turn"
	} else if a.Lasts > 1 {
		name += fmt.Sprintf(" for %d turns", a.Lasts)
	}
	return fmt.Sprintf("%s (%s)", name, a.Text)
}

// clearCost explains what it takes to clear a negative card.
func (c CardKind) clearCost() error {
	switch {
	case c.clearHeld > 0:
		return fmt.Errorf("clearing a %s means ending your turn with %d or more of your cards unplayed", c.Name, c.clearHeld)
	case c.clearAttacks > 0:
		return fmt.Errorf("clearing a %s means discarding attack cards costing %d or more in total", c.Name, c.clearAttacks)
	case c.clearCards == 1:
		return fmt.Errorf("clearing a %s means discarding one other card", c.Name)
	}
	return fmt.Errorf("clearing a %s means discarding %d other cards", c.Name, c.clearCards)
}

// article puts "a" or "an" in front of a name.
func article(name string) string {
	if strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}
