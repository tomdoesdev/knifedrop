package sim

import (
	"cmp"
	"errors"
	"slices"
)

// These numbers are all for trying things out.
const (
	DelveHand   = 7                          // cards you draw up to
	ThreatLevel = 20                         // threat between levels. Once you reach one, it can't drop below it
	mostSeen    = FullThreat/ThreatLevel - 1 // threat levels before the Keeper comes
	KeyPieces   = 3                          // fragments that make a key
	forcedDown  = 10                         // threat for leaving a level without the key
	nastyEach   = 2                          // nasty cards for each threat level

	baneChance = 15 // percent, for each place
	boonChance = 10
	dread      = 8 // more banes for each threat level

	keeperPlace = 3 // the middle of the row
	mostWaiting = 4 // monsters you never faced, who fight beside the Keeper
)

// Phase is what you're doing in the row.
type Phase string

const (
	Placing  Phase = "place"
	Walking  Phase = "walk"
	Choosing Phase = "choose"  // a card for the deck
	Resting  Phase = "between" // levels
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

	Fragments int      `json:"fragments"`
	HasKey    bool     `json:"has_key,omitempty"` // you've made this level's
	Gold      int      `json:"gold"`
	Favour    int      `json:"favour,omitempty"`  // how far praying has moved the odds, in percent
	Seen      int      `json:"seen"`              // threat levels you've reached
	Fed       int      `json:"fed,omitempty"`     // how much stronger sacrifices have made the Keeper
	Collars   int      `json:"collars,omitempty"` // and how much weaker
	Pending   []AuraID `json:"pending,omitempty"` // yours, when the next fight starts

	Made   int `json:"made"`
	Rolled int `json:"rolled"`
}

// DelveStart is which dungeon to start in. Everything after ID is for setting up
// exactly what you want, and only works together.
type DelveStart struct {
	ID    string
	Exact bool

	Level     int
	Row       []*DelveCard // a card with no ID is an empty place
	Grounds   []GroundID
	Hand      []*DelveCard
	Belt      []*DelveCard
	Deck      []*DelveCard // the first is drawn first
	Fragments int
}

var (
	ErrNoSuchCard = errors.New("you don't have that card")
	ErrFixed      = errors.New("that card is fixed in place")
	ErrNoPlace    = errors.New("that isn't a place in the row")
	ErrToolAlone  = errors.New("a tool has to go on something it works on, with room for it")
	ErrNotNow     = errors.New("you can't do that now")
	ErrNotGiving  = errors.New("you can only sacrifice good cards of your own, with an empty place to put them in")
	ErrBeltFull   = errors.New("only tools go on your belt, and only in an empty slot")
	ErrRestLater  = errors.New("you can only rest between levels, or with a Camping Kit")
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
	d.Level, d.Round, d.Phase, d.Fragments = cmp.Or(s.Level, 1), 1, Placing, s.Fragments
	d.Row, d.Grounds = make([]*DelveCard, Places), make([]GroundID, Places)
	copy(d.Grounds, s.Grounds)
	add := func(c *DelveCard) *DelveCard {
		made := d.newCard(c.ID, c.Level)
		made.Fixed = c.Fixed
		return made
	}
	for i, c := range s.Row {
		if c != nil {
			d.Row[i] = add(c)
		}
	}
	for i, c := range s.Belt {
		d.Belt[i] = add(c)
		d.Belt[i].Slot = i + 1
	}
	d.Door = slices.ContainsFunc(d.Row, func(c *DelveCard) bool { return c != nil && c.Kind().Kind == KeeperCard })
	for _, c := range s.Hand {
		d.Hand = append(d.Hand, add(c))
	}
	for _, c := range s.Deck {
		d.Deck = append(d.Deck, add(c))
	}
	slices.Reverse(d.Deck)
}

// descend goes down a level. The cards in your hand come too.
func (v *delver) descend() {
	d := v.Delve
	d.Level++
	d.Round, d.Fragments, d.HasKey, d.Favour = 0, 0, false, 0
	v.emit(Event{Kind: WentDown, Amount: d.Level})
	for _, c := range d.Hand {
		if c.Kind().Grows == growsByLevel {
			v.grow(c)
		}
	}
	plan := d.Plan()
	d.Deck = nil
	for _, id := range plan.Levels[d.Level-1].Deck {
		d.Deck = append(d.Deck, d.newCard(id, 1))
	}
	for range d.Seen { // threat follows you down
		d.Deck = append(d.Deck, v.nasty())
	}
	each := len(plan.Pack) / len(plan.Levels)
	n := min(each, len(d.Packed))
	d.Deck = append(d.Deck, d.Packed[:n]...)
	d.Packed = slices.Clone(d.Packed[n:])
	shuffled(v.luck(), d.Deck)
	v.beginRound()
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
	d.Row, d.Grounds, d.Pending = make([]*DelveCard, Places), make([]GroundID, Places), nil
	v.emit(Event{Kind: RoundBegan, Amount: d.Round})

	// The first place is always yours, so there's room to prepare for anything.
	spots := []int{1, 2, 3, 4, 5, 6}
	shuffled(v.luck(), spots)
	level := d.Plan().Levels[d.Level-1]
	n := min(level.Fixed, len(spots))
	for _, at := range spots[:n] {
		d.Row[at] = d.newCard(pickOne(v.luck(), level.Fixtures), 1)
		d.Row[at].Fixed = true
	}
	v.blockWay(spots[n:])
	for i, c := range d.Row {
		if c == nil {
			d.Grounds[i] = v.rollGround()
		}
	}
	for len(d.Hand) < DelveHand && len(d.Deck) > 0 {
		d.Hand = append(d.Hand, d.Deck[len(d.Deck)-1])
		d.Deck = d.Deck[:len(d.Deck)-1]
	}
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
		d.Row[spots[0]], c.Fixed = c, true
		spots = spots[1:]
		v.emit(Event{Kind: WayBlocked, Name: c.Kind().Name})
	}
}

func without(cards []*DelveCard, c *DelveCard) []*DelveCard {
	return slices.DeleteFunc(slices.Clone(cards), func(o *DelveCard) bool { return o == c })
}

// Odds is the chance of a bane or a boon in each place next round, in percent.
// Threat pulls it one way, and praying pulls it back.
func (d *Delve) Odds() (bane, boon int) {
	return max(0, baneChance+dread*d.Seen-d.Favour), min(60, boonChance+d.Favour)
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

// endRound gives you what's in the row, and then charges you for what you're
// holding. A level is over once you use the key, or there's nothing left in it.
func (v *delver) endRound(unlocked bool) {
	d := v.Delve
	row := d.Row
	if unlocked {
		row = row[:d.At]
	}
	held := d.Holding() // before you pick up anything new
	v.emit(Event{Kind: RoundOver, Amount: len(d.Hand)})
	v.gather(row)
	d.Row, d.Grounds, d.Pending = make([]*DelveCard, Places), make([]GroundID, Places), nil
	v.addThreat(held)
	for _, c := range d.Hand {
		if c.Kind().Grows == growsByRound {
			v.grow(c)
		}
	}
	switch {
	case v.settle():
	case unlocked:
		v.leaveLevel()
	case d.anyLeft():
		v.beginRound()
	case v.wayDown():
		v.leaveLevel()
	}
}

// anyLeft says whether there's more of the level to draw. Tools go round and
// round, so they don't count.
func (d *Delve) anyLeft() bool {
	return slices.ContainsFunc(d.Deck, func(c *DelveCard) bool { return c.Kind().Kind != Tool })
}

// wayDown uses the key you're holding. Without one, you force your way, and it
// returns false if that stops you.
func (v *delver) wayDown() bool {
	d := v.Delve
	if i := slices.IndexFunc(d.Hand, func(c *DelveCard) bool { return c.ID == keyCard }); i >= 0 {
		d.Hand = without(d.Hand, d.Hand[i])
		return true
	}
	v.emit(Event{Kind: ForcedDown})
	v.addThreat(forcedDown)
	return !v.settle()
}

// leaveLevel is time to rest, or to meet the Keeper after the last one.
func (v *delver) leaveLevel() {
	d := v.Delve
	if d.Level == len(d.Plan().Levels) {
		v.meetKeeper()
		return
	}
	d.Phase = Resting
	v.emit(Event{Kind: LevelDone, Amount: d.Level})
}

// stopToRest clears one Strain, and adds some threat. Eat something while you're
// at it, and you'll be Well Rested in the fights to come.
func (v *delver) stopToRest(food CardID) {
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
// the round.
func HoldCost(c *DelveCard) int {
	if !c.Kind().Bad() {
		return 1
	}
	return 2 * c.Level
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
		v.emit(Event{Kind: ThreatRose, Amount: d.Seen})
	}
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
	keeper := d.newCard(d.Plan().Keeper, TopLevel)
	keeper.Fixed = true
	d.Door, d.Phase, d.At, d.Offer, d.Pending = true, Placing, -1, nil, nil
	d.Row, d.Grounds = make([]*DelveCard, Places), make([]GroundID, Places)
	d.Row[keeperPlace] = keeper
	d.Hand = slices.DeleteFunc(slices.Clone(d.Hand), func(c *DelveCard) bool { return c.ID == keyCard })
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
