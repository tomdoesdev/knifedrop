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

	AuraGained:  Event.gained,
	AuraEnded:   func(e Event) string { return fmt.Sprintf("%s %s ends.", e.whose(), e.Text) },
	AuraBrought: func(e Event) string { return fmt.Sprintf("%s with %s (%s).", e.who("starts"), e.Text, e.Cause.What) },
	AuraRefused: func(e Event) string { return fmt.Sprintf("%s get %s right now.", e.who("can't"), e.Text) },
	HitStopped:  func(e Event) string { return fmt.Sprintf("The hit has no effect on %s.", e.them()) },
	EnemyStood:  withName("The %s can't be moved."),
	EnemyStuck:  withName("The %s is stuck where it is."),
	AuraHurt: func(e Event) string {
		return fmt.Sprintf("%s %d damage from %s.", e.who("takes"), e.Amount, strings.ToLower(e.Text))
	},
	EnemyLostTurn: func(e Event) string {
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
	StillStrained:    withAmount("You overexerted yourself. Strain in your deck until you rest: %d."),
	SlotGained:       withAmount("You can carry more equipment into a fight. Equipment slots: %d."),
	ImbueSlotGained:  withAmount("You can use another memory fragment. Imbue slots: %d."),
	CardStarred:      withNameAndAmount("%s now has %d stars."),
	CardForgotten:    withName("You forget %s. It leaves your deck."),
	FragmentsOffered: withAmount("Choose a memory fragment. You can take %d."),
	RolledAgain:      fixedText("You reach for other memories."),
	FragmentFound: func(e Event) string {
		return fmt.Sprintf("You find a memory fragment from the %s: %s.", e.Text, e.Name)
	},
	NewClass:        withName("You were a %s too."),
	MemoriesSpent:   withAmount("Memories spent: %d."),
	CardFound:       withName("You find a %s."),
	StrainRested:    withAmount("You clear some Strain. Strain left in your deck: %d."),
	BecameExhausted: withAmount("You're exhausted. 5 Strain leave your deck. Your maximum health is %d for the rest of the run."),
	MemoriesGained:  withAmount("You remember something from your old life. Memories: +%d."),
	Rested:          fixedText("You sleep."),
	RunEnded: func(e Event) string {
		if e.Name == string(Won) {
			return "You made it out."
		}
		return "Your run ends here."
	},

	PlayedAgain: func(e Event) string { return fmt.Sprintf("%s, and %s happens again.", e.Text, e.Name) },
	BreathKept:  func(e Event) string { return e.Text + ". None of your exertion locks." },
	PipsLocked:  Event.locked,
	PipsBack:    Event.unlocked,

	EnemyJoined: withRank("The %s joins the fight in %s."),
	EnemyMissed: withName("The %s attacks you and misses."),
	AttackDodged: func(e Event) string {
		return fmt.Sprintf("You dodge %d damage from the %s. This uses %d exertion.", e.Amount, e.Name, e.Blocked)
	},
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
	EnemyDelayed: Event.delayed,
	PlayerAttacked: func(e Event) string {
		return fmt.Sprintf("The %s attacks. You take %d damage and block %d.", e.Name, e.Amount, e.Blocked)
	},
	CardAdded: withName("A %s goes into your discard pile."),

	WentDown:      withAmount("You're on level %d of the dungeon."),
	RoundBegan:    withAmount("Round %d. Set out the board."),
	RoundOver:     withAmount("The round ends. Cards still in your hand: %d."),
	CardGrew:      withNameAndAmount("%s is now level %d."),
	ThreatChanged: func(e Event) string { return fmt.Sprintf("Threat: %+d. It's now %d.", e.Amount, e.Blocked) },
	ThreatRose: func(e Event) string {
		return fmt.Sprintf("Threat is now level %d. The Keeper adds some cards to the dungeon's deck. From the next round, %s.", e.Amount, e.Text)
	},
	PathTaken:        withName("You set off for the %s."),
	StopReached:      withName("You reach the %s."),
	StopOpened:       withName("You open the %s."),
	DeckRefilled:     fixedText("The dungeon's deck is empty, so the dungeon adds more cards."),
	LevelDone:        withAmount("You finish level %d."),
	KeeperMet:        withName("The Keeper is here: %s. This is your last board."),
	CardReached:      withName("Next: %s."),
	Wounded:          withAmount("You lose %d health."),
	StrainGained:     withAmount("This tires you out. Strain added to your deck: %d."),
	CardsOffered:     withAmount("Cards you can take: %d."),
	CardChosen:       withName("%s is yours for the rest of the run."),
	SpareKept:        withName("You put a spare %s in your inventory."),
	TreasureGathered: withName("You collect the %s."),
	CollarFound:      withAmount("Collars you found: %d. They make the Keeper easier to hurt."),
	CardStands:       withName("The %s survived the fight, so it takes a place on the board."),
	RowMatters:       func(e Event) string { return e.Text + "." },
	Reshuffled:       fixedText("You shuffle your discard pile into your draw pile."),
	FightEnded: func(e Event) string {
		if e.Name == string(Won) {
			return fmt.Sprintf("You won in round %d.", e.Amount)
		}
		return fmt.Sprintf("You died in round %d.", e.Amount)
	},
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

func (e Event) gained() string {
	if e.Amount > 1 {
		return fmt.Sprintf("%s %s %d.", e.who("gets"), e.Text, e.Amount)
	}
	return fmt.Sprintf("%s %s.", e.who("gets"), e.Text)
}

func (e Event) delayed() string {
	if e.Amount == 0 {
		return fmt.Sprintf("You delay the %s by %s.", e.Name, e.Text)
	}
	return fmt.Sprintf("You delay the %s by %s, but it will now hit for %d.", e.Name, e.Text, e.Amount)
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
	does := project(m.lands, func(do deed) string { return do.lands(loaded) })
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
