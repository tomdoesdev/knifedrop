package sim

type EventKind int

const (
	TurnStarted     EventKind = iota // Amount is the round
	CardPlayed                       // Card is the copy played, Target preserves the chosen rank, Dice are what paid for it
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
	EnemyDelayed                     // Text is the added time, Amount the new damage, Blocked the turns left
	PlayerAttacked                   // Amount got through, Blocked hit your guard, Incoming.Dodge is what you avoided
	CardAdded                        // Name is a card an enemy put in your discard pile
	Reshuffled                       // the discard pile became the draw pile
	CardsRedrawn                     // Amount, from your hand
	ItemUsed                         // Name, Amount is how many uses are left, if it had several
	NoiseMade                        // Amount of threat. If an effect did it, Text is which, and Name is who, or nobody for you
	Healed                           // Amount
	ExertionLowered                  // Amount
	ExertionRaised                   // Amount
	AbilityUsed                      // Text

	// These come from a run, not a fight.
	FightStarted // Amount is its number
	ItemFound
	MemoriesGained  // Amount
	MemoriesSpent   // Amount
	SlotGained      // Amount is how many equipment slots you have now
	ImbueSlotGained // Amount is how many imbue slots you have now
	CardFound       // Name
	Rested
	RunEnded      // Name is the outcome
	PlayedAgain   // Name, Text is why
	BlockKept     // your turn started, and Amount of your block became permanent
	BreathKept    // you overexerted, but it didn't lock anything. Text is why
	PipsLocked    // Amount, and Blocked is how many you can still use
	OutOfBreath   // you overexerted with nothing left to lock, so you lose your next turn
	FightEnded    // Name is the outcome, Amount is the round
	EnemyJoined   // Name, Target
	EnemyMissed   // Name, Target
	EnemyRose     // Name, Target, Amount is its health
	EnemyHealed   // Name, Amount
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
	StopReached      // Name is what it turned out to be
	DeckRefilled     // with the dungeon's cards
	LevelDone        // Amount
	KeeperMet        // Name
	CardReached      // Name
	Wounded          // Amount, outside a fight
	CardsOffered     // for your own deck. Amount is how many you can take
	FragmentsOffered // Amount is how many you can take
	RolledAgain      // for other fragments
	FragmentFound    // Name, Text is its class
	NewClass         // Name
	CardChosen       // Name
	SpareKept        // Name is a piece you already have
	CardImbued       // Name, Text is the memory fragment
	CardStarred      // Name, Amount is how many stars it has now
	CardForgotten    // Name
	TreasureGathered // Name
	CollarFound      // Amount
	CardStands       // Name is something that's still standing after a fight
	RowMatters       // Text is how it changed the fight that's starting

	// These are for dice.
	DiceRolled    // Dice are the new ones, and Text is what they show
	DieBorrowed   // from your next turn. The roll comes next
	DiceLost      // Amount, from your next turn
	DieTurned     // Dice is the one, which showed Blocked, and now shows Amount
	DieKept       // Dice is the one, which shows Amount
	DiceEnchanted // Name is what's on them now, Text says which dice, and Amount is for how many turns, or 0 for the fight
	DieImproved   // Name is one of your own dice, and Text is the enchantment it has now, for the rest of the run
	DieSwapped    // Name is one of your own dice, and Text is the kind it is now
	CardCharged   // Name has Amount of charge now, out of Blocked. Dice are what you added

	// Exploration choices that do not resolve an encounter.
	RoomPassed // Name is permanently given up
	ToolUsed   // Name of the tool, Text is the newly revealed card
)

// Stage identifies the part of combat responsible for an event. These
// describe rule boundaries, independent of animation timing.
type Stage uint8

const (
	Playing Stage = iota + 1
	Blow
	Reacting
	EndingTurn
	EnemyMove
	StartingTurn
)

// Action is the branch of a combat result that produced an event. IDs
// belong to one fight. Reactions inherit the contact that set them off.
type Action struct {
	ID, Parent uint32
	Hit        int // one-based contact within this command, including blocked blows
	Stage      Stage
	Trigger    When
	Effect     EffectID
}

// Direct excludes effects triggered by the action, even when both have
// the same content ID. A direct blow is part of its parent's action.
func (a Action) Direct(parent Action) bool {
	return a.ID == parent.ID || a.Stage == Blow && a.Parent == parent.ID
}

// enter and leave bracket nested actions without building an event tree.
// Each event carries its ancestry, so the flat result stays in rule order.
func (f *Fight) enter(stage Stage) Action {
	parent := f.action
	f.serial++
	f.action.ID, f.action.Parent, f.action.Stage = f.serial, parent.ID, stage
	if stage == Blow {
		f.contacts++
		f.action.Hit = f.contacts
	}
	return parent
}

// A nested reaction replaces the current trigger, but keeps the contact
// to which it belongs. Delayed rules use their original effect identity.
func (f *Fight) enterReaction(when When, id EffectID) Action {
	parent := f.enter(Reacting)
	f.action.Trigger, f.action.Effect = when, id
	return parent
}

func (f *Fight) leave(parent Action) { f.action = parent }

// Incoming captures one enemy strike. A partial dodge and the damage
// that gets through share the same swing, projectile and sound.
type Incoming struct {
	Enemy  EnemyID
	Ranged bool
	Dodge  Dodging
}

// FullyDodged means the attack never touched you. Even a fully blocked
// attack makes contact, as does one reduced to zero by protection alone.
func (e Event) FullyDodged() bool {
	return e.Incoming.Dodge.Damage > 0 && e.Blocked == 0 && e.Amount == 0
}

// Vitals are the visible totals after a hit, heal or block gain. A client
// animating an earlier hit cannot use the final health or guess how much
// permanent block the rules spent on it.
type Vitals struct {
	Health, Block, KeptBlock int
}

func (f *Fight) vitals() Vitals { return Vitals{f.Health, f.Guard(), f.KeptBlock} }

// Event is one thing that happened. Which fields are set depends on the kind.
//
// Names are only for telling the player. To show what happened, use Who and
// Card, because there could be two Skeletons, or two Punches.
type Event struct {
	Incoming Incoming // for PlayerAttacked
	Action   Action
	Play     *PlayResult // for the card or equipment that started this action
	After    Vitals      // at the instant health or block changed
	Kind     EventKind
	Name     string
	Who      Subject // the enemy it's about. It's You for anything about you, or nobody
	Card     Card    // the card or item it's about
	Target   Rank
	Amount   int
	Blocked  int
	Text     string
	Type     DamageType // for damage
	Dice     []Die
	// A single swing can reach several enemies. Keep blocked blows in
	// the same sequence so playback never has to guess from later events.
	Swing  int  // starts at one for each card, zero for indirect damage
	Lethal bool // this blow defeated the target

	// These are for the log.
	Aura  AuraID // which one Text is, if it's someone getting or losing it
	Which string // Name, and where they are if there's another like them
	Cause Cause
	Sum   Sum // for damage, how it came to that much
}

// cardEvent is something that happened to a card or item.
func cardEvent(cat *Catalog, kind EventKind, c Card) Event {
	return Event{Kind: kind, Card: c, Name: c.kind(cat).Name}
}

func (f *Fight) emit(e Event) {
	e.Action = f.action
	if f.trace != nil {
		f.traceEvent(e)
	}
	// Trials observe hidden grants and expiry above. No marker event should
	// reach playback, forecasts or the log, even when it was refused.
	if e.Aura != "" && e.Aura.Kind(f.Catalog).Hidden {
		return
	}
	if f.playResult != nil && e.Who != You {
		f.playResult.include(e)
	}
	if f.source.hidden {
		e.hideSource()
	}
	gave := e.Cause.Gave
	e.Cause = f.causeNow()
	e.Cause.Gave = gave
	e.Dice = cloneRolled(e.Dice)
	f.events = append(f.events, e)
}

// Keep the damage or noise but omit both the attribution and playback cue.
func (e *Event) hideSource() {
	e.Action.Effect = ""
	if e.Kind == AuraHurt || e.Kind == NoiseMade {
		e.Text = ""
	}
}

// tell adds an event about someone, and fills in who they are.
func (f *Fight) tell(who Subject, e Event) {
	e.Who, e.Name, e.Which = who, f.nameOf(who), f.which(who)
	f.emit(e)
}

func (f *Fight) takeEvents() []Event {
	events := f.events
	f.resolver = resolver{}
	f.log = append(f.log, events...)
	return events
}
