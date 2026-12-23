package sim

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	restNoise   = 3
	FightNoise  = 3
	HuntAt      = 100 // the attention that ends the run
	ExhaustedAt = 5   // how many Strains turn into Exhaustion
	LevelSize   = 25  // each level brings an extra enemy to the next fight
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrNoFood     = errors.New("you don't have that to eat")
	ErrNotFood    = errors.New("you can't eat that")
	ErrFullHealth = errors.New("you can't heal any further")
	ErrNotTired   = errors.New("you don't need to rest")
	ErrNoIdol     = errors.New("there's no idol here")
)

// Run is several fights, with a chance to rest between them. They're either in a
// row, or waiting for you in a dungeon.
type Run struct {
	*Person // you, shared with the fight

	Dungeon *Dungeon // nil if the fights are in a row
	Delve   *Delve   // instead of a Dungeon, if it's made of cards
	ahead   *Ahead   // only for the copy that finds out what's ahead

	Number  int // which fight you're on, or were last in, from 1
	Fight   *Fight
	Outcome Outcome

	IdolHere bool // you can pick it up before the next fight
	Ambush   int  // extra enemies in this fight. Beating each one earns a Potion

	Offer []CardID // techniques you can learn one of, until the next fight

	seed      uint64
	fights    [][]Enemy
	idolAfter int
	answered  int // attention levels that have already sent someone
	won       int // how many fights
	events    []Event
	before    *Save // how things stood just before this fight

	// While you explore, what you can see. Each has a place for every tile on the floor.
	inLine  []bool // nothing's in the way, but it might be too dark
	visible []bool
}

// RunSetup is who you are, what you bring, and who you'll fight.
type RunSetup struct {
	Setup
	Fights    [][]Enemy
	IdolAfter int          // which fight the idol is found after, or 0 for never
	Dungeon   *DungeonKind // instead of Fights and IdolAfter
	Delve     *DelveStart  // instead of any of those
}

// NewRun starts the first fight, or puts you on the dungeon's stairs. The same
// seed, setup, and commands always give the same run.
func NewRun(seed uint64, s RunSetup) (*Run, []Event) {
	s.MaxHealth = cmp.Or(s.MaxHealth, StartingHealth)
	r := &Run{Person: newPerson(s.Setup), Outcome: Ongoing, seed: seed, fights: s.Fights, idolAfter: s.IdolAfter}
	switch {
	case s.Dungeon != nil:
		r.Fight = noFight(r.Person)
		r.enterDungeon(*s.Dungeon)
	case s.Delve != nil:
		r.Fight = noFight(r.Person)
		r.enterDelve(*s.Delve)
	default:
		r.beginFight(1)
	}
	return r, r.takeEvents()
}

// noFight stands in for the last fight when there wasn't one. All that matters
// is that you won it.
func noFight(you *Person) *Fight {
	return &Fight{Person: you, Outcome: Won, Applied: map[Slot]CardID{}}
}

// SingleFight wraps a fight that's already set up, as a run with nothing after it.
func SingleFight(f *Fight) *Run {
	return &Run{Person: f.Person, Number: 1, Fight: f, Outcome: Ongoing}
}

// Between says whether you're free to rest or move on, because you aren't in a
// fight.
func (r *Run) Between() bool { return r.Outcome == Ongoing && r.Fight.Outcome == Won }

// Fights is how many there are in the whole run.
func (r *Run) Fights() int { return max(1, len(r.fights)) }

// NextAmbush is how many extra enemies the noise so far will bring to the next
// fight.
// Hiding from it doesn't make a level happen twice.
func (r *Run) NextAmbush() int { return max(0, r.Attention/LevelSize-r.answered) }

// Auras lists what you have, in a fight or between them.
func (r *Run) Auras() []AuraOn {
	if r.Fight.Outcome == Won { // it's given everything back
		return r.outsideAuras()
	}
	return r.Fight.Auras(You)
}

// Has says whether any of your auras has an effect. A fake wall or a locked door
// should ask this, and not where the effect came from.
func (r *Run) Has(id EffectID) bool {
	return slices.ContainsFunc(r.Auras(), func(a AuraOn) bool { return a.has(id) })
}

// Weight is everything you're carrying, in the fight or between fights.
func (r *Run) Weight() int {
	if r.Fight.Outcome == Won { // it's given everything back
		return weigh(r.Pack, r.Belt, r.Baggage)
	}
	return r.Fight.Weight()
}

// NextLevel is the attention that brings the next ambush, or ends the run.
func (r *Run) NextLevel() int { return (r.Attention/LevelSize + 1) * LevelSize }

// Apply does what a command says, in the fight or between fights. If it isn't
// allowed, it returns an error and changes nothing.
func (r *Run) Apply(c Command) ([]Event, error) {
	if err := r.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case Rest, Eat:
		r.stopToRest(c.Item)
	case TakeIdol:
		r.IdolHere = false
		idol := r.newCard(Idol)
		r.Baggage = append(r.Baggage, idol)
		r.emit(Event{Kind: IdolTaken, Card: idol})
	case NextFight:
		r.beginFight(r.Number + 1)
	case Learn:
		r.learn(c)
	case Refuse:
		r.Offer = nil
	case Step, BashDoor, PickUp, Wear, PutDown, Wait, Pray, UseStairs:
		r.explore(c)
	case PlaceCard, TakeBack, GiveUp, Buckle, WalkOn, PickCard, GoDown:
		r.delve(c)
	default:
		round := r.Fight.Round
		events, err := r.Fight.Apply(c)
		if err != nil {
			return nil, err
		}
		r.events = append(r.events, events...)
		r.catchUp()
		r.moveKeeper(KeeperPace * (r.Fight.Round - round))
	}
	r.look()
	return r.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (r *Run) Check(c Command) error {
	if c.Kind < Rest {
		if r.Outcome != Ongoing && r.Fight.Outcome == Ongoing {
			return ErrRunOver // the Keeper came in the middle of a fight
		}
		return r.Fight.Check(c)
	}
	switch {
	case r.Outcome != Ongoing:
		return ErrRunOver
	case !r.Between():
		return ErrInFight
	case c.Kind == Eat && indexOf(r.Baggage, c.Item) < 0:
		return ErrNoFood
	case c.Kind == Eat && c.Item.Kind().Rested == 0:
		return ErrNotFood
	case c.Kind == Rest && !r.restHelps():
		return ErrNotTired
	case c.Kind == TakeIdol && !r.IdolHere:
		return ErrNoIdol
	case c.Kind == NextFight && r.Dungeon != nil:
		return ErrChooseWay
	case c.Kind == NextFight && r.Delve != nil:
		return ErrWalkOn
	case (c.Kind == Rest || c.Kind == Eat) && r.Delve != nil && r.Delve.Phase != Resting:
		return ErrRestLater
	case (c.Kind == Rest || c.Kind == Eat) && r.Dungeon != nil && r.inDanger():
		return ErrNotSafe
	case c.Kind == Learn:
		return r.canLearn(c)
	case c.Kind == Refuse && len(r.Offer) == 0:
		return ErrNoOffer
	case c.Kind >= PlaceCard:
		return r.checkDelving(c)
	case c.Kind >= Step:
		return r.checkExploring(c)
	}
	return nil
}

// Legal lists the commands you could give right now, for tests and bots.
func (r *Run) Legal() []Command {
	if !r.Between() {
		return r.Fight.Legal()
	}
	between := append(slices.Concat(r.exploring(), r.delving()), Command{Kind: Rest})
	for i, card := range r.Baggage {
		if indexOf(r.Baggage, card.ID) == i { // another of the same food is the same choice
			between = append(between, Command{Kind: Eat, Item: card.ID})
		}
	}
	between = append(between, Command{Kind: TakeIdol}, Command{Kind: NextFight}, Command{Kind: Refuse})
	for _, id := range r.Offer {
		if g := r.GearFor(id); g != nil {
			for i, card := range g.Cards {
				if indexOf(g.Cards, card.ID) == i {
					between = append(between, Command{Kind: Learn, Item: id, Replace: card.ID})
				}
			}
		}
	}
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
}

// stopToRest clears one Strain, and gets you noticed. Eat something while you're
// at it, and you'll be Well Rested in the fights to come.
func (r *Run) stopToRest(food CardID) {
	r.emit(Event{Kind: Rested})
	for _, id := range r.rest() {
		r.emit(Event{Kind: AuraEnded, Text: id.Kind().Name})
	}
	if i := indexOf(r.Added, Strain); i >= 0 {
		takeOut(&r.Added, i)
		r.emit(Event{Kind: StrainRested, Amount: r.Strains()})
	}
	if food != "" {
		takeOut(&r.Baggage, indexOf(r.Baggage, food))
		n := food.Kind().Rested
		for range n {
			r.Added = append(r.Added, r.newCard(WellRested))
		}
		r.emit(Event{Kind: Ate, Name: WellRested.Kind().Name, Amount: n})
	}
	if noise := r.RestNoise(); noise > 0 {
		r.makeNoise(noise)
	}
	r.checkHunt()
	if r.Dungeon != nil {
		r.pass(restTurns)
	}
}

// restHelps says whether resting would do anything without a ration.
func (r *Run) restHelps() bool {
	return r.Strains() > 0 || slices.ContainsFunc(r.Lasting, func(l Lasting) bool { return l.Aura.Kind().ends == atRest })
}

// RestNoise is what each rest here would cost. Shrines are quiet, even
// after you've prayed at one.
func (r *Run) RestNoise() int {
	if r.Dungeon != nil {
		if here := r.Dungeon.Floor().Map.At(r.Dungeon.At); here == Shrine || here == SpentShrine {
			return 0
		}
	}
	return restNoise
}

// beginFight starts one of the run's fights, counting from 1.
func (r *Run) beginFight(n int) {
	r.before = r.snapshot()
	r.Number = n
	r.IdolHere, r.Offer = false, nil
	r.emit(Event{Kind: FightStarted, Amount: r.Number, Text: r.floorName()})

	enemies := slices.Clone(r.fights[r.Number-1])
	r.Ambush = 0
	for range r.NextAmbush() {
		at, free := freeSquare(enemies)
		if !free {
			break // the rest wait for the next fight
		}
		extra := NewEnemy(Cutthroat, at)
		enemies = append(enemies, extra)
		r.Ambush++
		r.emit(Event{Kind: Ambushed, Who: Subject(len(enemies)), Name: extra.Name(), Target: at})
	}
	r.answered += r.Ambush
	// After counting the ambush, so what you were warned about is what you get.
	r.makeNoise(FightNoise)

	f, events := startFight(r.fightSeed(), r.Person, enemies)
	r.Fight = f
	r.events = append(r.events, events...)
	if r.Dungeon != nil {
		r.surprise()
	}
	r.checkHunt()
}

// fightSeed only depends on the run and the fight's number, so a fight is the
// same however the last one went.
func (r *Run) fightSeed() uint64 {
	return rand.New(rand.NewPCG(r.seed, uint64(r.Number))).Uint64()
}

// catchUp sees whether what happened in the fight changes anything for the run.
func (r *Run) catchUp() {
	switch r.Fight.Outcome {
	case Lost:
		r.finish(Lost)
		return
	case Ongoing:
		r.checkHunt()
		return
	}

	r.Fight.giveBack()
	for range r.Ambush {
		found := r.newCard(Potion)
		r.Pack = append(r.Pack, found)
		r.emit(cardEvent(ItemFound, found))
	}
	r.tire()
	if r.Dungeon != nil {
		r.clearPack()
	}
	switch {
	case r.MaxHealth() <= 0:
		r.finish(Lost)
	case r.Dungeon == nil && r.Delve == nil && r.Number >= r.Fights():
		r.finish(Won)
	default:
		if r.Delve != nil {
			if r.beatClash(); r.Outcome != Ongoing {
				return
			}
		}
		if r.Number == r.idolAfter && !r.HasIdol() {
			r.IdolHere = true
			r.emit(Event{Kind: IdolFound})
		}
		r.offerTechniques()
		r.checkHunt()
	}
}

// tire sees what the Strain you didn't clear has done to you. It's still in your
// deck for the next fight, unless there's too much.
func (r *Run) tire() {
	switch n := r.Strains(); {
	case n >= ExhaustedAt:
		r.exhaust()
	case n > 0:
		r.emit(Event{Kind: StillStrained, Amount: n})
	}
}

// Strains is how many are in your deck, in a fight or between them.
func (r *Run) Strains() int {
	if r.Fight.Outcome == Won { // it's given everything back
		return countOf(Strain, r.Added)
	}
	return r.Fight.Strains()
}

// exhaust swaps all your Strain for something that never goes away. You start
// again from none, so that being tired doesn't only ever make you more tired.
func (r *Run) exhaust() {
	r.Added = slices.DeleteFunc(r.Added, func(c Card) bool { return c.ID == Strain })
	i := slices.IndexFunc(r.Lasting, func(l Lasting) bool { return l.Aura == Exhausted })
	if i < 0 {
		i = len(r.Lasting)
		r.Lasting = append(r.Lasting, Lasting{Aura: Exhausted})
	}
	r.Lasting[i].Stacks++
	r.Health = min(r.Health, r.MaxHealth())
	r.emit(Event{Kind: BecameExhausted, Amount: r.MaxHealth()})
}

// Exhaustion is how many stacks you have.
func (r *Run) Exhaustion() int {
	for _, a := range r.Auras() {
		if a.ID == Exhausted {
			return a.Stacks
		}
	}
	return 0
}

// WouldExhaust says whether winning this fight with some more Strains would be
// enough to exhaust you, and whether that would kill you.
func (r *Run) WouldExhaust(more int) (exhausts, kills bool) {
	exhausts = r.Fight.Strains()+more >= ExhaustedAt
	return exhausts, exhausts && r.maxHealth(append(r.Auras(), AuraOn{Aura: Exhausted.Kind(), Stacks: 1})) <= 0
}

// checkHunt sees whether you've been too loud. In a dungeon, the Keeper has to
// come and get you. In a row of fights there's nowhere to run, so it's over.
func (r *Run) checkHunt() {
	if r.Delve != nil && r.Outcome == Ongoing {
		if r.heedThreat(); r.Between() {
			r.settle()
		}
		return
	}
	if r.Outcome != Ongoing || r.Attention < HuntAt {
		return
	}
	if r.Dungeon == nil {
		r.emit(Event{Kind: Hunted})
		r.finish(Lost)
	} else if r.Dungeon.Keeper == nil {
		r.startHunt()
	}
}

func (r *Run) finish(o Outcome) {
	r.Outcome = o
	if r.OneFight() {
		return // the fight has already said how it went
	}
	r.emit(Event{Kind: RunEnded, Name: string(o), Amount: r.Number, Text: r.floorName()})
}

// OneFight says whether a single fight is all there is.
func (r *Run) OneFight() bool { return r.Dungeon == nil && r.Delve == nil && r.Fights() == 1 }

func (r *Run) floorName() string {
	switch {
	case r.Delve != nil:
		return "Dungeon"
	case r.Dungeon == nil:
		return ""
	}
	return r.Dungeon.Floor().Name
}

func (r *Run) makeNoise(n int) {
	r.Attention += n
	r.emit(Event{Kind: NoiseMade, Amount: n})
}

func (r *Run) emit(e Event) { r.events = append(r.events, e) }

func (r *Run) takeEvents() []Event {
	events := r.events
	r.events = nil
	return events
}
