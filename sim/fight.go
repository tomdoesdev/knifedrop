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
	drawSize  = 5  // each turn
	leastDraw = 2  // however many bad cards you're still holding
	mostHeld  = 10 // drawing as a turn starts never takes you past this

	BarSize  = 10 // how many pips the exertion bar has, before any auras add to it. Filling the ones that aren't locked overexerts you
	lockSize = 3  // how many of them overexerting locks
)

// These are for working out what a deck can do, without playing it.
const (
	CardsATurn = drawSize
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

	Round     int
	Block     int     // what fades as your next turn starts
	KeptBlock int     // block that doesn't. Damage only gets to it once the rest is gone
	Enemies   []Enemy // only the living ones, in the order they act
	Outcome   Outcome

	Exertion  int  // how many pips are full
	Locked    int  // how many pips you can't use, from overexerting
	Winded    bool // you've locked them all, so you're spending this turn catching your breath
	attacks   int  // how many you've played this turn
	dodgeCost int  // spent across all hits, even if something restores breath
	history   combatHistory
	played    []CardID // this turn, in order, since anything last broke your chains
	breath    int      // what you'll recover at the start of your next turn

	wasHurt      bool      // an attack has got past your block since your turn started
	moved        []Subject // every enemy who's been moved since then
	movedBefore  int       // how many of those were moved before what you're using now
	once         []reacted // what's already happened since then, if it only can once
	away         bool      // it isn't your turn
	stopping     bool      // what you just used ends your turn
	tooFar       bool      // you're overexerting, so what you're playing ends your turn
	eased        int       // how many turns pips have been coming back for, since you last overexerted
	left         []CardID  // what you've left standing on the board, now you've won
	pendingDraws []handChange
	owed         int // cards you'll draw when it is

	abilitySpent int
	AbilityUsed  bool
	UsedAbility  bool // this turn. An item has a turn of its own
	UsedItem     bool

	Equipped []Card // active copies with charges spent this fight

	Hand      []Card
	Draw      []Card // the top is the end of the slice
	Discard   []Card
	Graveyard []Card

	Placed []Placed  // the cards you've put in the line
	fallen []EnemyID // who's died since your last turn, but could get back up

	allEnemies []AuraStack // permanent conditions shared by newcomers
	grants     []grant     // everyone's auras
	joined     Subject     // the last number given to an enemy

	rng    *rand.Rand
	events []Event   // what the current command has done so far
	log    []Event   // and everything before that
	cast   []EnemyID // everyone who's ever been in it, by their number
	attackContext
	reactionContext
	ahead int // how many turns from now something's being worked out for
}

var (
	ErrFightOver  = errors.New("the fight is over")
	ErrNoCard     = errors.New("there's no card there")
	ErrUnplayable = errors.New("that card can't be played")
	ErrNoTarget   = errors.New("there's no enemy there")
	ErrWinded     = errors.New("all of your exertion is locked, so you can only use an item or your ability, or end your turn")
	ErrNotClear   = errors.New("that card doesn't need clearing")
	ErrBadDiscard = errors.New("you can only discard other cards from your deck that you could play")
)

// Setup is who you are, and what you bring.
type Setup struct {
	Adventurer AdventurerID
	Health     int
	MaxHealth  int      // before any auras lower it
	Added      []CardID // cards in your deck that last until you deal with them
	Threat     int
	Class      ClassID      // whose cards and fragments you're offered
	Fragments  []FragmentID // the ones you're carrying
	ImbueSlots int
	Grown      []Grown  // what you've already done to some of your cards
	Memories   int      // to spend
	Deck       []CardID // your whole deck, or nothing for the one your class starts with
	Equipped   []CardID // explicit scenario copies, also owned. There are always enough slots for them
	Lasting    []Lasting
}

// NewFight shuffles everything and starts your first turn. The same seed,
// setup, enemies, and commands always give the same fight.
func (cat *Catalog) NewFight(seed uint64, s Setup, enemies []Enemy) (*Fight, []Event) {
	you := newPerson(cat, s)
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
		if g.on != You && f.refuses(g.on, g.aura.Kind(f.Catalog), g.stacks) {
			refused = append(refused, g)
		}
	}
	f.takeGrants(func(g grant) bool { return slices.Contains(refused, g) })
}

// startFight shuffles in any temporary cards before drawing the first hand.
func startFight(seed uint64, you *Person, enemies []Enemy, opening OpeningAuras) (*Fight, []Event) {
	return openBattle(seed, you, enemies, opening, 0, nil)
}

// Trial sets up an isolated editor fight. Existing statuses precede the
// opening reactions. A freshly granted status can then react to being gained.
type Trial struct {
	Exertion    int
	Opening     OpeningAuras
	Grant       AuraID
	EnemyHolder bool
	Trace       *[]RuleStep
}

func (t Trial) Fight(cat *Catalog, seed uint64, s Setup, enemies []Enemy) *Fight {
	f, _ := openBattle(seed, newPerson(cat, s), enemies, t.Opening, t.Exertion, t.Trace)
	if t.Grant != "" {
		who := Subject(You)
		if t.EnemyHolder && len(f.Enemies) > 0 {
			who = f.Enemies[0].num
		}
		f.giveAura(who, t.Grant, 1, Term{})
		f.settle()
		f.takeEvents()
	}
	return f
}

func openBattle(seed uint64, you *Person, enemies []Enemy, opening OpeningAuras, bar int, trace *[]RuleStep) (*Fight, []Event) {
	f := &Fight{
		Exertion:   bar,
		history:    combatHistory{trace: trace},
		Person:     you,
		allEnemies: opening.AllEnemies,
		Equipped:   you.Loadout(),
		Outcome:    Ongoing,
		rng:        rand.New(rand.NewPCG(seed, 0)),
	}
	f.Draw = slices.DeleteFunc(slices.Concat(you.Cards, you.Added), func(c Card) bool { return slices.Contains(you.Worn, c.Num) })
	f.Draw = append(f.Draw, you.newCards(you.auraCards())...)
	f.Draw = append(f.Draw, you.newCards(openingCards(you.Catalog, opening.Yours))...)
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
		if do := card.Kind(f.Catalog).onFightEnd; do != nil {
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
	// A permanent copy is already in the next fight. Adding it again
	// would put one identity in two piles and make the save invalid.
	same := func(c Card) bool { return c.Num == num }
	if slices.ContainsFunc(f.Cards, same) || slices.ContainsFunc(f.Added, same) {
		return
	}
	card, found := find(slices.Concat(f.Hand, f.Draw, f.Discard), same)
	if found {
		f.Added = append(f.Added, card.afterHolding())
	}
}

// bringAuras gives you what you already had when the fight began.
func (f *Fight) bringAuras() {
	for _, id := range f.always() {
		f.put(You, id, source{name: string(id)}, 1, Term{})
	}
	for _, l := range f.Lasting {
		f.put(You, l.Aura, source{name: l.From}, l.Stacks, Term{Until: l.Until})
	}
	f.bringGear()
}

// always is what's true of you in every fight, because of who you are.
func (f *Fight) always() []AuraID {
	var all []AuraID
	if you := f.Adventurer.Kind(f.Catalog); you.helps {
		all = append(all, AuraID(you.ID))
	}
	if you := f.Class.Kind(f.Catalog); you.helps {
		all = append(all, AuraID(you.ID))
	}
	return all
}

// bringGear is what your equipment gives you from the start. wear is for the rest of the fight.
func (f *Fight) bringGear() {
	for _, c := range f.Equipped {
		for _, a := range c.Kind(f.Catalog).Gear.auras {
			f.put(You, a.Aura, c.worn(), a.Stacks, Term{})
		}
	}
}

// Keep validation and execution together. Previews, replays and player
// commands must all agree on what can happen in a fight.
var fightCommands = map[CommandKind]operation[Fight, Command]{
	PlayCard:   {(*Fight).canPlay, (*Fight).play},
	ClearCard:  {(*Fight).canClear, (*Fight).clear},
	Activate:   {(*Fight).canUseItem, (*Fight).useItem},
	UseAbility: {(*Fight).canUseAbility, (*Fight).useAbility},
	Shift:      {(*Fight).canShift, (*Fight).shift},
	EndTurn:    {func(*Fight, Command) error { return nil }, func(f *Fight, _ Command) { f.stopping = true }},
}

// Apply checks the command, changes the fight, and reports what happened.
// If the command isn't allowed, it returns an error and changes nothing.
func (f *Fight) Apply(c Command) ([]Event, error) {
	if err := f.Check(c); err != nil {
		return nil, err
	}
	return f.applyChecked(c), nil
}

// Run has already checked the command, including any Lua restrictions.
func (f *Fight) applyChecked(c Command) []Event {
	f.finishAction(f.resolve(c))
	return f.takeEvents()
}

// resolve runs a checked action through its last reaction. Predictions can now
// read the damage before an enemy acts, even when the action ends the turn.
func (f *Fight) resolve(c Command) *rest {
	f.history.startAction(c.Kind)
	enemies := len(f.Enemies)
	fightCommands[c.Kind].do(f, c)
	if f.Outcome != Ongoing || !f.ending() {
		return nil
	}
	left := f.resting() // Count unplayed cards before changing Winded.
	if f.tooFar {
		f.tireOut(len(f.Enemies) < enemies)
	} else {
		f.Winded = false
	}
	return &left
}

// History includes the enemy turn if the command caused one.
func (f *Fight) finishAction(left *rest) {
	if left != nil {
		f.enemiesAct(*left)
	}
	f.history.finishAction()
}

// Check says why a command isn't allowed, or returns nil if it is.
func (f *Fight) Check(c Command) error {
	if f.Outcome != Ongoing {
		return ErrFightOver
	}
	if action, ok := fightCommands[c.Kind]; ok {
		return action.check(f, c)
	}
	if _, ok := betweenCommands[c.Kind]; ok {
		return ErrInFight
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) startTurn(opening *OpeningAuras) {
	f.Round++
	f.expireDiscounts()
	f.beginHistory()

	f.attacks, f.dodgeCost = 0, 0
	f.wasHurt, f.once, f.stopping, f.tooFar = false, nil, false, false
	f.UsedItem, f.UsedAbility, f.moved, f.movedBefore = false, false, nil, 0
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	f.blockFades()
	f.getUp()
	// Any start-of-turn effect can end the fight before you draw.
	for _, step := range []func(){f.aurasPass, f.deliver, f.placedAct} {
		step()
		if f.Outcome != Ongoing {
			return
		}
	}
	f.away = false
	if opening != nil {
		f.openFight(*opening)
	}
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

// drawUp is your new hand. Anything you've kept is on top of that, except that a card that gets in
// your way takes the place of one you'd have drawn.
func (f *Fight) drawUp() {
	n := drawSize
	if f.Round == 1 {
		n = max(n, f.innateFirst())
	} else {
		n = max(leastDraw, n-countWhere(f.Hand, func(c Card) bool { return c.Kind(f.Catalog).Negative() })) + f.owed
	}
	ordinary := n - f.owed
	f.owed = 0
	start := len(f.Hand)
	f.draw(min(n, mostHeld-countWhere(f.Hand, func(c Card) bool { return !c.Bonus(f.Catalog) })))
	for _, change := range f.pendingDraws {
		change.start += ordinary
		change.end += ordinary
		change.apply(f.Catalog, f.Hand[start:])
	}
	f.pendingDraws = nil
}

// innateFirst puts every innate card on top of the draw pile, and says how many there are.
func (f *Fight) innateFirst() int {
	var others, innate []Card
	for _, card := range f.Draw {
		if f.HasKeyword(card, Innate) {
			innate = append(innate, card)
		} else {
			others = append(others, card)
		}
	}
	f.Draw = slices.Concat(others, innate)
	return len(innate)
}

// ending is whether you won't get to do anything else this turn. Whatever you'd be given waits
// for your next one.
func (f *Fight) ending() bool { return f.away || f.stopping || f.tooFar }

// Recovery is how much exertion you'd get back if your turn ended now. Every
// card of yours that you leave unplayed is a chance to breathe.
func (f *Fight) Recovery() int { return f.recovery(f.breaths()) }

// recovery applies a penalty once to the whole turn, including base recovery.
func (f *Fight) recovery(unplayed int) int {
	return max(0, f.Adventurer.Kind(f.Catalog).Recovery+unplayed+f.extra(You, BreathGained)-f.extra(You, BreathLost))
}

// breaths is how many cards you're about to discard that get you some breath. One that you're
// keeping doesn't. It's none while you're winded, because you've already caught your breath.
func (f *Fight) breaths() int {
	return f.unplayed(func(c Card) bool { return !f.HasKeyword(c, Retain) })
}

// unplayed counts cards of your own that you still have.
func (f *Fight) unplayed(counts func(Card) bool) int {
	if f.Winded {
		return 0
	}
	n := countWhere(f.Hand, func(card Card) bool {
		k := card.Kind(f.Catalog)
		return (k.yours() || k.Item()) && !card.Bonus(f.Catalog) && counts(card)
	})
	for _, card := range f.Hand {
		if ask := card.Kind(f.Catalog).beforeBreath; ask != nil {
			n = min(n, ask(f, You, moment{size: n}))
		}
	}
	return n
}

// rest is what you've left undone as your turn ends.
type rest struct{ unplayed, breaths int }

func (f *Fight) resting() rest {
	return rest{f.unplayed(func(Card) bool { return true }), f.breaths()}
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

// enemiesAct finishes your turn, lets the enemies act, and starts the next one.
func (f *Fight) enemiesAct(left rest) {
	f.away = true
	if f.settle() {
		return
	}
	f.breath = f.recovery(left.breaths)
	end := f.Exertion
	f.happens(You, onWait, moment{size: left.unplayed, endBar: &end})
	f.history.endBar = end
	f.stillHolding()
	f.endChains()
	f.discardHand()

	f.noteIdle()
	for _, e := range f.inOrder() { // an aura could kill one of them on the way
		if i := f.enemyNumbered(e.num); i >= 0 {
			f.enemyActs(&f.Enemies[i])
		}
		if f.settle() {
			return
		}
	}
	f.allRecover()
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
	f.history.pending = nil
	f.Health = max(0, f.Health)
	f.emit(Event{Kind: FightEnded, Name: string(o), Amount: f.Round})
}

// openingCards is what some auras put in your deck for the fight that's starting.
func openingCards(cat *Catalog, auras []AuraStack) []CardID {
	var added []CardID
	for _, a := range auras {
		if k := a.Aura.Kind(cat); !k.usual.Outlasts() { // or it's one of yours already
			added = append(added, slices.Repeat(k.shuffled(), a.Stacks)...)
		}
	}
	return added
}

// Retaining a card does not retain a turn-only discount.
func (f *Fight) expireDiscounts() {
	for i, c := range f.Hand {
		if c.expires {
			f.Hand[i].Cheaper = 0
			f.Hand[i].expires = false
		}
	}
}
