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
	AuraBrought                      // Name, or nobody for you, started the fight with Text, because of Cause. Only the log has it
	AuraHurt                         // Name, or nobody for you, Text is the effect, Amount
	HitStopped                       // Name, or nobody for you, had an attack stopped before it hit them
	EnemyStood                       // Name couldn't be pushed or dragged
	EnemyStuck                       // Name wanted to move, but it can't
	EnemyLostTurn                    // Name, Text is the aura
	EnemyMoved                       // Name, Target is where it ended up
	EnemyWaited                      // Name wanted to move, but there was no room
	EnemyPrepared                    // Name, Text is what it did
	EnemyWoundUp                     // Name, Text is what it's doing
	EnemyBroken                      // Name at Target lost what it was winding up for. Text is what it does instead of reeling, if anything
	EnemyDelayed                     // Name, Amount is how hard it hits now, Blocked is how many turns are left
	PlayerAttacked                   // Name is the attacker, Amount got through, Blocked didn't
	CardAdded                        // Name is a card an enemy put in your discard pile
	Reshuffled                       // the discard pile became the draw pile
	ItemUsed                         // Name, Amount is how many uses are left, if it had several
	NoiseMade                        // Amount of threat. If an effect did it, Text is which, and Name is who, or nobody for you
	Healed                           // Amount
	ExertionLowered                  // Amount
	ExertionRaised                   // Amount
	AbilityUsed                      // Text

	// These come from a run, not a fight.
	FightStarted    // Amount is its number
	ItemFound       // Name
	StillStrained   // Amount is how many Strains you've come out of the fight with
	StrainRested    // Amount is how many are left
	MemoriesGained  // Amount
	MemoriesSpent   // Amount
	SlotGained      // Amount is how many equipment slots you have now
	ImbueSlotGained // Amount is how many imbue slots you have now
	CardFound       // Name
	BecameExhausted // Amount is your new maximum health
	Rested
	RunEnded      // Name is the outcome
	PlayedAgain   // Name, Text is why
	BreathKept    // you overexerted, but it didn't lock anything. Text is why
	PipsLocked    // Amount, and Blocked is how many you can still use
	PipsBack      // Amount, Blocked is how many you can use now, and Text is there if that's all of them
	FightEnded    // Name is the outcome, Amount is the round
	EnemyJoined   // Name, Target
	EnemyMissed   // Name, Target
	AttackDodged  // Name is the attacker, Amount is how much damage you dodged, Blocked is the exertion it cost
	EnemyRose     // Name, Target, Amount is its health
	EnemyHealed   // Name, Amount
	TrapCaught    // Name is a card from the ground that you were still holding
	TrapSprung    // Name, Target, Text is the card you'd set there
	CardPlaced    // Name is the card, Target, Amount is how many turns until it lands, if it does
	CardAbsorbed  // Name is a strike you took in yourself
	StrikeLanded  // Name is the card, Who is there, Target
	PlacedActed   // Name is something standing in the line, Target
	PlacedMoved   // Name is something in the line, Target is where it is now
	PlacedLost    // Name knocked over Text, Target
	HandDiscarded // Amount, as your turn ends
	CardFaded     // Name was still in your hand as your turn ended, so it's gone until the fight ends
	CardEarned    // Name, from finishing a chain
	CardGiven     // Name goes straight into your hand
	ChainBroken

	// These are from the board.
	WentDown         // Amount is the level
	RoundBegan       // Amount
	RoundOver        // Amount is how many cards you're holding
	CardGrew         // Name, Amount is its new level
	ThreatChanged    // Amount, Blocked is what it is now
	ThreatRose       // Amount is the level it reached, Text is what that does to monsters
	PathTaken        // Name is the stop it goes to
	StopReached      // Name
	StopOpened       // Name
	DeckRefilled     // with the dungeon's cards
	LevelDone        // Amount
	KeeperMet        // Name
	TreasureLeft     // Amount is how many you had to leave behind
	CardReached      // Name
	CardLeft         // Name is what's there now, Amount is its level
	Wounded          // Amount, outside a fight
	StrainGained     // Amount, outside a fight
	CardsOffered     // for your own deck. Amount is how many you can take
	FragmentsOffered // Amount is how many you can take
	RolledAgain      // for other fragments
	FragmentFound    // Name, Text is its class
	SecondClass      // Name
	CardChosen       // Name
	CardImbued       // Name, Text is the memory fragment
	CardStarred      // Name, Amount is how many stars it has now
	CardForgotten    // Name
	ChallengeKept    // Name is the terrain, Text is what it asked for
	ChallengeBroken  // Name is the terrain, Text is what it asked for
	AskMet           // Name is what floor Amount asked for, and you've set it out that way
	AskMissed        // Name is what floor Amount asked for, and you haven't
	TreasureGathered // Name
	CollarFound      // Amount
	CardStands       // Name is something that's still standing after a fight
	WentWell         // Name is something you took a chance on
	WentBadly        // Name is the same
	BeingFollowed    // Name is who'll be in your next fight
	CardHandedOver   // Name is a card that someone's looking after
	CardReturned     // Name is the same card, back in your hand
	RowMatters       // Text is how it changed the fight that's starting
)

// Event is one thing that happened. Which fields are set depends on the kind.
//
// Names are only for telling the player. To show what happened, use Who and
// Card, because there could be two Skeletons, or two Punches.
type Event struct {
	Kind    EventKind
	Name    string
	Who     Subject // the enemy it's about. It's You for anything about you, or nobody
	Card    Card    // the card or item it's about
	Target  Rank
	Amount  int
	Blocked int
	Text    string
	Type    DamageType // for damage

	// These are for the log.
	Aura  AuraID // which one Text is, if it's someone getting or losing it
	Which string // Name, and where they are if there's another like them
	Cause Cause
	Sum   Sum // for damage, how it came to that much
}

// cardEvent is something that happened to a card or item.
func cardEvent(kind EventKind, c Card) Event { return Event{Kind: kind, Card: c, Name: c.Kind().Name} }

func (f *Fight) emit(e Event) {
	gave := e.Cause.Gave
	e.Cause = f.causeNow()
	e.Cause.Gave = gave
	f.events = append(f.events, e)
}

// tell adds an event about someone, and fills in who they are.
func (f *Fight) tell(who Subject, e Event) {
	e.Who, e.Name, e.Which = who, f.nameOf(who), f.which(who)
	f.emit(e)
}

func (f *Fight) takeEvents() []Event {
	events := f.events
	f.events = nil
	f.log = append(f.log, events...)
	return events
}
