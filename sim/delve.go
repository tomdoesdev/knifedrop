package sim

import (
	"cmp"
	"errors"
	"slices"
)

// These numbers are all for trying things out.
const (
	ThreatLevel = 20                         // threat between levels
	mostSeen    = FullThreat/ThreatLevel - 1 // threat levels before the Keeper comes
	mostDealt   = 2                          // the biggest group of monsters, before threat adds to it
	mostWaiting = 4                          // monsters you never faced, who fight beside the Keeper
)

// Phase is what you're doing in the board.
type Phase string

const (
	Placing  Phase = "place"
	Walking  Phase = "walk"
	Choosing Phase = "choose" // a reward card
	Routing  Phase = "map"    // choosing a path
)

// Delve is where you are in a dungeon made of cards. It's all plain data. Threat
// belongs to you, so noise in a fight counts too.
type Delve struct {
	Stair *Stair `json:"stair,omitempty"`
	ID    string `json:"id"`
	Level int    `json:"level"` // from 1
	Round int    `json:"round"`
	Phase Phase  `json:"phase"`
	At    int    `json:"at"`             // which place you've reached, or -1
	Door  bool   `json:"door,omitempty"` // the Keeper's in the board, so this is the last round

	Row    []*DelveCard `json:"row"` // every place on the board, in the order you walk them. It's nothing where one is empty
	Hand   []*DelveCard `json:"hand"`
	Deck   []*DelveCard `json:"deck"`             // the next to draw is last
	Start  *Layout      `json:"start,omitempty"`  // where everything was before you moved it, until you set off
	Resume Phase        `json:"resume,omitempty"` // after loot found while walking or at a map stop
	Found  []Found      `json:"found,omitempty"`

	Tired     bool      `json:"tired,omitempty"`     // no gap crossed since the last fight
	Rested    bool      `json:"rested,omitempty"`    // the last thing you crossed was a gap
	Victories []Victory `json:"victories,omitempty"` // fights won in this board
	Reminded  bool      `json:"reminded,omitempty"`  // you've found something to spend since you were last asked about it
	Paused    bool      `json:"paused,omitempty"`    // you've stopped just before a fight, in case you want to spend it

	Travel // where you are on this level's map

	Following []EnemyID    `json:"following,omitempty"` // who you've let loose, and will be in your next fight
	Kept      []*DelveCard `json:"kept,omitempty"`      // cards you gave away, which come back next round

	Asks []Ask `json:"asks,omitempty"` // what each floor is asking for, or nothing if they aren't

	Owed    int `json:"owed,omitempty"`    // threat for what you were holding as you set off
	Seen    int `json:"seen"`              // threat levels you've reached
	Alert   int `json:"alert,omitempty"`   // how many you'd reached as this round began, which is what monsters go by
	Collars int `json:"collars,omitempty"` // how much weaker you've made the Keeper

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart is which dungeon to start in. Everything after ID is for setting up
// exactly what you want, and only works together.
type DelveStart struct {
	Shape Board
	Links [][]int
	ID    string
	Exact bool

	Level int
	Row   []*DelveCard // nothing where a place is empty
	Hand  []*DelveCard
	Deck  []*DelveCard // the first is drawn first
	Path  []StopID     // every stop on the way to the stairs
	Asks  []Ask        // what each floor asks for, or nothing
}

var (
	ErrNoSuchCard    = errors.New("you don't have that card")
	ErrFixed         = errors.New("that card is fixed in place")
	ErrLeftOut       = errors.New("you can't leave out a monster the dungeon put here, so find a place for it")
	ErrOtherFloor    = errors.New("a monster the dungeon put here has to stay on its floor")
	ErrNoPlace       = errors.New("that isn't a place on the board")
	ErrNotNow        = errors.New("you can't do that now")
	ErrRestLater     = errors.New("you can only rest at a camp on the map,")
	ErrPrepareLater  = errors.New("you can only prepare your equipment at a camp on the map")
	ErrNoPath        = errors.New("there's no path there from here")
	ErrNothingToOpen = errors.New("there's nothing to open here")
)

func (d *Delve) clone() *Delve {
	if d == nil {
		return nil
	}
	c := *d
	c.Stair = d.Stair.clone()
	for _, cards := range []*[]*DelveCard{&c.Row, &c.Hand, &c.Deck, &c.Kept} {
		*cards = cloneCards(*cards)
	}
	c.Victories, c.Found = slices.Clone(d.Victories), slices.Clone(d.Found)
	for i := range c.Found {
		c.Found[i].Cards = slices.Clone(d.Found[i].Cards)
	}
	c.Stops = slices.Clone(d.Stops) // nothing ever changes a path
	c.Start = d.Start.clone()
	c.Asks, c.Following = slices.Clone(d.Asks), slices.Clone(d.Following)
	return &c
}

// Plan is what this dungeon is made of.
func (d *Delve) Plan() DelvePlan {
	p, _ := FindDelve(d.ID)
	return p
}

func (d *Delve) newCard(id DelveCardID, level int) *DelveCard {
	d.Made++
	return &DelveCard{ID: id, Num: d.Made, Level: max(1, level)}
}

func newDelve(id string, threat int) *Delve {
	return &Delve{ID: id, At: -1, Seen: min(mostSeen, threat/ThreatLevel)}
}

// enter starts at the top of the dungeon, or wherever you've been set down.
func (v *delver) enter(s DelveStart) {
	d := v.Delve
	if !s.Exact || len(s.Links) > 0 || s.Shape != (Board{}) {
		v.enterStair(s)
		return
	}
	d.setOut(s)
}

// setOut starts in the middle of a round.
func (d *Delve) setOut(s DelveStart) {
	d.Level, d.Round, d.Phase = cmp.Or(s.Level, 1), 1, Placing
	d.line(s.Path)
	d.clearBoard()
	add := func(c *DelveCard) *DelveCard {
		made := d.newCard(c.ID, c.Level)
		made.Fixed, made.Forced, made.Size, made.Band = c.Fixed, c.Forced, c.Size, c.Band
		return made
	}
	addAll := func(cards []*DelveCard) []*DelveCard {
		var all []*DelveCard
		for _, c := range cards {
			all = append(all, add(c))
		}
		return all
	}
	for i, c := range s.Row {
		if c != nil {
			d.Row[i] = add(c)
			d.Row[i].settleOn(board.floorOf(i) + 1)
		}
	}
	d.Door = slices.ContainsFunc(d.Row, func(c *DelveCard) bool { return c != nil && c.Kind().Kind == KeeperCard })
	d.Hand, d.Deck = addAll(s.Hand), addAll(s.Deck)
	slices.Reverse(d.Deck)
	d.Asks = slices.Clone(s.Asks)
	d.remember()
}

// settleOn keeps a card on a floor, counting from 1, if the dungeon put it there.
func (c *DelveCard) settleOn(floor int) {
	if c.Forced {
		c.Floor = floor
	}
}

// descend goes down a level. The cards in your hand come too.
func (v *delver) descend() {
	d := v.Delve
	d.Level++
	d.Round, d.Phase, d.At = 0, Routing, -1
	if d.Stair == nil {
		d.clearBoard()
	} else {
		d.Row = nil
	}
	v.emit(Event{Kind: WentDown, Amount: d.Level})
	for _, id := range v.forget(atLevelEnd) {
		v.emit(Event{Kind: AuraEnded, Text: id.Kind().Name})
	}
	for _, c := range d.Hand {
		v.happen(c.Kind().onDescend, c.Level, passing{from: c.Kind().Name, card: c})
	}
	d.Deck = nil
	d.addDungeonCards()
	for range d.Seen { // threat follows you down
		d.Plan().onNotice(v)
	}
	shuffled(v.luck(), d.Deck)
	v.drawMap()
}

func (v *delver) grow(c *DelveCard) {
	if c.Level < TopLevel {
		c.Level++
		v.emit(Event{Kind: CardGrew, Name: c.Kind().Name, Amount: c.Level})
	}
}

// beginRound sets out what's already there, and draws you a hand.
func (v *delver) beginRound() {
	if v.Delve.Stair != nil {
		v.dealStair()
		return
	}
	d := v.Delve
	d.Round++
	d.Phase, d.At = Placing, -1
	d.clearBoard()
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})
	d.Alert = d.Seen
	v.comeBack()
	for _, c := range d.Hand {
		v.rouse(c)
	}
	if d.guarded() {
		v.fix(len(d.Row)-1, d.newCard(d.Heading().Guard, guardLevel(d.Level)))
	}
	d.Plan().onRound(v)
	v.drawHand()
	v.ask()
	d.remember()
}

func (v *delver) fix(at int, c *DelveCard) {
	v.rouse(c)
	v.Delve.Row[at], c.Fixed = c, true
}

// guards is how many monsters are fixed in place: whoever's guarding a stop, or the Keeper.
func (d *Delve) guards() int {
	return countWhere(d.Row, func(c *DelveCard) bool { return c != nil && c.Fixed })
}

func without(cards []*DelveCard, c *DelveCard) []*DelveCard {
	return slices.DeleteFunc(slices.Clone(cards), func(o *DelveCard) bool { return o == c })
}

// endRound gives you what's on the board. If that's an unknown memory, you look inside
// before anything else happens.
func (v *delver) endRound() {
	v.emit(Event{Kind: RoundOver, Amount: len(v.Delve.Hand)})
	v.collect()
	v.handOver()
	v.returnTerrain()
	v.lookInside()
}

// finishRound charges you for what you were holding. Then you're where you were going.
func (v *delver) finishRound() {
	d := v.Delve
	d.Victories, d.Tired, d.Rested, d.Asks = nil, false, false, nil
	v.findKeepsake(keepsakeChance)
	d.clearBoard()
	v.payOwed()
	for _, c := range d.Hand {
		v.happen(c.Kind().onHeld, c.Level, passing{from: c.Kind().Name, card: c})
	}
	if v.settle() {
		return
	}
	v.arrive()
}

// payOwed adds the threat for what you were holding as you set off.
func (v *delver) payOwed() {
	owed := v.Delve.Owed
	v.Delve.Owed = 0
	v.addThreat(owed)
}

// stopToRest clears one Strain, and adds some threat. The first time at each camp, you also
// get something to use in the fights to come.
func (v *delver) stopToRest() {
	v.emit(Event{Kind: Rested})
	for _, id := range v.forget(atRest) {
		v.emit(Event{Kind: AuraEnded, Text: id.Kind().Name})
	}
	if i := indexOf(v.Added, Strain); i >= 0 {
		takeOut(&v.Added, i)
		v.emit(Event{Kind: StrainRested, Amount: v.strains()})
	}
	if !v.Delve.Used {
		v.Added = append(v.Added, v.newCard(WellRested))
		v.emit(Event{Kind: SleptWell, Name: WellRested.Kind().Name})
	}
	v.Delve.Used = true
	v.addThreat(CampThreat)
	v.settle()
}

// prepareGear is what you can do at a camp instead of resting. You keep the slot for the run.
func (v *delver) prepareGear() {
	v.Slots++
	v.Delve.Prepared = true
	v.emit(Event{Kind: SlotGained, Amount: v.Slots})
	v.addThreat(CampThreat)
	v.settle()
}

// HoldCost is the threat a card adds if you're still holding it as you set off. It's added
// at the end of the round, and anything you find on the way is free. You don't pay for levels that threat gave it, or being noticed would get
// you noticed.
func HoldCost(c *DelveCard) int {
	if c.Forced { // you have to put it back before you walk
		return 0
	}
	if !c.Kind().Bad() {
		return 1
	}
	return 2 * (c.Level - c.Free)
}

func (d *Delve) Holding() int {
	n := 0
	for _, c := range d.Hand {
		n += HoldCost(c)
	}
	return n
}

// addThreat is the only thing that changes your threat, and it only ever goes up.
func (v *delver) addThreat(n int) {
	was := v.Threat
	v.Threat = min(FullThreat, was+n)
	if v.Threat != was {
		v.emit(Event{Kind: ThreatChanged, Amount: v.Threat - was, Blocked: v.Threat})
	}
	v.heedThreat()
}

// heedThreat shuffles in the Keeper's cards for each new level of threat, once.
func (v *delver) heedThreat() {
	d := v.Delve
	v.Threat = min(v.Threat, FullThreat)
	for d.Seen < mostSeen && v.Threat >= (d.Seen+1)*ThreatLevel {
		d.Seen++
		d.Plan().onNotice(v)
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen, Text: Rouses(d.Seen)})
	}
}

// What threat does to monsters, which takes turns between the two. The first level does
// neither, because that's when new ones start turning up.
func leastLevel(seen int) int { return 1 + seen/2 }

func crowding(seen int) int { return max(0, seen-1) / 2 }

// rouse decides who's in a group of monsters, and how many of them, the first time you see it, and then
// makes it as bad as threat says it should be by now. It never does that twice.
func (v *delver) rouse(c *DelveCard) {
	if c.Kind().Kind != Monsters {
		return
	}
	if c.Size == 0 {
		luck := v.luck()
		c.Size = 1 + luck.IntN(mostDealt)
		c.Band = pickOne(luck, c.Kind().Bands)
	}
	alert := v.Delve.Alert
	c.Size = min(TopSize, c.Size+crowding(alert)-crowding(c.Roused))
	if more := leastLevel(alert) - c.Level; more > 0 {
		c.Level += more
		c.Free += more
	}
	c.Roused = alert
}

// settle checks for the Keeper, who interrupts everything once threat is full.
func (v *delver) settle() bool {
	if v.outcome != Ongoing {
		return true
	}
	if v.Delve.Door || v.Threat < FullThreat || v.Delve.Phase == Choosing {
		return false
	}
	v.meetKeeper()
	return true
}

// meetKeeper puts the Keeper in the board. You can still set out what you're
// holding around them.
func (v *delver) meetKeeper() {
	if v.Delve.Stair != nil {
		v.stairKeeper()
		return
	}
	d := v.Delve
	left := d.leavePassed()
	d.takeBackAhead()
	d.dropForced()
	v.comeBack()
	keeper := d.newCard(d.Plan().Keeper, TopLevel)
	keeper.Fixed = true
	d.Door, d.Phase, d.At = true, Placing, -1
	d.clearBoard()
	d.Victories, d.Tired, d.Rested = nil, false, false
	d.Row[len(d.Row)-1] = keeper
	d.Plan().onRound(v)
	v.ask()
	d.remember()
	d.To = 0
	v.emit(Event{Kind: KeeperMet, Name: keeper.Kind().Name})
	if left > 0 {
		v.emit(Event{Kind: TreasureLeft, Amount: left})
	}
}

// leavePassed takes your cards back from every place you've reached, and counts
// the treasure you're leaving there.
func (d *Delve) leavePassed() (left int) {
	for _, c := range d.Row[:min(d.At+1, len(d.Row))] {
		if c == nil {
			continue
		}
		if c.Kind().Kind == Treasure {
			left++
		}
		d.strip(c)
	}
	return left
}

// takeBackAhead takes back whatever is yours in the places you haven't reached.
func (d *Delve) takeBackAhead() {
	for _, c := range d.Row[min(d.At+1, len(d.Row)):] {
		switch {
		case c == nil:
		case c.Fixed:
			d.strip(c)
		default:
			d.toHand(c)
		}
	}
}
