// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// See docs/rules.md for executable examples of each rule.
package sim

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	handSize = 5 // what you start with, and the most you can hold as a turn starts
	drawSize = 2 // on every turn after the first
	keepSize = 2 // cards you never have to discard, however full of bad ones your hand is

	BarSize  = 10 // how many pips the exertion bar has, before any auras add to it. Filling the ones that aren't locked overexerts you
	lockSize = 3  // how many of them overexerting locks
)

type Outcome string

const (
	Ongoing Outcome = "ongoing"
	Won     Outcome = "won"
	Lost    Outcome = "lost"
)

// Fight is the whole state of one fight. Everything except the random source is
// plain data.
type Fight struct {
	*Person // you, shared with the run

	Round   int
	Block   int
	Enemies []Enemy // only the living ones, in the order they act
	Outcome Outcome

	Exertion  int      // how many pips are full
	Locked    int      // how many pips you can't use, from overexerting
	Winded    bool     // you've locked them all, so you're spending this turn catching your breath
	Drop      int      // how many cards you have to discard before you can do anything else
	attacks   int      // how many you've played this turn
	dodgeCost int      // spent across all hits, even if something restores breath
	played    []CardID // this turn, in order, since anything last broke your chains
	breath    int      // what you'll recover at the start of your next turn

	wasHurt  bool      // an attack has got past your block since your turn started
	moved    []Subject // every enemy who's been moved since then
	once     []reacted // what's already happened since then, if it only can once
	away     bool      // it isn't your turn
	usedUp   bool      // the card you've just played is gone for good
	stopping bool      // what you just used ends your turn
	eased    int       // how many turns pips have been coming back for, since you last overexerted
	left     []CardID  // what you've left standing on the board, now you've won
	owed     int       // cards you'll draw when it is

	AbilityUsed bool
	QuickUsed   bool

	Equipped []Card // active copies with charges spent this fight

	Hand      []Card
	Draw      []Card // the top is the end of the slice
	Discard   []Card
	Graveyard []Card

	Placed []Placed  // the cards you've put in the line
	fallen []EnemyID // who's died since your last turn, but could get back up
	unhurt []Subject // who still had all of their health as your turn started
	fought Fought    // how it's gone so far

	allEnemies []AuraStack // permanent conditions shared by newcomers
	grants     []grant     // everyone's auras
	joined     Subject     // the last number given to an enemy

	rng        *rand.Rand
	events     []Event   // what the current command has done so far
	log        []Event   // and everything before that
	cast       []EnemyID // everyone who's ever been in it, by their number
	using      Card      // the card or item that's happening now
	bonus      Sum       // the extra damage it does
	usingBonus Sum       // the same, for all of that card or item
	swinging   bool      // it's you hitting someone yourself
	chosen     Command   // which of a card's choices you made
	source     source    // what's giving out auras now
	cause      string    // the effect that's happening now
	reacting   int       // how many auras have set each other off
}

var (
	ErrFightOver  = errors.New("the fight is over")
	ErrNoCard     = errors.New("there's no card there")
	ErrUnplayable = errors.New("that card can't be played")
	ErrNoTarget   = errors.New("there's no enemy there")
	ErrWinded     = errors.New("all of your exertion is locked, so you can only use your quick action or end your turn")
	ErrNotClear   = errors.New("that card doesn't need clearing")
	ErrBadDiscard = errors.New("you can only discard other cards from your deck that you could play")
	ErrNoDrop     = errors.New("your hand isn't too full")
)

// Setup is who you are, and what you bring.
type Setup struct {
	Adventurer AdventurerID
	Health     int
	MaxHealth  int      // before any auras lower it
	Added      []CardID // cards in your deck that last until you deal with them
	Threat     int
	Trees      []TreeID   // the ones you've opened. Talents open their own
	Talents    []TalentID // which bring their own cards
	Memories   int        // to spend
	Experience int        // towards your next one
	Keepsakes  int        // to open trees with
	Deck       []CardID   // any other cards of yours
	Equipped   []CardID   // explicit scenario copies, also owned. There are always enough slots for them
	Lasting    []Lasting
}

// NewFight shuffles everything and starts your first turn. The same seed,
// setup, enemies, and commands always give the same fight.
func NewFight(seed uint64, s Setup, enemies []Enemy) (*Fight, []Event) {
	you := newPerson(s)
	return startFight(seed, you, enemies, OpeningAuras{})
}

// openFight runs after the opening upkeep so timed effects get their
// full duration. Give everyone their auras before starting any clocks.
func (f *Fight) openFight(o OpeningAuras) {
	for i, auras := range o.Auras {
		for _, a := range auras {
			f.SetAura(Subject(i+1), a)
		}
	}
	for _, a := range o.Yours {
		f.SetAura(You, a)
	}
	for i := range f.Enemies {
		f.firstMove(&f.Enemies[i])
	}
	f.dropRefused()
	// Starting effects react once, in the usual order, even when several
	// sources contributed to one aura. Only report what happens afterwards.
	before := len(f.events)
	f.happens(You, onFightStart, moment{})
	f.events = f.events[:before]
	f.logOpening()
}

// dropRefused takes back whatever someone starts with that they can't have, because of
// something else they start with.
func (f *Fight) dropRefused() {
	var refused []grant // found first, because what they can have depends on all of it
	for _, g := range slices.Clone(f.grants) {
		if g.on != You && f.refuses(g.on, g.aura.Kind(), g.stacks) {
			refused = append(refused, g)
		}
	}
	f.takeGrants(func(g grant) bool { return slices.Contains(refused, g) })
}

// startFight shuffles in any temporary cards before drawing the first hand.
func startFight(seed uint64, you *Person, enemies []Enemy, opening OpeningAuras) (*Fight, []Event) {
	f := &Fight{
		Person:     you,
		allEnemies: opening.AllEnemies,
		Equipped:   you.Loadout(),
		Outcome:    Ongoing,
		rng:        rand.New(rand.NewPCG(seed, 0)),
	}
	f.Draw = slices.DeleteFunc(slices.Concat(you.Cards, you.Added), func(c Card) bool { return slices.Contains(you.Worn, c.Num) })
	f.Draw = append(f.Draw, you.newCards(you.auraCards())...)
	f.Draw = append(f.Draw, you.newCards(groundCards(opening.Yours))...)
	f.shuffle(f.Draw)
	for _, e := range enemies {
		f.addEnemy(e)
	}
	f.bringAuras()
	f.carryOn(you.Carried)
	you.Lasting, you.Added, you.Carried = nil, nil, nil // the fight has them now
	f.startTurn(&opening)
	return f, f.takeEvents()
}

// giveBack returns what lasts after winning: the cards that stay in your deck, and
// any auras that outlast the fight.
func (f *Fight) giveBack() {
	f.happens(You, onFightEnd, moment{})
	for _, card := range slices.Concat(f.Hand, f.Draw, f.Discard) {
		if do := card.Kind().onFightEnd; do != nil {
			f.as(source{name: string(card.ID)}, func() { do(f, You, moment{card: true, holding: card.Num}) })
		}
	}
	for _, g := range f.grants {
		if t := (Term{Until: g.until}); g.on == You && t.Outlasts() {
			f.Lasting = append(f.Lasting, Lasting{g.aura, g.from.name, g.stacks, g.until})
		}
	}
}

// keep leaves a card in your deck for the next fight, even though it isn't yours.
func (f *Fight) keep(num int) {
	card, found := find(slices.Concat(f.Hand, f.Draw, f.Discard), func(c Card) bool { return c.Num == num })
	if found {
		f.Added = append(f.Added, card.afterHolding())
	}
}

// bringAuras gives you what you already had when the fight began. Only your first
// keystone is who you are, so any others only bring their cards.
func (f *Fight) bringAuras() {
	if you := f.Adventurer.Kind(); you.helps {
		f.put(You, AuraID(you.ID), source{name: string(you.ID)}, 1, Term{})
	}
	for _, id := range f.Talents {
		if t := id.Kind(); t.helps && (t.Tier != Keystone || id == f.Keystone()) {
			f.put(You, AuraID(id), source{name: string(id)}, 1, Term{})
		}
	}
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks, Term{Until: l.Until})
	}
	f.bringGear()
}

// bringGear is what your equipment gives you from the start. wear is for the rest of the fight.
func (f *Fight) bringGear() {
	for _, c := range f.Equipped {
		for _, a := range c.Kind().Gear.auras {
			f.put(You, a.Aura, c.worn(), a.Stacks, Term{})
		}
	}
}

// Apply checks the command, changes the fight, and reports what happened.
// If the command isn't allowed, it returns an error and changes nothing.
func (f *Fight) Apply(c Command) ([]Event, error) {
	if err := f.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case PlayCard:
		f.play(c)
	case ClearCard:
		f.clear(c)
	case Activate:
		f.useItem(c)
	case UseAbility:
		f.useAbility()
	case Shift:
		f.shift(c)
	case DropCards:
		f.drop(c)
	case EndTurn:
		f.endTurn()
	}
	if f.stopping && f.Outcome == Ongoing {
		f.endTurn()
	}
	return f.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (f *Fight) Check(c Command) error {
	if f.Outcome != Ongoing {
		return ErrFightOver
	}
	if f.Drop > 0 || c.Kind == DropCards {
		return f.canDrop(c)
	}
	switch c.Kind {
	case PlayCard:
		return f.canPlay(c)
	case ClearCard:
		return f.canClear(c)
	case Activate:
		return f.canUseItem(c)
	case UseAbility:
		return f.canUseAbility()
	case Shift:
		return f.canShift(c)
	case EndTurn:
		return nil
	}
	if c.Kind < CommandKinds {
		return ErrInFight
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) startTurn(opening *OpeningAuras) {
	f.Round++
	f.Block, f.attacks, f.dodgeCost = 0, 0, 0
	f.wasHurt, f.once, f.stopping = false, nil, false
	f.QuickUsed, f.moved = false, nil
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	f.getUp()
	if f.aurasPass(); f.Outcome != Ongoing {
		return
	}
	if f.placedAct(); f.Outcome != Ongoing {
		return
	}
	f.away = false
	if opening != nil {
		f.openFight(*opening)
	}
	f.noteUnhurt()
	if f.Winded {
		f.enemiesChoose()
		return // you draw nothing
	}
	if f.Round > 1 {
		f.recoverBar()
	}
	f.enemiesChoose()
	f.drawUp()
}

// drawUp adds to what you kept. If that's more than you can hold, you choose what to
// discard, and nothing else can happen until you have.
func (f *Fight) drawUp() {
	if f.Round == 1 {
		f.draw(handSize)
		return
	}
	f.draw(drawSize + f.owed)
	f.owed = 0
	extra := countWhere(f.Hand, func(c Card) bool { return !c.Bonus() }) - handSize - f.extra(You, HandSize)
	f.Drop = max(0, min(extra, countWhere(f.Hand, Card.Spare)-keepSize))
}

// Recovery is how much exertion you'd get back if your turn ended now. Every
// card of yours that you leave unplayed is a chance to breathe.
func (f *Fight) Recovery() int { return f.recovery(f.breaths()) }

// recovery applies a penalty once to the whole turn, including base recovery.
func (f *Fight) recovery(unplayed int) int {
	return max(0, f.Adventurer.Kind().Recovery+unplayed+f.extra(You, BreathGained)-f.extra(You, BreathLost))
}

// breaths is none while you're winded, because you've already caught your breath.
func (f *Fight) breaths() int {
	if f.Winded {
		return 0
	}
	n := countWhere(f.Hand, func(card Card) bool {
		k := card.Kind()
		return (k.yours() || k.Item()) && !card.Bonus()
	})
	for _, card := range f.Hand {
		if ask := card.Kind().beforeBreath; ask != nil {
			n = min(n, ask(f, You, moment{size: n}))
		}
	}
	return n
}

func (f *Fight) endTurn() {
	unplayed := f.breaths()
	f.away = true
	f.Winded = false
	f.enemiesAct(unplayed)
}

// holdCards counts only cards kept through the end of your turn. Those
// drawn during the enemies' actions start fresh.
func (f *Fight) holdCards() {
	for i := range f.Hand {
		f.Hand[i].held++
	}
}

// inOrder is everyone who's about to act, from the front. It's fixed before anyone moves, so
// they each act exactly once.
func (f *Fight) inOrder() []Enemy {
	slices.SortFunc(f.Enemies, func(a, b Enemy) int { return int(a.At - b.At) })
	for i := range f.Enemies {
		f.Enemies[i].swapped = false
	}
	return slices.Clone(f.Enemies)
}

// enemiesAct finishes your turn, lets the enemies act, and starts the next one. You
// keep whatever you're holding, unless you earned it from a chain, or the card says otherwise.
func (f *Fight) enemiesAct(unplayed int) {
	f.away = true
	if f.caught(); f.settle() {
		return
	}
	f.breath = f.recovery(unplayed)
	f.happens(You, onWait, moment{size: unplayed})
	f.stillHolding()
	f.endChains()
	f.holdCards()

	for _, e := range f.inOrder() { // an aura could kill one of them on the way
		if i := f.enemyNumbered(e.num); i >= 0 {
			f.enemyActs(&f.Enemies[i])
		}
		if f.settle() {
			return
		}
	}
	if !f.wasHurt {
		f.happens(You, onUnhurt, moment{})
	}
	f.startTurn(nil)
}

// settle ends the fight if anything has decided it, and says whether it's over.
func (f *Fight) settle() bool {
	f.trample()
	switch {
	case f.Outcome != Ongoing:
	case f.Health <= 0:
		f.finish(Lost)
	case len(f.Enemies) == 0:
		f.finish(Won)
	}
	return f.Outcome != Ongoing
}

func (f *Fight) finish(o Outcome) {
	f.Outcome = o
	f.Health = max(0, f.Health)
	f.emit(Event{Kind: FightEnded, Name: string(o), Amount: f.Round})
}
