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
	mostDealt   = 3                          // the biggest group of monsters, before threat adds to it
	mostWaiting = 4                          // monsters you never faced, who fight beside the Keeper
)

// Phase is what you're doing in the board.
type Phase string

const (
	Placing  Phase = "place"
	Walking  Phase = "walk"
	Choosing Phase = "choose" // a card from an unknown memory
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
	Door  bool   `json:"door,omitempty"` // the Keeper's in the board, so this is the last round

	Row    []*DelveCard `json:"row"` // every place on the board, in the order you walk them. It's nothing where one is empty
	Hand   []*DelveCard `json:"hand"`
	Belt   []*DelveCard `json:"belt"`
	Deck   []*DelveCard `json:"deck"`   // the next to draw is last
	Packed []*DelveCard `json:"packed"` // yours, for the levels to come
	Found  []Found      `json:"found,omitempty"`

	Tired     bool      `json:"tired,omitempty"`     // no gap crossed since the last fight
	Rested    bool      `json:"rested,omitempty"`    // the last thing you crossed was a gap
	Victories []Victory `json:"victories,omitempty"` // fights won in this board

	Travel // where you are on this level's map

	Gold    int `json:"gold"`
	Owed    int `json:"owed,omitempty"`    // threat for what you were holding as the round ended
	Seen    int `json:"seen"`              // threat levels you've reached
	Alert   int `json:"alert,omitempty"`   // how many you'd reached as this round began, which is what monsters go by
	Fed     int `json:"fed,omitempty"`     // how much stronger sacrifices have made the Keeper
	Collars int `json:"collars,omitempty"` // and how much weaker

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart is which dungeon to start in. Everything after ID is for setting up
// exactly what you want, and only works together.
type DelveStart struct {
	ID    string
	Exact bool

	Level int
	Row   []*DelveCard // nothing where a place is empty
	Hand  []*DelveCard
	Belt  []*DelveCard
	Deck  []*DelveCard // the first is drawn first
	Path  []Along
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
	ErrNoPlace       = errors.New("that isn't a place on the board")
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
	for _, cards := range []*[]*DelveCard{&c.Row, &c.Hand, &c.Belt, &c.Deck, &c.Packed} {
		*cards = cloneCards(*cards)
	}
	c.Victories, c.Found = slices.Clone(d.Victories), slices.Clone(d.Found)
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
	d.Round, d.Phase, d.At = 0, Routing, -1
	d.clearBoard()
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
	d.unpack()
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
	d := v.Delve
	d.Round++
	d.Phase, d.At = Placing, -1
	d.clearBoard()
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})
	d.Alert = d.Seen
	for _, c := range d.Hand {
		v.rouse(c)
	}
	if d.guarded() {
		v.fix(len(d.Row)-1, d.newCard(d.Heading().Guard, guardLevel(d.Level)))
	}
	d.Plan().onRound(v)
	v.drawHand()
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
	v.Delve.Owed = v.Delve.Holding() // before you pick up anything new
	v.gather()
	v.returnTerrain()
	v.lookInside()
}

// finishRound charges you for what you were holding. Then you're a round closer to where
// you're going.
func (v *delver) finishRound() {
	d := v.Delve
	d.Victories, d.Tired, d.Rested = nil, false, false
	v.findKeepsake(keepsakeChance)
	d.clearBoard()
	held := d.Owed
	d.Owed = 0
	v.addThreat(held)
	for _, c := range d.Hand {
		v.happen(c.Kind().onHeld, c.Level, passing{from: c.Kind().Name, card: c})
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
	for _, id := range v.forget(atRest) {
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
		d.Plan().onNotice(v)
		shuffled(v.luck(), d.Deck)
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen, Text: Rouses(d.Seen)})
	}
}

// What threat does to monsters, which takes turns between the two. The first level does
// neither, because that's when new ones start turning up.
func leastLevel(seen int) int { return 1 + seen/2 }

func crowding(seen int) int { return max(0, seen-1) / 2 }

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

// meetKeeper puts the Keeper in the board. You can still set out what you're
// holding around them.
func (v *delver) meetKeeper() {
	d := v.Delve
	left := d.leavePassed()
	d.takeBackAhead()
	d.dropForced()
	keeper := d.newCard(d.Plan().Keeper, TopLevel)
	keeper.Fixed = true
	d.Door, d.Phase, d.At = true, Placing, -1
	d.clearBoard()
	d.Victories, d.Tired, d.Rested = nil, false, false
	d.Row[len(d.Row)-1] = keeper
	d.Plan().onRound(v)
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
