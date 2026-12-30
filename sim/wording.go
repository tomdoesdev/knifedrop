package sim

import (
	"cmp"
	"fmt"
	"strings"
)

// String describes the event to the player.
// Each event has one rendering for the terminal and combat log. Keep
// conditional wording in methods and share the common field combinations.
func (e Event) String() string {
	if say := eventWords[e.Kind]; say != nil {
		return say(e)
	}
	return fmt.Sprintf("Unknown event %d.", e.Kind)
}

type eventPhrase func(Event) string

func fixedText(text string) eventPhrase { return func(Event) string { return text } }
func withName(format string) eventPhrase {
	return func(e Event) string { return fmt.Sprintf(format, e.Name) }
}
func withAmount(format string) eventPhrase {
	return func(e Event) string { return fmt.Sprintf(format, e.Amount) }
}
func withNameAndAmount(format string) eventPhrase {
	return func(e Event) string { return fmt.Sprintf(format, e.Name, e.Amount) }
}
func withRank(format string) eventPhrase {
	return func(e Event) string { return fmt.Sprintf(format, e.Name, e.Target.Place()) }
}

var eventWords = map[EventKind]eventPhrase{
	TurnStarted:   withAmount("Round %d."),
	CardPlayed:    withName("You play %s."),
	CardCleared:   withName("You clear the %s."),
	HandDiscarded: withAmount("Your turn ends. Cards you discard: %d."),
	CardFaded:     withName("You lose the %s until the fight ends."),
	CardEarned:    withName("You finish the chain and earn %s."),
	CardGiven:     withName("You get a bonus card: %s."),
	ChainBroken:   fixedText("That breaks your chain."),
	Overexerted:   fixedText("You overexert yourself! A Strain goes into your discard pile."),
	BlockGained:   withAmount("You gain %d block."),
	BlockKept:     withAmount("You keep %d block. It's permanent now."),
	EnemyHurt:     withNameAndAmount("The %s takes %d damage."),
	EnemyDied:     withName("The %s dies."),
	EnemyPushed:   withRank("The %s is pushed to %s."),
	EnemyDragged:  withRank("The %s is dragged to %s."),

	AuraGained:  func(e Event) string { return e.who("gets") + " " + counted(e.Text, e.Amount) + "." },
	AuraEnded:   func(e Event) string { return fmt.Sprintf("%s %s ends.", e.whose(), e.Text) },
	AuraBrought: func(e Event) string { return fmt.Sprintf("%s with %s (%s).", e.who("starts"), e.Text, e.Cause.What) },
	AuraRefused: func(e Event) string { return fmt.Sprintf("%s get %s right now.", e.who("can't"), e.Text) },
	HitStopped:  func(e Event) string { return fmt.Sprintf("The hit has no effect on %s.", e.them()) },
	EnemyStood:  withName("The %s can't be moved."),
	EnemyStuck:  withName("The %s is stuck where it is."),
	AuraHurt: func(e Event) string {
		if e.Text == "" {
			return fmt.Sprintf("%s %d damage.", e.who("takes"), e.Amount)
		}
		return fmt.Sprintf("%s %d damage from %s.", e.who("takes"), e.Amount, strings.ToLower(e.Text))
	},
	EnemyLostTurn: func(e Event) string {
		if e.Text == "" {
			return fmt.Sprintf("The %s loses its turn.", e.Name)
		}
		return fmt.Sprintf("The %s is %s, and loses its turn.", e.Name, strings.ToLower(e.Text))
	},
	CardImbued:      func(e Event) string { return fmt.Sprintf("You imbue %s with %s.", e.Name, e.Text) },
	ItemUsed:        withNameAndAmount("You use the %s. Charges left: %d."),
	NoiseMade:       Event.noise,
	Healed:          withAmount("You heal %d health."),
	ExertionLowered: withAmount("You recover %d exertion."),
	ExertionRaised:  withAmount("Your exertion goes up by %d."),
	AbilityUsed:     withName("You use %s."),

	FightStarted:     fixedText("You're in a fight!"),
	ItemFound:        fixedText("You find some equipment."),
	SlotGained:       withAmount("You can carry more equipment into a fight. Equipment slots: %d."),
	ImbueSlotGained:  withAmount("You can use another memory fragment. Imbue slots: %d."),
	CardStarred:      withNameAndAmount("%s now has %d stars."),
	CardForgotten:    withName("You forget %s. It leaves your deck."),
	DieImproved:      func(e Event) string { return fmt.Sprintf("Your %s now has %s.", e.Name, e.Text) },
	DieSwapped:       func(e Event) string { return fmt.Sprintf("Your %s is now %s.", e.Name, article(e.Text)) },
	FragmentsOffered: withAmount("Choose a memory fragment. You can take %d."),
	RolledAgain:      fixedText("You reach for other memories."),
	FragmentFound: func(e Event) string {
		return fmt.Sprintf("You find a memory fragment from the %s: %s.", e.Text, e.Name)
	},
	NewClass:       withName("You were a %s too."),
	MemoriesSpent:  withAmount("Memories spent: %d."),
	CardFound:      withName("You find a %s."),
	MemoriesGained: withAmount("You remember something from your old life. Memories: +%d."),
	Rested:         fixedText("You sleep."),
	RunEnded: func(e Event) string {
		return pick(e.Name == string(Won), "You made it out.", "Your run ends here.")
	},

	PlayedAgain: func(e Event) string { return fmt.Sprintf("%s happens again because of %s.", e.Name, e.Text) },
	BreathKept:  func(e Event) string { return e.Text + ". None of your exertion locks." },
	PipsLocked:  Event.locked,
	OutOfBreath: fixedText("You're out of breath. You lose your next turn."),

	EnemyJoined: withRank("The %s joins the fight in %s."),
	EnemyMissed: withName("The %s attacks you and misses."),
	EnemyRose: func(e Event) string {
		return fmt.Sprintf("The %s gets back up in %s with %d health.", e.Name, e.Target.Place(), e.Amount)
	},
	CardPlaced:    Event.placed,
	CardAbsorbed:  withName("You use %s on yourself."),
	StrikeLanded:  Event.struck,
	PlacedActed:   withRank("The %s in %s acts."),
	PlacedMoved:   withRank("You move the %s to %s."),
	PlacedLost:    func(e Event) string { return fmt.Sprintf("The %s knocks over the %s.", e.Name, e.Text) },
	EnemyHealed:   withNameAndAmount("The %s heals %d health."),
	EnemyMoved:    withRank("The %s moves to %s."),
	EnemyWaited:   withName("The %s has no room to move, so it waits."),
	EnemyPrepared: func(e Event) string { return fmt.Sprintf("The %s %s.", e.Name, e.Text) },
	EnemyWoundUp:  func(e Event) string { return fmt.Sprintf("The %s %s.", e.Name, e.Text) },
	EnemyBroken: func(e Event) string {
		return fmt.Sprintf("You break the %s's move! %s.", e.Name, cmp.Or(e.Text, "It's off balance until next turn"))
	},
	EnemyDelayed:   Event.delayed,
	PlayerAttacked: Event.incoming,
	CardAdded:      withName("A %s goes into your discard pile."),

	WentDown:      withAmount("You're on level %d of the dungeon."),
	RoundBegan:    withAmount("Round %d. Set out the board."),
	RoundOver:     withAmount("The round ends. Cards still in your hand: %d."),
	CardGrew:      withNameAndAmount("%s is now level %d."),
	ThreatChanged: func(e Event) string { return fmt.Sprintf("Threat: %+d. It's now %d.", e.Amount, e.Blocked) },
	ThreatRose: func(e Event) string {
		return fmt.Sprintf("Threat reaches tier %d. The Keeper adds monsters. For future encounters, %s.", e.Amount, e.Text)
	},
	StopReached:      withName("It's the %s."),
	RoomPassed:       withName("You pass up %s."),
	ToolUsed:         func(e Event) string { return fmt.Sprintf("You use %s and uncover %s.", e.Name, e.Text) },
	DeckRefilled:     fixedText("The dungeon's deck is empty, so the dungeon adds more cards."),
	LevelDone:        withAmount("You finish level %d."),
	KeeperMet:        withName("The Keeper is here: %s. Prepare for the last fight."),
	CardReached:      withName("Next: %s."),
	Wounded:          withAmount("You lose %d health."),
	CardsOffered:     withAmount("Cards you can take: %d."),
	CardChosen:       withName("%s is yours for the rest of the run."),
	SpareKept:        withName("You put a spare %s in your inventory."),
	TreasureGathered: withName("You collect the %s."),
	CollarFound:      withAmount("Collars you found: %d. They make the Keeper easier to hurt."),
	CardStands:       withName("The %s survived the fight, so it takes a place on the board."),
	RowMatters:       func(e Event) string { return e.Text + "." },
	DiceRolled:       func(e Event) string { return fmt.Sprintf("You roll %s.", e.Text) },
	DieBorrowed:      fixedText("You borrow a die from your next turn."),
	DiceLost:         withAmount("Dice you lose from your next turn: %d."),
	DieTurned:        func(e Event) string { return fmt.Sprintf("Your %d becomes a %d.", e.Blocked, e.Amount) },
	DieKept:          withAmount("You keep a %d for next turn."),
	DiceEnchanted:    func(e Event) string { return fmt.Sprintf("%s goes on %s%s.", e.Name, e.Text, forTurns(e.Amount)) },
	CardCharged: func(e Event) string {
		return fmt.Sprintf("You charge %s. It has %d of %d.", e.Name, e.Amount, e.Blocked)
	},
	Reshuffled:   fixedText("You shuffle your discard pile into your draw pile."),
	CardsRedrawn: withAmount("Cards you redraw: %d."),
	FightEnded: func(e Event) string {
		return fmt.Sprintf(pick(e.Name == string(Won), "You won in round %d.", "You died in round %d."), e.Amount)
	},
}

// A dodge can spend breath and still leave damage for the same strike.
func (e Event) incoming() string {
	text := fmt.Sprintf("The %s attacks.", e.Name)
	if d := e.Incoming.Dodge; d.Damage > 0 {
		text = fmt.Sprintf("You dodge %d damage from the %s. This uses %d exertion.", d.Damage, e.Name, d.Cost)
	}
	if e.FullyDodged() {
		return text
	}
	return fmt.Sprintf("%s You take %d damage and block %d.", text, e.Amount, e.Blocked)
}

func (e Event) placed() string {
	format := pick(e.Amount > 0, "You aim %s at %s. It lands next turn.", "You place the %s in %s.")
	return fmt.Sprintf(format, e.Name, e.Target.Place())
}

func (e Event) struck() string {
	format := pick(e.Who == You, "%s hits %s, but nobody is there.", "%s hits %s.")
	return fmt.Sprintf(format, e.Name, e.Target.Place())
}

func (e Event) delayed() string {
	if e.Amount == 0 {
		return fmt.Sprintf("You delay the %s by %s.", e.Name, e.Text)
	}
	return fmt.Sprintf("You delay the %s by %s, but it will now hit for %d.", e.Name, e.Text, e.Amount)
}

func (e Event) noise() string {
	if e.Name != "" && e.Text == "" {
		return fmt.Sprintf("The %s makes noise: +%d threat.", e.Name, e.Amount)
	}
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
	return pick(e.Name != "", "the "+e.Name, "you")
}

// Plan describes what an enemy is doing, and when it lands if that isn't this turn.
func (f *Fight) Plan(e Enemy) string {
	if e.reeling {
		return "off balance, and starts again next turn"
	}
	first := ""
	if r, loses := f.losesTurn(e); loses {
		if !r.aura.Hidden {
			first = strings.ToLower(r.aura.Name) + ", "
		}
		first += losing(f.turnsLost(e)) + ", then "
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
		return looks + m.preparing(f.Catalog)
	}
	return looks + m.hitting(f.Catalog, f.whenItLands(e))
}

// when is how long is left, unless it lands as soon as it can.
func (e Enemy) when() string {
	if e.left == 1 {
		return ""
	}
	return fmt.Sprintf(" in %d turns", e.left)
}

func (m Move) preparing(cat *Catalog) string {
	return strings.TrimSuffix(m.Prepares+": "+strings.Join(m.landing(cat), ", "), ": ")
}

// landings omits hidden grants before joining a move or death description.
func (cat *Catalog) landings(deeds []Deed) []string {
	return collect(deeds, func(d Deed) (string, bool) {
		return d.lands(&cat.content), !d.hidden(&cat.content)
	})
}

// landing is what else it does, whether or not it gets past your block.
func (m Move) landing(cat *Catalog) []string {
	does := cat.landings(m.lands)
	if m.text != "" {
		does = append(does, m.text)
	}
	return does
}

func (m Move) hitting(cat *Catalog, damage int) string {
	plan := fmt.Sprintf("hits for %d", damage)
	for _, do := range m.hits {
		if !do.hidden(&cat.content) {
			plan += do.hurts(&cat.content)
		}
	}
	for _, does := range m.landing(cat) {
		plan += ", " + does
	}
	return plan
}

// counted is its name, and how much of it there is.
func counted(name string, stacks int) string {
	if stacks > 1 {
		return fmt.Sprintf("%s %d", name, stacks)
	}
	return name
}

// named is for whatever gives it out. Once someone has it, the time left
// matters more. What it does is in the notes, which notes.go writes.
func (a Aura) named(stacks int, t Term) string {
	return counted(a.Name, stacks) + Term{Turns: t.or(a.usual).Turns}.words()
}

// clearCost explains what it takes to clear a negative card.
func (c CardKind) clearCost() error {
	switch {
	case c.stuck:
		return fmt.Errorf("you can't clear a %s. It goes when the fight ends", c.Name)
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
	return pick(strings.ContainsRune("AEIOU", rune(name[0])), "an ", "a ") + name
}

func (e Event) locked() string {
	return fmt.Sprintf("%d of your exertion is locked for the rest of this fight. You can use up to %d.", e.Amount, e.Blocked)
}

// Describe explains the remaining dodge capacity even when the bar still
// has room. Recovery cannot buy back footwork spent on attacks.
func (f Footing) Describe() string {
	switch {
	case f.Flat:
		return "You're Flat-footed, so you can't dodge until you Blind an enemy"
	case f.Pinned:
		return "You're Immobilized, so you can't dodge"
	case f.Attacks > 0:
		return "You can dodge " + plural("attack")(f.Attacks) + " of any size this turn"
	case f.Damage > 0:
		return fmt.Sprintf("You can dodge up to %d damage this turn", f.Damage)
	case f.Fleet:
		return "You can't dodge any more this turn"
	}
	return ""
}
