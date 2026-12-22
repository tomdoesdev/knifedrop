// Package sim holds all the rules of Knifedrop. It knows nothing about screens
// or input: a client sends commands, and gets back events that say what happened.
//
// The exact rules are in docs/combat-prototype.md.
package sim

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

const (
	handSize = 5
	minDraw  = 2 // however many cards are stuck in your hand

	BarSize    = 10 // filling the exertion bar overexerts you
	MaxBlocked = 7
	recovery   = 5 // exertion you lose at the start of a normal turn
	windedBar  = 5 // where the bar drops to while you catch your breath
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

	Exertion int  // how full the bar is. It can go past BarSize
	Blocked  int  // pips that always count as full
	Winded   bool // you're spending this turn catching your breath

	AbilityUsed bool
	nimbleFrom  int // the round your next item gets snatched from, or 0

	QuickUsed bool
	Rummages  int // this turn

	Satchel []Card          // the items on show
	Bag     []Card          // the ones that aren't, with the next one first
	Dropped []Card          // yours again if you win
	Applied map[Slot]CardID // items applied to your gear
	onBelt  []Card          // what was on your belt as the fight began
	packed  []Card          // and what was in your baggage

	Hand      []Card
	Draw      []Card // the top is the end of the slice
	Discard   []Card
	Graveyard []Card
	knownTop  int // how many cards on top of the draw pile you put there

	grants []grant // everyone's auras
	joined Subject // the last number given to an enemy

	rng      *rand.Rand
	events   []Event // what the current command has done so far
	acting   Slot    // the gear whose card is being played
	source   source  // what's giving out auras now
	cause    string  // the effect that's happening now
	reacting int     // how many auras have set each other off
	bonus    int     // extra damage the card being played does
	using    Card    // the card or item that's happening
	onto     Slot    // the gear it's being applied to
}

type CommandKind int

const (
	PlayCard  CommandKind = iota
	ClearCard             // deal with a negative card by discarding others
	TakeItem              // from the satchel, onto your draw pile
	UseBelt
	Rummage
	DropItem
	UseAbility
	EndTurn

	// These are for between fights, and belong to a Run.
	EatToHeal
	EatForFatigue
	TakeIdol
	NextFight
)

type Command struct {
	Kind    CommandKind
	Index   int    // which card in your hand, or item in the satchel or belt
	Target  Square // where it's aimed, if the card needs a target
	Discard []int  // which cards in your hand you give up to clear a card
	On      Slot   // which gear to apply an item to
	Item    CardID // what to drop
}

var (
	ErrFightOver  = errors.New("the fight is over")
	ErrNoCard     = errors.New("there's no card there")
	ErrUnplayable = errors.New("that card can't be played")
	ErrNoTarget   = errors.New("there's no enemy there")
	ErrWinded     = errors.New("you're still catching your breath")
	ErrNotClear   = errors.New("that card doesn't need clearing")
	ErrBadDiscard = errors.New("you can only discard other cards that you could play")
)

// Setup is who you are, what you bring to a fight, and who's in it.
type Setup struct {
	Adventurer AdventurerID
	Health     int
	MaxHealth  int // before Fatigue
	Fatigue    int
	Attention  int
	Gear       []GearKind
	Deck       []CardID // cards that aren't on any gear
	Satchel    []CardID // every combat item in your pack
	Belt       []CardID
	Baggage    []CardID
	Enemies    []Enemy
}

// NewFight shuffles everything and starts your first turn. The same seed,
// setup, and commands always give the same fight.
func NewFight(seed uint64, s Setup) (*Fight, []Event) {
	return startFight(seed, newPerson(s), s.Enemies)
}

func startFight(seed uint64, you *Person, enemies []Enemy) (*Fight, []Event) {
	f := &Fight{
		Person:  you,
		Bag:     you.Pack,
		Applied: map[Slot]CardID{},
		Outcome: Ongoing,
		onBelt:  slices.Clone(you.Belt),
		packed:  slices.Clone(you.Baggage),
		rng:     rand.New(rand.NewPCG(seed, 0)),
	}
	for _, g := range you.Worn {
		f.Draw = append(f.Draw, g.Cards...)
	}
	f.shuffle(f.Draw)
	for _, e := range enemies {
		f.join(e)
	}
	f.shuffle(f.Bag)
	f.loadUp()
	you.Pack, you.Lasting = nil, nil // the fight has them now
	f.startTurn()
	return f, f.takeEvents()
}

// giveBack returns what you still have after winning. Only used consumables are
// gone, so anything you drew or dropped goes back where it was.
func (f *Fight) giveBack() {
	for _, card := range slices.Concat(f.Satchel, f.Bag, f.Hand, f.Draw, f.Discard, f.Dropped) {
		switch {
		case !card.Kind().Item():
		case slices.Contains(f.onBelt, card):
			f.Belt = append(f.Belt, card)
		case slices.Contains(f.packed, card):
			f.Baggage = append(f.Baggage, card)
		default:
			f.Pack = append(f.Pack, card)
		}
	}
	for _, g := range f.grants {
		if g.on == You && g.aura.Aura().ends != "" {
			f.Lasting = append(f.Lasting, Lasting{g.aura, g.from.name, g.stacks})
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
	case TakeItem:
		f.take(c)
	case UseBelt:
		card := f.Belt[c.Index]
		f.Belt = slices.Delete(f.Belt, c.Index, c.Index+1)
		f.useItem(card, c)
	case Rummage:
		f.rummage()
	case DropItem:
		f.drop(c)
	case UseAbility:
		f.useAbility()
	case EndTurn:
		f.endTurn()
	}
	return f.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (f *Fight) Check(c Command) error {
	if f.Outcome != Ongoing {
		return ErrFightOver
	}
	switch c.Kind {
	case PlayCard:
		return f.canPlay(c)
	case ClearCard:
		return f.canClear(c)
	case TakeItem:
		return f.canTake(c)
	case UseBelt:
		if c.Index < 0 || c.Index >= len(f.Belt) {
			return ErrNoItem
		}
		return f.canUseItem(f.Belt[c.Index], c)
	case Rummage:
		return f.canRummage()
	case DropItem:
		return f.canDrop(c)
	case UseAbility:
		return f.canUseAbility()
	case EndTurn:
		return nil
	case EatToHeal, EatForFatigue, TakeIdol, NextFight:
		return ErrInFight
	}
	return fmt.Errorf("unknown command %d", c.Kind)
}

func (f *Fight) canPlay(c Command) error {
	inHand := c.Index >= 0 && c.Index < len(f.Hand)
	if inHand && f.Hand[c.Index].Kind().Item() {
		return f.canUseItem(f.Hand[c.Index], c)
	}
	if f.Winded {
		return ErrWinded
	}
	if !inHand {
		return ErrNoCard
	}
	card := f.Hand[c.Index].Kind()
	if card.Play == nil {
		return ErrUnplayable
	}
	if card.Targeted && f.enemyAt(c.Target) < 0 {
		return ErrNoTarget
	}
	return nil
}

func (f *Fight) canClear(c Command) error {
	if f.Winded {
		return ErrWinded
	}
	if c.Index < 0 || c.Index >= len(f.Hand) {
		return ErrNoCard
	}
	card := f.Hand[c.Index].Kind()
	if !card.Negative() {
		return ErrNotClear
	}
	attacks := 0
	for n, i := range c.Discard {
		if i < 0 || i >= len(f.Hand) {
			return ErrNoCard
		}
		// Otherwise you could clear one negative card by throwing away another.
		if i == c.Index || slices.Contains(c.Discard[:n], i) || f.Hand[i].Kind().Play == nil {
			return ErrBadDiscard
		}
		given := f.Hand[i].Kind()
		if card.clearAttacks > 0 && !given.attack() {
			return card.clearCost()
		}
		attacks += given.Cost
	}
	if attacks < card.clearAttacks || card.clearCards > 0 && len(c.Discard) != card.clearCards {
		return card.clearCost()
	}
	return nil
}

// clearCost explains what it takes to clear a negative card.
func (c CardKind) clearCost() error {
	switch {
	case c.clearAttacks > 0:
		return fmt.Errorf("clearing a %s means discarding attack cards costing %d or more in total", c.Name, c.clearAttacks)
	case c.clearCards == 1:
		return fmt.Errorf("clearing a %s means discarding one other card", c.Name)
	}
	return fmt.Errorf("clearing a %s means discarding %d other cards", c.Name, c.clearCards)
}

func (f *Fight) clear(c Command) {
	card := f.Hand[c.Index]
	var kept []Card
	for i, other := range f.Hand {
		switch {
		case i == c.Index:
			f.Graveyard = append(f.Graveyard, other)
		case slices.Contains(c.Discard, i):
			f.Discard = append(f.Discard, other)
		default:
			kept = append(kept, other)
		}
	}
	f.Hand = kept
	f.emit(Event{Kind: CardCleared, Card: card, Name: card.Kind().Name})
}

func (f *Fight) play(c Command) {
	card := f.Hand[c.Index]
	f.Hand = slices.Delete(f.Hand, c.Index, c.Index+1)
	if card.Kind().Item() {
		f.useItem(card, c)
		return
	}
	f.emit(Event{Kind: CardPlayed, Card: card, Name: card.Kind().Name})
	// Worked out first, because a card could move or kill whoever's in the way.
	cost, overexerted := f.Cost(card, c.Target), f.WouldOverexert(card, c.Target)
	enemies := len(f.Enemies)
	f.carryOut(card, c.Target)
	if card.Kind().Loud {
		f.makeNoise(1)
	}
	// Discarded last, so a card that draws can't shuffle itself back in.
	f.Discard = append(f.Discard, card)

	f.Exertion += cost
	if overexerted {
		f.gain(You, Overexertion, source{}, 1, func() { f.emit(Event{Kind: Overexerted, Amount: f.Overexertion()}) })
	}
	switch {
	case f.settle(): // you keep the stack, even if this card won the fight
	case overexerted:
		f.Winded = len(f.Enemies) == enemies
		if !f.Winded {
			f.emit(Event{Kind: BreathKept})
		}
		f.enemiesAct()
	}
}

// carryOut does what a card or item says.
func (f *Fight) carryOut(card Card, target Square) {
	f.acting, f.bonus, f.source = card.Slot, f.AttackBonus(card), source{name: string(card.ID)}
	f.using = card
	if f.WouldOverexert(card, target) {
		f.playTwice(card, target)
	} else {
		card.Kind().Play(f, target)
	}
	f.using = Card{}
	f.acting, f.bonus, f.source = "", 0, source{}
}

// playTwice is the reward for giving a card everything you have left. The second
// time follows whoever it was aimed at, in case the first one moved them.
func (f *Fight) playTwice(card Card, target Square) {
	i, enemies := f.enemyAt(target), len(f.Enemies)
	card.Kind().Play(f, target)
	if len(f.Enemies) == 0 {
		return
	}
	if i >= 0 && len(f.Enemies) == enemies { // if anyone died, they've changed places in the list
		target = f.Enemies[i].At
	}
	said := len(f.events)
	card.Kind().Play(f, target)
	if len(f.events) > said { // otherwise there was nobody left to hit
		f.events = slices.Insert(f.events, said, Event{Kind: PlayedAgain, Card: card, Name: card.Kind().Name})
	}
}

func (f *Fight) startTurn() {
	f.Round++
	f.Block = 0
	f.QuickUsed, f.Rummages = false, 0
	f.emit(Event{Kind: TurnStarted, Amount: f.Round})
	if f.Round > longFight {
		f.makeNoise(1)
	}
	f.aurasPass()
	if f.Outcome != Ongoing {
		return
	}
	f.fillSatchel()
	if f.Winded {
		over := max(0, f.Exertion-BarSize)
		f.Exertion = max(windedBar, f.Blocked) + over
		f.enemiesChoose()
		return // you draw nothing
	}
	if f.Round > 1 {
		f.Exertion = max(f.Blocked, f.Exertion-recovery)
	}
	f.enemiesChoose()
	stuck := 0
	for _, card := range f.Hand {
		if card.Kind().Stuck {
			stuck++
		}
	}
	f.draw(max(minDraw, handSize-stuck))
}

func (f *Fight) endTurn() {
	f.Winded = false
	f.enemiesAct()
}

// enemiesAct finishes your turn, lets the enemies act, and starts the next one.
func (f *Fight) enemiesAct() {
	var kept []Card
	for _, card := range f.Hand {
		if card.Kind().Stuck {
			kept = append(kept, card)
		} else {
			f.Discard = append(f.Discard, card)
		}
	}
	f.Hand = kept

	// The order is fixed before anyone moves, so everyone acts exactly once.
	slices.SortFunc(f.Enemies, func(a, b Enemy) int {
		return cmp.Or(a.At.Row-b.At.Row, a.At.Col-b.At.Col)
	})
	for _, e := range slices.Clone(f.Enemies) { // an aura could kill one of them on the way
		if i := f.enemyNumbered(e.num); i >= 0 {
			f.enemyActs(&f.Enemies[i])
		}
		if f.settle() {
			return
		}
	}
	f.startTurn()
}

func (f *Fight) enemyActs(e *Enemy) {
	who, move := e.num, e.Next()
	if a, loses := f.losesTurn(*e); loses {
		f.emit(Event{Kind: EnemyLostTurn, Who: e.num, Name: e.Name(), Text: a.Name})
		if !move.advance {
			e.useStep()
		}
		if a.spentBy == spentByLosingTurn {
			f.spend(who, a.ID, 1, false)
		}
		return
	}
	if move.advance {
		f.moveToRow(e, 0)
		return // its real move is still to come
	}
	e.useStep()
	f.source = source{enemy: who}
	defer func() { f.source = source{} }()
	if move.Prepares != "" {
		f.emit(Event{Kind: EnemyPrepared, Who: e.num, Name: e.Name(), Text: move.Prepares})
		for _, other := range slices.Clone(f.Enemies) {
			if move.aura != "" && other.num != who {
				f.giveAura(other.num, move.aura, move.stacks)
			}
		}
		f.enemyScript(who, move, 0)
		return
	}
	hurt := f.hurtPlayer(*e, f.damageFrom(*e, move))
	if move.aura != "" && hurt > 0 {
		f.giveAura(You, move.aura, move.stacks)
	}
	if move.Card != "" && hurt > 0 {
		f.slip(move.Card)
	}
	f.enemyScript(who, move, hurt)
	if i := f.enemyNumbered(who); move.Retreat && i >= 0 { // looked up again, because auras can change the list
		f.moveToRow(&f.Enemies[i], GridSize-1)
	}
}

// enemyScript does whatever a move can't say in its fields, unless something has
// already killed the enemy.
func (f *Fight) enemyScript(who Subject, m Move, through int) {
	if i := f.enemyNumbered(who); m.act != nil && i >= 0 {
		m.act(f, f.Enemies[i], through)
	}
}

// moveToRow takes the nearest free square in a row, starting with the enemy's
// own column and preferring the left. If the row is full, it stays put.
func (f *Fight) moveToRow(e *Enemy, row int) {
	best := -1
	for col := range GridSize {
		if f.enemyAt(Square{col, row}) < 0 && (best < 0 || distance(col, e.At.Col) < distance(best, e.At.Col)) {
			best = col
		}
	}
	if best < 0 {
		f.emit(Event{Kind: EnemyWaited, Who: e.num, Name: e.Name()})
		return
	}
	e.At = Square{best, row}
	f.emit(Event{Kind: EnemyMoved, Who: e.num, Name: e.Name(), Target: e.At})
}

func distance(a, b int) int { return max(a-b, b-a) }

// WouldOverexert says whether playing a card now would fill the bar. Items never
// do, because they use your quick action.
func (f *Fight) WouldOverexert(card Card, target Square) bool {
	return !card.Kind().Item() && f.Exertion+f.Cost(card, target) >= BarSize
}

// Cost is how much exertion a card adds when aimed at a square. Each enemy in
// the way adds 1, unless the card is made for reach.
func (f *Fight) Cost(card Card, target Square) int {
	kind := card.Kind()
	cost := kind.Cost
	if !kind.Targeted || kind.Reach || kind.Item() {
		return cost
	}
	for _, e := range f.Enemies {
		if e.At.Col == target.Col && e.At.Row < target.Row {
			cost++
		}
	}
	return cost
}

// PlannedDamage is how hard an enemy will hit when you end your turn, including
// what everyone's auras add.
func (f *Fight) PlannedDamage(e Enemy) int {
	if _, loses := f.losesTurn(e); loses {
		return 0
	}
	return f.damageFrom(e, e.Next())
}

func (f *Fight) damageFrom(e Enemy, m Move) int {
	if m.Damage == 0 {
		return 0
	}
	return m.Damage + f.extra(e.num, DamageDealt) + f.extra(You, DamageTaken)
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
			does = append(does, "others are "+stacks+strings.ToLower(m.aura.Aura().Name))
		}
		if m.text != "" {
			does = append(does, m.text)
		}
		return strings.TrimSuffix(m.Prepares+": "+strings.Join(does, ", "), ": ")
	}
	plan := fmt.Sprintf("hits for %d", f.damageFrom(e, m))
	if m.aura != "" {
		plan += " + " + stacks + m.aura.Aura().Name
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

// settle ends the fight if anything has decided it, and says whether it's over.
func (f *Fight) settle() bool {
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

// The helpers below are the only way cards change the fight. Scripts get to use
// some of them, listed in content.go.

func (f *Fight) gainBlock(n int) {
	f.Block += n
	f.emit(Event{Kind: BlockGained, Amount: n})
	if on := f.applied(f.acting).onBlock; on != nil {
		on(f)
	}
}

func (f *Fight) damage(target Square, n int) {
	i := f.enemyAt(target)
	if i < 0 {
		return // it died earlier in the same card
	}
	e := &f.Enemies[i]
	n += f.bonus + f.extra(e.num, DamageTaken)
	e.Health -= n
	f.emit(Event{Kind: EnemyHurt, Who: e.num, Name: e.Name(), Target: target, Amount: n})
	if e.Health <= 0 {
		f.kill(i)
	} else {
		f.wasHit(e.num)
	}
}

func (f *Fight) damageRow(row, n int) {
	var hit []Square // gathered first, because enemies that die leave the list
	for _, e := range f.Enemies {
		if e.At.Row == row {
			hit = append(hit, e.At)
		}
	}
	for _, at := range hit {
		f.damage(at, n)
	}
}

// push moves an enemy back one row, swapping it with anyone already there.
func (f *Fight) push(from Square) {
	i, to := f.enemyAt(from), Square{from.Col, from.Row + 1}
	if i < 0 || to.Row >= GridSize {
		return
	}
	f.swapInto(i, to)
	f.emit(Event{Kind: EnemyPushed, Who: f.Enemies[i].num, Name: f.Enemies[i].Name(), Target: to})
}

// swapInto moves an enemy, and gives its old square to anyone in the new one.
func (f *Fight) swapInto(i int, to Square) {
	from := f.Enemies[i].At
	if other := f.enemyAt(to); other >= 0 {
		f.Enemies[other].At = from
		f.emit(Event{Kind: EnemyMoved, Who: f.Enemies[other].num, Name: f.Enemies[other].Name(), Target: from})
	}
	f.Enemies[i].At = to
}

func (f *Fight) draw(n int) {
	for range n {
		if len(f.Draw) == 0 {
			if len(f.Discard) == 0 {
				return
			}
			f.Draw, f.Discard = f.Discard, nil
			f.shuffle(f.Draw)
			f.emit(Event{Kind: Reshuffled})
		}
		top := len(f.Draw) - 1
		f.Hand = append(f.Hand, f.Draw[top])
		f.Draw = f.Draw[:top]
		f.knownTop = max(0, f.knownTop-1)
	}
}

// hurtPlayer takes block off first, and returns how much got through.
func (f *Fight) hurtPlayer(by Enemy, n int) int {
	blocked := min(f.Block, n)
	f.Block -= blocked
	f.Health -= n - blocked
	f.emit(Event{Kind: PlayerAttacked, Who: by.num, Name: by.Name(), Amount: n - blocked, Blocked: blocked})
	f.wasHit(You)
	return n - blocked
}

func (f *Fight) enemyAt(s Square) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.At == s })
}

// shuffle sorts by kind first, so the result depends on which cards are in the
// pile and not their order. Otherwise, playing one Slash instead of an identical
// one would change what you draw later.
func (f *Fight) shuffle(pile []Card) {
	slices.SortFunc(pile, func(a, b Card) int { return cmp.Or(cmp.Compare(a.ID, b.ID), a.Num-b.Num) })
	f.rng.Shuffle(len(pile), func(i, j int) { pile[i], pile[j] = pile[j], pile[i] })
}
