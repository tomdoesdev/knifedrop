package sim

import (
	"cmp"
	"fmt"
	"strings"
)

// String describes the event to the player.
func (e Event) String() string {
	switch e.Kind {
	case TurnStarted:
		return fmt.Sprintf("Round %d.", e.Amount)
	case CardPlayed:
		return e.played()
	case CardCleared:
		return fmt.Sprintf("You clear the %s.", e.Name)
	case HandDiscarded:
		return fmt.Sprintf("Your turn ends. Cards you discard: %d.", e.Amount)
	case CardFaded:
		return fmt.Sprintf("You lose the %s until the fight ends.", e.Name)
	case CardEarned:
		return fmt.Sprintf("You finish the chain and earn %s.", e.Name)
	case CardGiven:
		return fmt.Sprintf("You get a bonus card: %s.", e.Name)
	case ChainBroken:
		return "That breaks your chain."
	case Overexerted:
		return "You overexert yourself! A Strain goes into your discard pile."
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
		return e.gained()
	case AuraEnded:
		return fmt.Sprintf("%s %s ends.", e.whose(), e.Text)
	case AuraBrought:
		return fmt.Sprintf("%s with %s (%s).", e.who("starts"), e.Text, e.Cause.What)
	case AuraRefused:
		return fmt.Sprintf("%s get %s right now.", e.who("can't"), e.Text)
	case HitStopped:
		return fmt.Sprintf("The hit has no effect on %s.", e.them())
	case EnemyStood:
		return fmt.Sprintf("The %s can't be moved.", e.Name)
	case EnemyStuck:
		return fmt.Sprintf("The %s is stuck where it is.", e.Name)
	case AuraHurt:
		return fmt.Sprintf("%s %d damage from %s.", e.who("takes"), e.Amount, strings.ToLower(e.Text))
	case EnemyLostTurn:
		return fmt.Sprintf("The %s is %s, and loses its turn.", e.Name, strings.ToLower(e.Text))
	case CardImbued:
		return fmt.Sprintf("You imbue %s with %s.", e.Name, e.Text)
	case ItemUsed:
		return fmt.Sprintf("You use the %s. Charges left: %d.", e.Name, e.Amount)
	case NoiseMade:
		return e.noise()
	case Healed:
		return fmt.Sprintf("You heal %d health.", e.Amount)
	case ExertionLowered:
		return fmt.Sprintf("You recover %d exertion.", e.Amount)
	case ExertionRaised:
		return fmt.Sprintf("Your exertion goes up by %d.", e.Amount)
	case AbilityUsed:
		return fmt.Sprintf("You use %s.", e.Name)
	case FightStarted:
		return "You're in a fight!"
	case ItemFound:
		return fmt.Sprintf("You find %s.", article(e.Name))
	case StillStrained:
		return fmt.Sprintf("You overexerted yourself. Strain in your deck until you rest: %d.", e.Amount)
	case SlotGained:
		return fmt.Sprintf("You can carry more equipment into a fight. Equipment slots: %d.", e.Amount)
	case ImbueSlotGained:
		return fmt.Sprintf("You can use another memory fragment. Imbue slots: %d.", e.Amount)
	case CardStarred:
		return fmt.Sprintf("%s now has %d stars.", e.Name, e.Amount)
	case CardForgotten:
		return fmt.Sprintf("You forget %s. It leaves your deck.", e.Name)
	case FragmentsOffered:
		return fmt.Sprintf("Choose a memory fragment. You can take %d.", e.Amount)
	case RolledAgain:
		return "You reach for other memories."
	case FragmentFound:
		return fmt.Sprintf("You find a memory fragment from the %s: %s.", e.Text, e.Name)
	case SecondClass:
		return fmt.Sprintf("You were a %s too. That's your second class for the rest of the run.", e.Name)
	case MemoriesSpent:
		return fmt.Sprintf("Memories spent: %d.", e.Amount)
	case CardFound:
		return fmt.Sprintf("You find a %s.", e.Name)
	case StrainRested:
		return fmt.Sprintf("You clear some Strain. Strain left in your deck: %d.", e.Amount)
	case BecameExhausted:
		return fmt.Sprintf("You're exhausted. 5 Strain leave your deck. Your maximum health is %d for the rest of the run.", e.Amount)
	case MemoriesGained:
		return fmt.Sprintf("You remember something from your old life. Memories: +%d.", e.Amount)
	case Rested:
		return "You sleep."
	case RunEnded:
		if e.Name == string(Won) {
			return "You made it out."
		}
		return "Your run ends here."
	case PlayedAgain:
		return fmt.Sprintf("%s, and %s happens again.", e.Text, e.Name)
	case BreathKept:
		return e.Text + ". None of your exertion locks."
	case PipsLocked:
		return e.locked()
	case PipsBack:
		return e.unlocked()
	case EnemyJoined:
		return fmt.Sprintf("The %s joins the fight in %s.", e.Name, e.Target.Place())
	case EnemyMissed:
		return fmt.Sprintf("The %s attacks you and misses.", e.Name)
	case AttackDodged:
		return fmt.Sprintf("You dodge %d damage from the %s. This uses %d exertion.", e.Amount, e.Name, e.Blocked)
	case EnemyRose:
		return fmt.Sprintf("The %s gets back up in %s with %d health.", e.Name, e.Target.Place(), e.Amount)
	case TrapCaught:
		return fmt.Sprintf("The %s catches you.", e.Name)
	case CardPlaced:
		return e.placed()
	case CardAbsorbed:
		return fmt.Sprintf("You use %s on yourself.", e.Name)
	case StrikeLanded:
		return e.struck()
	case PlacedActed:
		return fmt.Sprintf("The %s in %s acts.", e.Name, e.Target.Place())
	case PlacedMoved:
		return fmt.Sprintf("You move the %s to %s.", e.Name, e.Target.Place())
	case PlacedLost:
		return fmt.Sprintf("The %s knocks over the %s.", e.Name, e.Text)
	case TrapSprung:
		return fmt.Sprintf("The %s sets off the %s!", e.Name, e.Text)
	case EnemyHealed:
		return fmt.Sprintf("The %s heals %d health.", e.Name, e.Amount)
	case EnemyMoved:
		return fmt.Sprintf("The %s moves to %s.", e.Name, e.Target.Place())
	case EnemyWaited:
		return fmt.Sprintf("The %s has no room to move, so it waits.", e.Name)
	case EnemyPrepared, EnemyWoundUp:
		return fmt.Sprintf("The %s %s.", e.Name, e.Text)
	case EnemyBroken:
		return fmt.Sprintf("You break the %s's move! %s.", e.Name, cmp.Or(e.Text, "It's off balance until next turn"))
	case EnemyDelayed:
		return e.delayed()
	case PlayerAttacked:
		return fmt.Sprintf("The %s attacks. You take %d damage and block %d.", e.Name, e.Amount, e.Blocked)
	case CardAdded:
		return fmt.Sprintf("A %s goes into your discard pile.", e.Name)
	case WentDown:
		return fmt.Sprintf("You're on level %d of the dungeon.", e.Amount)
	case RoundBegan:
		return fmt.Sprintf("Round %d. Set out the board.", e.Amount)
	case RoundOver:
		return fmt.Sprintf("The round ends. Cards still in your hand: %d.", e.Amount)
	case CardGrew:
		return fmt.Sprintf("%s is now level %d.", e.Name, e.Amount)
	case ThreatChanged:
		return fmt.Sprintf("Threat: %+d. It's now %d.", e.Amount, e.Blocked)
	case ThreatRose:
		return fmt.Sprintf("Threat is now level %d. The Keeper adds some cards to the dungeon's deck. From the next round, %s.", e.Amount, e.Text)
	case PathTaken:
		return fmt.Sprintf("You set off for the %s.", e.Name)
	case StopReached:
		return fmt.Sprintf("You reach the %s.", e.Name)
	case StopOpened:
		return fmt.Sprintf("You open the %s.", e.Name)
	case DeckRefilled:
		return "The dungeon's deck is empty, so the dungeon adds more cards."
	case LevelDone:
		return fmt.Sprintf("You finish level %d.", e.Amount)
	case KeeperMet:
		return fmt.Sprintf("The Keeper is here: %s. This is your last board.", e.Name)
	case TreasureLeft:
		return fmt.Sprintf("Treasure you had to leave behind: %d.", e.Amount)
	case CardReached:
		return fmt.Sprintf("Next: %s.", e.Name)
	case CardLeft:
		return fmt.Sprintf("Now there's a level %d %s there.", e.Amount, e.Name)
	case Wounded:
		return fmt.Sprintf("You lose %d health.", e.Amount)
	case StrainGained:
		return fmt.Sprintf("This tires you out. Strain added to your deck: %d.", e.Amount)
	case CardsOffered:
		return fmt.Sprintf("Cards you can take: %d.", e.Amount)
	case CardChosen:
		return fmt.Sprintf("%s is yours for the rest of the run.", e.Name)
	case ChallengeKept:
		return fmt.Sprintf("You met the challenge of %s: %s.", e.Name, e.Text)
	case ChallengeBroken:
		return fmt.Sprintf("You didn't meet the challenge of %s: %s.", e.Name, e.Text)
	case AskMet:
		return fmt.Sprintf("You did what floor %d asked: %s.", e.Amount, lowerFirst(e.Name))
	case AskMissed:
		return fmt.Sprintf("You didn't do what floor %d asked: %s.", e.Amount, lowerFirst(e.Name))
	case TreasureGathered:
		return fmt.Sprintf("You collect the %s.", e.Name)
	case CollarFound:
		return fmt.Sprintf("Collars you found: %d. They make the Keeper easier to hurt.", e.Amount)
	case CardStands:
		return fmt.Sprintf("The %s survived the fight, so it takes a place on the board.", e.Name)
	case WentWell:
		return fmt.Sprintf("You open the %s, and it goes well.", e.Name)
	case WentBadly:
		return fmt.Sprintf("You open the %s, and it goes badly.", e.Name)
	case BeingFollowed:
		return fmt.Sprintf("%s climbs out and follows you. It will be in your next fight.", capital(article(e.Name)))
	case CardHandedOver:
		return fmt.Sprintf("They take the %s and promise to bring it back.", e.Name)
	case CardReturned:
		return fmt.Sprintf("You get the %s back.", e.Name)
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

func (e Event) placed() string {
	if e.Amount > 0 {
		return fmt.Sprintf("You aim %s at %s. It lands next turn.", e.Name, e.Target.Place())
	}
	return fmt.Sprintf("You place the %s in %s.", e.Name, e.Target.Place())
}

func (e Event) struck() string {
	if e.Who == You {
		return fmt.Sprintf("%s hits %s, but nobody is there.", e.Name, e.Target.Place())
	}
	return fmt.Sprintf("%s hits %s.", e.Name, e.Target.Place())
}

func (e Event) played() string {
	if e.Card.Kind().Catches() {
		return fmt.Sprintf("You step around the %s.", e.Name)
	}
	return fmt.Sprintf("You play %s.", e.Name)
}

func (e Event) gained() string {
	if e.Amount > 1 {
		return fmt.Sprintf("%s %s %d.", e.who("gets"), e.Text, e.Amount)
	}
	return fmt.Sprintf("%s %s.", e.who("gets"), e.Text)
}

func (e Event) delayed() string {
	if e.Amount == 0 {
		return fmt.Sprintf("You delay the %s by 1 turn.", e.Name)
	}
	return fmt.Sprintf("You delay the %s by 1 turn, but it will now hit for %d.", e.Name, e.Amount)
}

func (e Event) noise() string {
	if e.Text != "" {
		return fmt.Sprintf("%s %s: +%d threat.", e.who("is"), strings.ToLower(e.Text), e.Amount)
	}
	return fmt.Sprintf("You make noise: +%d threat.", e.Amount)
}

// who starts a sentence about an enemy, or about you.
func (e Event) who(verb string) string {
	if e.Name != "" {
		return fmt.Sprintf("The %s %s", e.Name, verb)
	}
	return "You " + map[string]string{"is": "are", "takes": "take", "gets": "get", "starts": "start", "can't": "can't"}[verb]
}

// whose is for something that an enemy has, or you have.
func (e Event) whose() string {
	if e.Name != "" {
		return fmt.Sprintf("The %s's", e.Name)
	}
	return "Your"
}

func (e Event) them() string {
	if e.Name != "" {
		return "the " + e.Name
	}
	return "you"
}

// Plan describes what an enemy is doing, and when it lands if that isn't this turn.
func (f *Fight) Plan(e Enemy) string {
	if e.reeling {
		return "off balance, and starts again next turn"
	}
	first := ""
	if r, loses := f.losesTurn(e); loses {
		first = strings.ToLower(r.aura.Name) + ", " + losing(f.turnsLost(e)) + ", then "
	} else if e.Next().outOfPlace {
		first = f.stepping(e)
	}
	if e.At.Waiting() {
		return strings.TrimSuffix(first, ", then ")
	}
	if f.willMiss(e) {
		return "misses you"
	}
	return first + f.doing(e) + e.when()
}

// stepping is for an enemy that has to get into place first.
func (f *Fight) stepping(e Enemy) string {
	moves := "moves to the front, then "
	if e.heading() == SignRetreats {
		moves = "moves to the back, then "
	}
	if f.stuck(e) {
		return "stuck where it is, then " + moves
	}
	return moves
}

// losing is for an enemy whose clock has stopped.
func losing(turns int) string {
	if turns > 1 {
		return fmt.Sprintf("loses %d turns", turns)
	}
	return "loses its turn"
}

// doing is what's on an enemy's clock.
func (f *Fight) doing(e Enemy) string {
	m := e.move()
	looks := ""
	if m.WindsUp != "" {
		looks = m.WindsUp + ": "
	}
	if m.Prepares != "" {
		return looks + m.preparing()
	}
	return looks + m.hitting(f.damageFrom(e, m))
}

// when is how long is left, unless it lands as soon as it can.
func (e Enemy) when() string {
	if e.left == 1 {
		return ""
	}
	return fmt.Sprintf(" in %d turns", e.left)
}

func (m Move) preparing() string {
	return strings.TrimSuffix(m.Prepares+": "+strings.Join(m.landing(), ", "), ": ")
}

// landing is what else it does, whether or not it gets past your block.
func (m Move) landing() []string {
	var does []string
	for _, do := range m.lands {
		does = append(does, do.lands(loaded))
	}
	if m.text != "" {
		does = append(does, m.text)
	}
	return does
}

func (m Move) hitting(damage int) string {
	plan := fmt.Sprintf("hits for %d", damage)
	for _, do := range m.hits {
		plan += do.hits(loaded)
	}
	for _, does := range m.landing() {
		plan += ", " + does
	}
	return plan
}

// counted is its name, and how much of it there is.
func (a Aura) counted(stacks int) string {
	if stacks > 1 {
		return fmt.Sprintf("%s %d", a.Name, stacks)
	}
	return a.Name
}

// named is for whatever gives it out. Once someone has it, the time left
// matters more. What it does is in the notes, which notes.go writes.
func (a Aura) named(stacks int, t Term) string {
	return a.counted(stacks) + turnsOnly(t.or(a.usual)).words()
}

// turnsOnly leaves out anything else that ends it, because the note says that.
func turnsOnly(t Term) Term { return Term{Turns: t.Turns} }

// named is how a card says that it gives someone an aura.
func (it gift) named(c *content) string { return c.auras[it.aura].named(it.n.fixed, it.term) }

// clearCost explains what it takes to clear a negative card.
func (c CardKind) clearCost() error {
	switch {
	case c.stuck:
		return fmt.Errorf("you can't clear a %s in a fight. Rest at a camp to remove it", c.Name)
	case c.clearAttacks == 1:
		return fmt.Errorf("to clear a %s, discard 1 attack", c.Name)
	case c.clearAttacks > 1:
		return fmt.Errorf("to clear a %s, discard %d attacks", c.Name, c.clearAttacks)
	case c.clearCards == 1:
		return fmt.Errorf("to clear a %s, discard 1 other card", c.Name)
	}
	return fmt.Errorf("to clear a %s, discard %d other cards", c.Name, c.clearCards)
}

// article puts "a" or "an" in front of a name.
func capital(text string) string { return strings.ToUpper(text[:1]) + text[1:] }

func article(name string) string {
	if strings.ContainsRune("AEIOU", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

func (e Event) locked() string {
	if e.Blocked == 0 {
		return "All of your exertion is locked. You lose your next turn. Then you get it all back."
	}
	return fmt.Sprintf("%d of your exertion is locked. You can use up to %d until it comes back.", e.Amount, e.Blocked)
}

func (e Event) unlocked() string {
	what := fmt.Sprintf("%d of your exertion is unlocked", e.Amount)
	if e.Text != "" {
		return what + ". " + e.Text + "."
	}
	return fmt.Sprintf("%s. You can use up to %d now.", what, e.Blocked)
}

// lowerFirst is for something with a capital, in the middle of a sentence.
func lowerFirst(text string) string { return strings.ToLower(text[:1]) + text[1:] }

// Describe explains the remaining dodge capacity even when the bar still
// has room. Recovery cannot buy back footwork spent on attacks.
func (f Footing) Describe() string {
	switch {
	case f.Flat:
		return "You're Flat-footed, so you can't dodge until you Blind an enemy"
	case f.Pinned:
		return "You're Immobilized, so you can't dodge"
	case f.Attacks == 1:
		return "You can dodge 1 attack of any size this turn"
	case f.Attacks > 1:
		return fmt.Sprintf("You can dodge %d attacks of any size this turn", f.Attacks)
	case f.Damage > 0:
		return fmt.Sprintf("You can dodge up to %d damage this turn", f.Damage)
	case f.Fleet:
		return "You can't dodge any more this turn"
	}
	return ""
}
