package sim

import (
	"cmp"
	"errors"
	"slices"
)

// These numbers are all for trying things out.
const (
	ThreatLevel = 20                         // threat between levels. Once you reach one, it can't drop below it
	mostSeen    = FullThreat/ThreatLevel - 1 // threat levels before the Keeper comes
	nastyEach   = 2                          // nasty cards for each threat level
	mostDealt   = 3                          // the biggest group of monsters, before threat adds to it

	baneChance = 15 // percent, for each place
	boonChance = 10
	dread      = 8 // more banes for each threat level

	mostWaiting = 4 // monsters you never faced, who fight beside the Keeper
)

// Phase is what you're doing in the row.
type Phase string

const (
	Placing  Phase = "place"
	Walking  Phase = "walk"
	Choosing Phase = "choose" // a card for the deck
	Routing  Phase = "map"    // choosing a path
)

// Delve is where you are in a dungeon made of cards. It's all plain data. Threat
// belongs to you, so noise in a fight counts too.
type Delve struct {
	ID    string `json:"id"`
	Level int    `json:"level"` // from 1
	Round int    `json:"round"`
	Phase Phase  `json:"phase"`
	At    int    `json:"at"`             // which place you've reached, or -1
	Door  bool   `json:"door,omitempty"` // the Keeper's in the row, so this is the last round

	Row     []*DelveCard `json:"row"` // nothing where a place is empty
	Grounds []GroundID   `json:"grounds"`
	Hand    []*DelveCard `json:"hand"`
	Belt    []*DelveCard `json:"belt"`
	Deck    []*DelveCard `json:"deck"`   // the next to draw is last
	Packed  []*DelveCard `json:"packed"` // yours, for the levels to come
	Offer   []*DelveCard `json:"offer,omitempty"`

	Tired     bool      `json:"tired,omitempty"`     // no gap crossed since the last fight
	Victories []Victory `json:"victories,omitempty"` // fights won in this row

	Travel // where you are on this level's map

	Gold    int      `json:"gold"`
	Favour  int      `json:"favour,omitempty"`  // how far praying has moved the odds, in percent
	Seen    int      `json:"seen"`              // threat levels you've reached
	Alert   int      `json:"alert,omitempty"`   // how many you'd reached as this round began, which is what monsters go by
	Fed     int      `json:"fed,omitempty"`     // how much stronger sacrifices have made the Keeper
	Collars int      `json:"collars,omitempty"` // and how much weaker
	Pending []AuraID `json:"pending,omitempty"` // yours, when the next fight starts

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart is which dungeon to start in. Everything after ID is for setting up
// exactly what you want, and only works together.
type DelveStart struct {
	ID    string
	Exact bool

	Level   int
	Row     []*DelveCard // a card with no ID is an empty place
	Grounds []GroundID
	Hand    []*DelveCard
	Belt    []*DelveCard
	Deck    []*DelveCard // the first is drawn first
	Path    []Along
}

// Along is one stop on the way to the stairs, and how many rounds it takes to reach.
type Along struct {
	Stop   StopID
	Rounds int
}

var (
	ErrNoSuchCard    = errors.New("you don't have that card")
	ErrFixed         = errors.New("that card is fixed in place")
	ErrLeftOut       = errors.New("you can't leave out a monster the dungeon put here, so find a place for it")
	ErrNoPlace       = errors.New("that isn't a place in the row")
	ErrToolAlone     = errors.New("a tool has to go on something it works on, with room for it")
	ErrNotNow        = errors.New("you can't do that now")
	ErrNotGiving     = errors.New("you can only sacrifice good cards of your own, with an empty place to put them in")
	ErrBeltFull      = errors.New("only tools go on your belt, and only in an empty slot")
	ErrHandFull      = errors.New("you can't carry any more tools")
	ErrRestLater     = errors.New("you can only rest at a camp on the map, or with a Camping Kit")
	ErrNoPath        = errors.New("there's no path there from here")
	ErrNothingToOpen = errors.New("there's nothing to open here")
)

func (d *Delve) clone() *Delve {
	if d == nil {
		return nil
	}
	c := *d
	for _, cards := range []*[]*DelveCard{&c.Row, &c.Hand, &c.Belt, &c.Deck, &c.Packed, &c.Offer} {
		*cards = cloneCards(*cards)
	}
	c.Grounds, c.Pending = slices.Clone(d.Grounds), slices.Clone(d.Pending)
	c.Victories = slices.Clone(d.Victories)
	c.Stops = slices.Clone(d.Stops) // nothing ever changes a path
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

func newDelve(id string, threat, slots int) *Delve {
	return &Delve{ID: id, At: -1, Belt: make([]*DelveCard, slots), Seen: min(mostSeen, threat/ThreatLevel)}
}

// enter starts at the top of the dungeon, or wherever you've been set down.
func (v *delver) enter(s DelveStart) {
	d := v.Delve
	plan := d.Plan()
	if s.Exact {
		d.setOut(s)
		return
	}
	for _, id := range plan.Pack {
		d.Packed = append(d.Packed, d.newCard(id, 1))
	}
	shuffled(v.luck(), d.Packed)
	for i, id := range v.Adventurer.Kind().Belt {
		d.Belt[i] = d.newCard(id, 1)
		d.Belt[i].Slot = i + 1
	}
	v.descend()
}

// setOut starts in the middle of a round.
func (d *Delve) setOut(s DelveStart) {
	d.Level, d.Round, d.Phase = cmp.Or(s.Level, 1), 1, Placing
	d.line(s.Path)
	d.clearBoard()
	copy(d.Grounds, s.Grounds)
	add := func(c *DelveCard) *DelveCard {
		made := d.newCard(c.ID, c.Level)
		made.Fixed, made.Forced, made.Size = c.Fixed, c.Forced, c.Size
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
		}
	}
	copy(d.Belt, addAll(s.Belt))
	for i := range s.Belt {
		d.Belt[i].Slot = i + 1
	}
	d.Door = slices.ContainsFunc(d.Row, func(c *DelveCard) bool { return c != nil && c.Kind().Kind == KeeperCard })
	d.Hand, d.Deck = addAll(s.Hand), addAll(s.Deck)
	slices.Reverse(d.Deck)
}

// descend goes down a level. The cards in your hand come too.
func (v *delver) descend() {
	d := v.Delve
	d.Level++
	d.Round, d.Favour, d.Phase, d.At = 0, 0, Routing, -1
	d.clearBoard()
	v.emit(Event{Kind: WentDown, Amount: d.Level})
	for _, c := range d.Hand {
		if c.Kind().Grows == growsByLevel {
			v.grow(c)
		}
	}
	d.Deck = nil
	d.addDungeonCards()
	for range d.Seen { // threat follows you down
		d.Deck = append(d.Deck, v.nasty())
	}
	d.unpack()
	shuffled(v.luck(), d.Deck)
	v.drawMap()
}

func (v *delver) nasty() *DelveCard {
	return v.Delve.newCard(pickOne(v.luck(), v.Delve.Plan().Nasty), 1)
}

func (v *delver) grow(c *DelveCard) {
	if c.Level < TopLevel {
		c.Level++
		v.emit(Event{Kind: CardGrew, Name: c.Kind().Name, Amount: c.Level})
	}
}

// beginRound sets out what's fixed, and draws you a hand.
func (v *delver) beginRound() {
	d := v.Delve
	d.Round++
	d.Phase, d.At = Placing, -1
	d.clearBoard()
	d.Pending = nil
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})
	d.Alert = d.Seen
	for _, c := range d.Hand {
		v.rouse(c)
	}

	// The first place is always yours, so there's room to prepare for anything.
	var spots []int
	last := len(d.Row) - 1
	for i := 1; i < last; i++ {
		spots = append(spots, i)
	}
	if d.guarded() {
		v.fix(last, d.newCard(d.Heading().Guard, guardLevel(d.Level)))
	} else {
		spots = append(spots, last)
	}
	shuffled(v.luck(), spots)
	level := d.Plan().Levels[d.Level-1]
	n := min(d.fixedCards(), len(spots))
	for _, at := range spots[:n] {
		v.fix(at, d.newCard(pickOne(v.luck(), level.Fixtures), 1))
	}
	v.blockWay(spots[n:])
	v.bring(level.Added - oneIf(d.guarded())) // a guard is one of them
	if !d.Plan().BuildFights {
		v.fillGrounds()
	}
	v.drawHand()
}

// fillGrounds rolls only for places left open by the dungeon.
func (v *delver) fillGrounds() {
	for i, c := range v.Delve.Row {
		if c == nil {
			v.Delve.Grounds[i] = v.rollGround()
		}
	}
}

func (v *delver) fix(at int, c *DelveCard) {
	v.rouse(c)
	v.Delve.Row[at], c.Fixed = c, true
}

// blockWay puts every obstacle you've held until it can't grow any more in the
// row, while there are spots for them.
func (v *delver) blockWay(spots []int) {
	d := v.Delve
	for _, c := range slices.Clone(d.Hand) {
		if len(spots) == 0 || c.Kind().Kind != Obstacle || c.Level < TopLevel {
			continue
		}
		d.Hand = without(d.Hand, c)
		v.fix(spots[0], c)
		spots = spots[1:]
		v.emit(Event{Kind: WayBlocked, Name: c.Kind().Name})
	}
}

func without(cards []*DelveCard, c *DelveCard) []*DelveCard {
	return slices.DeleteFunc(slices.Clone(cards), func(o *DelveCard) bool { return o == c })
}

// Odds is the chance of a bane or a boon in each place next round, in percent.
// Threat pulls it one way, and praying pulls it back. Where you're going can do
// either.
func (d *Delve) Odds() (bane, boon int) {
	if d.Plan().BuildFights {
		return 0, 0
	}
	to := d.Heading()
	return max(0, baneChance+dread*d.Seen+to.Banes-d.Favour), min(60, boonChance+to.Boons+d.Favour)
}

func (v *delver) rollGround() GroundID {
	bane, boon := v.Delve.Odds()
	luck := v.luck()
	want := ""
	switch roll := luck.IntN(100); {
	case roll < bane:
		want = Bane
	case roll < bane+boon:
		want = Boon
	default:
		return ""
	}
	var all []GroundID
	for id, g := range loaded.grounds {
		if g.Kind == want {
			all = append(all, id)
		}
	}
	slices.Sort(all) // a map has no order
	return pickOne(luck, all)
}

// endRound gives you what's in the row, along with a memory, and then charges you for
// what you're holding. Then you're a round closer to where you're going.
func (v *delver) endRound() {
	d := v.Delve
	held := d.Holding() // before you pick up anything new
	v.emit(Event{Kind: RoundOver, Amount: len(d.Hand)})
	v.gather()
	v.returnTerrain()
	d.Victories, d.Tired = nil, false
	v.recallSome(1)
	v.findKeepsake(keepsakeChance)
	d.clearBoard()
	d.Pending = nil
	v.addThreat(held)
	for _, c := range d.Hand {
		if c.Kind().Grows == growsByRound {
			v.grow(c)
		}
	}
	if v.settle() {
		return
	}
	if d.Left--; d.Left > 0 {
		v.beginRound()
		return
	}
	v.arrive()
}

// stopToRest clears one Strain, and adds some threat. Eat something while you're
// at it, and you'll be Well Rested in the fights to come.
func (v *delver) stopToRest(food CardID) {
	v.Delve.Used = true
	v.emit(Event{Kind: Rested})
	for _, id := range v.rest() {
		v.emit(Event{Kind: AuraEnded, Text: id.Kind().Name})
	}
	if i := indexOf(v.Added, Strain); i >= 0 {
		takeOut(&v.Added, i)
		v.emit(Event{Kind: StrainRested, Amount: v.strains()})
	}
	if food != "" {
		takeOut(&v.Baggage, indexOf(v.Baggage, food))
		n := food.Kind().Rested
		for range n {
			v.Added = append(v.Added, v.newCard(WellRested))
		}
		v.emit(Event{Kind: Ate, Name: WellRested.Kind().Name, Amount: n})
	}
	v.addThreat(RestThreat)
	v.settle()
}

// HoldCost is the threat a card adds if you're still holding it at the end of
// the round. You don't pay for levels that threat gave it, or being noticed would get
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

// addThreat changes your threat, which can't drop below a level you've
// reached.
func (v *delver) addThreat(n int) {
	was := v.Threat
	v.Threat = max(min(was, v.Delve.Seen*ThreatLevel), min(FullThreat, was+n))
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
		for range nastyEach {
			d.Deck = append(d.Deck, v.nasty())
		}
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen, Text: Rouses(d.Seen)})
	}
}

// What threat does to monsters, which takes turns between the two.
func leastLevel(seen int) int { return 1 + (seen+1)/2 }

func crowding(seen int) int { return seen / 2 }

// rouse decides how big a group of monsters is, the first time you see it, and then
// makes it as bad as threat says it should be by now. It never does that twice.
func (v *delver) rouse(c *DelveCard) {
	if c.Kind().Kind != Monsters {
		return
	}
	if c.Size == 0 {
		c.Size = 1 + v.luck().IntN(mostDealt)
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
	if v.Delve.Door || v.Threat < FullThreat {
		return false
	}
	v.meetKeeper()
	return true
}

// meetKeeper puts the Keeper in the row. You can still set out what you're
// holding around them.
func (v *delver) meetKeeper() {
	d := v.Delve
	left := d.leavePassed()
	d.takeBackAhead()
	d.dropForced()
	keeper := d.newCard(d.Plan().Keeper, TopLevel)
	keeper.Fixed = true
	d.Door, d.Phase, d.At, d.Offer, d.Pending = true, Placing, -1, nil, nil
	d.clearBoard()
	d.Victories, d.Tired = nil, false
	d.Row[d.board().keeperPlace()] = keeper
	v.bring(d.Plan().Levels[d.Level-1].Added - 1) // he's one of them
	d.To, d.Left = 0, 0
	v.emit(Event{Kind: KeeperMet, Name: keeper.Kind().Name})
	if left > 0 {
		v.emit(Event{Kind: TreasureLeft, Amount: left})
	}
}

// leavePassed takes your tools back from every place you've reached, and counts
// the treasure you're leaving there.
func (d *Delve) leavePassed() (left int) {
	for _, c := range d.Row[:min(d.At+1, len(d.Row))] {
		if c == nil {
			continue
		}
		if c.Kind().Kind == Treasure && !c.Given {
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
