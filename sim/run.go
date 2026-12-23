package sim

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	RestThreat  = 3   // what each rest adds
	FullThreat  = 100 // when the Keeper comes for you
	ExhaustedAt = 5   // how many Strains turn into Exhaustion
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrNoFood     = errors.New("you don't have that to eat")
	ErrNotFood    = errors.New("you can't eat that")
	ErrFullHealth = errors.New("you can't heal any further")
	ErrNotTired   = errors.New("you don't need to rest")
)

// Run is one trip through a dungeon: a row of cards to set out and walk, over and
// over, and the fights you meet on the way.
type Run struct {
	*Person // you, shared with the fight

	Delve *Delve // nil for a fight that was set up by hand
	ahead *Ahead // only for the copy that finds out what's ahead

	Number  int // which fight you're in, or were last in, from 1
	Fight   *Fight
	Outcome Outcome

	Offer []CardID // techniques you can learn one of, until the next fight

	seed   uint64
	won    int // how many fights
	events []Event
	before *Save // how things stood just before this fight
}

// RunSetup is who you are, what you bring, and where you're going.
type RunSetup struct {
	Setup
	Delve DelveStart
}

// NewRun starts a dungeon. The same seed, setup, and commands always give the
// same run.
func NewRun(seed uint64, s RunSetup) (*Run, []Event) {
	s.MaxHealth = cmp.Or(s.MaxHealth, StartingHealth)
	r := &Run{Person: newPerson(s.Setup), Outcome: Ongoing, seed: seed}
	r.Fight = noFight(r.Person)
	r.enterDelve(s.Delve)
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

// Auras lists what you have, in a fight or between them.
func (r *Run) Auras() []AuraOn {
	if r.Fight.Outcome == Won { // it's given everything back
		return r.outsideAuras()
	}
	return r.Fight.Auras(You)
}

// Weight is everything you're carrying, in the fight or between fights.
func (r *Run) Weight() int {
	if r.Fight.Outcome == Won { // it's given everything back
		return weigh(r.Pack, r.Belt, r.Baggage)
	}
	return r.Fight.Weight()
}

// Apply does what a command says, in the fight or between fights. If it isn't
// allowed, it returns an error and changes nothing.
func (r *Run) Apply(c Command) ([]Event, error) {
	if err := r.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case Rest, Eat:
		r.stopToRest(c.Item)
	case Learn:
		r.learn(c)
	case Refuse:
		r.Offer = nil
	case PlaceCard, TakeBack, GiveUp, Buckle, WalkOn, PickCard, GoDown:
		r.delve(c)
	default:
		events, err := r.Fight.Apply(c)
		if err != nil {
			return nil, err
		}
		r.events = append(r.events, events...)
		r.catchUp()
	}
	return r.takeEvents(), nil
}

// Check says why a command isn't allowed, or returns nil if it is.
func (r *Run) Check(c Command) error {
	if c.Kind < Rest {
		return r.Fight.Check(c)
	}
	switch {
	case r.Outcome != Ongoing:
		return ErrRunOver
	case !r.Between():
		return ErrInFight
	case c.Kind == Rest, c.Kind == Eat:
		return r.canRest(c)
	case c.Kind == Learn:
		return r.canLearn(c)
	case c.Kind == Refuse && len(r.Offer) == 0:
		return ErrNoOffer
	case c.Kind >= PlaceCard:
		return r.checkDelving(c)
	}
	return nil
}

// canRest is for resting on its own, or with something to eat.
func (r *Run) canRest(c Command) error {
	switch {
	case c.Kind == Eat && indexOf(r.Baggage, c.Item) < 0:
		return ErrNoFood
	case c.Kind == Eat && c.Item.Kind().Rested == 0:
		return ErrNotFood
	case c.Kind == Rest && !r.restHelps():
		return ErrNotTired
	case r.Delve.Phase != Resting:
		return ErrRestLater
	}
	return nil
}

// Legal lists the commands you could give right now, for tests and bots.
func (r *Run) Legal() []Command {
	if !r.Between() {
		return r.Fight.Legal()
	}
	between := append(r.delving(), Command{Kind: Rest}, Command{Kind: Refuse})
	for _, id := range different(r.Baggage) {
		between = append(between, Command{Kind: Eat, Item: id})
	}
	between = append(between, r.waysToLearn()...)
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
}

// waysToLearn is each technique you're offered, in place of each card it could
// replace.
func (r *Run) waysToLearn() []Command {
	var all []Command
	for _, id := range r.Offer {
		g := r.GearFor(id)
		if g == nil {
			continue
		}
		for _, old := range different(g.Cards) {
			all = append(all, Command{Kind: Learn, Item: id, Replace: old})
		}
	}
	return all
}

// different leaves out cards that are the same as one before, because choosing
// either is the same choice.
func different(cards []Card) []CardID {
	var ids []CardID
	for i, card := range cards {
		if indexOf(cards, card.ID) == i {
			ids = append(ids, card.ID)
		}
	}
	return ids
}

// stopToRest clears one Strain, and adds some threat. Eat something while you're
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
	r.addThreat(RestThreat)
	r.settle()
}

// restHelps says whether resting would do anything without a ration.
func (r *Run) restHelps() bool {
	return r.Strains() > 0 || slices.ContainsFunc(r.Lasting, func(l Lasting) bool { return l.Aura.Kind().ends == atRest })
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
		if r.Delve != nil {
			r.heedThreat()
		}
		return
	}

	r.Fight.giveBack()
	r.tire()
	switch {
	case r.MaxHealth() <= 0:
		r.finish(Lost)
	case r.Delve == nil:
		r.finish(Won)
	default:
		if r.beatClash(); r.Outcome != Ongoing {
			return
		}
		r.offerTechniques()
		r.heedThreat()
		r.settle()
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

func (r *Run) finish(o Outcome) {
	r.Outcome = o
	if r.Delve != nil { // otherwise, the fight has already said how it went
		r.emit(Event{Kind: RunEnded, Name: string(o)})
	}
}

func (r *Run) emit(e Event) { r.events = append(r.events, e) }

func (r *Run) takeEvents() []Event {
	events := r.events
	r.events = nil
	return events
}
