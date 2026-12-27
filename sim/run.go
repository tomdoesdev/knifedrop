package sim

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	CampThreat  = 3   // what each rest adds, and preparing your equipment
	FullThreat  = 100 // when the Keeper comes for you
	ExhaustedAt = 5   // how many Strains turn into Exhaustion
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrFullHealth = errors.New("you already have full health")
	ErrNotTired   = errors.New("you don't need to rest")
	ErrRestedHere = errors.New("you've already rested at this camp")
	ErrPrepared   = errors.New("you've already prepared your equipment at this camp")
)

// Run is one trip through a dungeon: a board of cards to set out and walk, over and
// over, and the fights you meet on the way.
type Run struct {
	*Person // you, shared with the fight

	Delve *Delve // nil for a fight that was set up by hand

	Number  int // which fight you're in, or were last in, from 1
	Fight   *Fight
	Outcome Outcome

	seed    uint64
	events  []Event
	actions []Command // accepted since this fight began
	before  *Save     // how things stood just before this fight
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
	r.Delve = newDelve(s.Delve.ID, s.Threat)
	r.delve(func(v *delver) { v.enter(s.Delve) })
	return r, r.takeEvents()
}

// noFight stands in for the last fight when there wasn't one. All that matters
// is that you won it.
func noFight(you *Person) *Fight {
	return &Fight{Person: you, Outcome: Won}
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

// Apply does what a command says, in the fight or between fights. If it isn't
// allowed, it returns an error and changes nothing.
func (r *Run) Apply(c Command) ([]Event, error) {
	if err := r.Check(c); err != nil {
		return nil, err
	}
	switch c.Kind {
	case Rest:
		r.delve((*delver).stopToRest)
	case PrepareGear:
		r.delve((*delver).prepareGear)
	case Equip, Unequip:
		r.dress(c)
	case Remember:
		r.remember(c)
	case Imbue:
		r.imbue(c)
	case OpenTree:
		r.openTree(c.Tree)
	case PlaceCard, TakeBack, WalkOn, PickCard, TakePath, OpenUp, ResetBoard, SelectSlot, ReplaceSlot, ForceSlot, UndoPick, CommitLine:
		r.delve(func(v *delver) { v.do(c) })
	default:
		events, err := r.Fight.Apply(c)
		if err != nil {
			return nil, err
		}
		r.events = append(r.events, events...)
		r.actions = append(r.actions, copyCommands([]Command{c})...)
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
	case c.Kind == Rest:
		return r.canRest()
	case c.Kind == PrepareGear:
		return r.canPrepare()
	case c.Kind == Equip || c.Kind == Unequip:
		return r.checkLoadout(c)
	case c.Kind == Remember:
		return r.checkMemory(c)
	case c.Kind == OpenTree:
		return r.CanOpen(c.Tree)
	case c.Kind == Imbue:
		return r.CanImbue(c.Fragment, c.Num)
	case c.Kind >= PlaceCard:
		return r.canDelve(c)
	}
	return nil
}

// canDelve is for anything to do with the board or the map. You can't set off until you know
// who you are.
func (r *Run) canDelve(c Command) error {
	if err := r.Delve.check(c); err != nil {
		return err
	}
	if r.Undecided() && (c.Kind == WalkOn || c.Kind == TakePath || c.Kind == CommitLine) {
		return ErrWho
	}
	return nil
}

func (r *Run) canRest() error {
	switch {
	case !r.Delve.camped():
		return ErrRestLater
	case r.Delve.Prepared:
		return ErrPrepared
	case !r.restHelps():
		return ErrNotTired
	}
	return nil
}

// canPrepare is the other thing you can do at a camp. You only get to do one of them.
func (r *Run) canPrepare() error {
	switch {
	case !r.Delve.camped():
		return ErrPrepareLater
	case r.Delve.Used:
		return ErrRestedHere
	case r.Delve.Prepared:
		return ErrPrepared
	case r.Slots >= mostSlots:
		return ErrMostSlots
	}
	return nil
}

// Legal lists the commands you could give right now, for tests and bots.
func (r *Run) Legal() []Command {
	if !r.Between() {
		return r.Fight.Legal()
	}
	between := append(r.Delve.commands(), Command{Kind: Rest}, Command{Kind: PrepareGear})
	between = append(between, r.waysToGrow()...)
	between = append(between, r.waysToImbue()...)
	if r.Delve.Phase == Placing {
		between = append(between, r.gearCommands()...)
	}
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
}

// restHelps says whether resting would do anything. The first time always does.
func (r *Run) restHelps() bool {
	return !r.Delve.Used || r.Strains() > 0 || slices.ContainsFunc(r.Lasting, func(l Lasting) bool { return l.Until == atRest })
}

// fightSeed only depends on the run and the fight's number, so a fight is the
// same however the last one went.
func (r *Run) fightSeed() uint64 {
	return rand.New(rand.NewPCG(r.seed, uint64(r.Number))).Uint64()
}

// delve does something in the board, and then whatever comes of it. That's always the
// last thing to happen there: you've met someone, or it's over.
func (r *Run) delve(do func(*delver)) {
	v := newDelver(r.Person, r.Delve, r.seed)
	do(v)
	r.events = append(r.events, v.events...)
	switch {
	case v.outcome != Ongoing:
		r.finish(v.outcome)
	case v.met != nil:
		r.meet(*v.met)
	}
}

// meet starts a fight. The board has decided who's in it, and which auras everyone
// starts with.
func (r *Run) meet(c Clash) {
	r.before = r.snapshot()
	r.actions = nil
	r.Number++
	r.emit(Event{Kind: FightStarted, Amount: r.Number})
	for _, why := range c.Why {
		r.emit(Event{Kind: RowMatters, Text: why})
	}
	f, events := startFight(r.fightSeed(), r.Person, c.Enemies, c.OpeningAuras)
	r.Fight = f
	r.events = append(r.events, events...)
}

// catchUp sees whether what happened in the fight changes anything for the run.
func (r *Run) catchUp() {
	switch r.Fight.Outcome {
	case Lost:
		r.finish(Lost)
		return
	case Ongoing:
		if r.Delve != nil {
			r.delve((*delver).heedThreat)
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
		standing, fought := r.Fight.left, r.Fight.Fought()
		if r.delve(func(v *delver) { v.beat(standing, fought) }); r.Outcome != Ongoing {
			return
		}
		r.delve(func(v *delver) {
			v.heedThreat()
			v.settle()
		})
	}
}

// tire sees what your Strain has done to you. It's still in your deck for the next
// fight, unless there's too much.
func (r *Run) tire() {
	for r.strains() >= ExhaustedAt {
		r.exhaust()
		r.emit(Event{Kind: BecameExhausted, Amount: r.mostHealth()})
	}
	if n := r.strains(); n > 0 {
		r.emit(Event{Kind: StillStrained, Amount: n})
	}
}

// Strains is how many are in your deck, in a fight or between them.
func (r *Run) Strains() int {
	if r.Fight.Outcome == Won { // it's given everything back
		return r.strains()
	}
	return r.Fight.Strains()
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
	stacks := (r.Fight.Strains() + more) / ExhaustedAt
	return stacks > 0, stacks > 0 && r.maxHealth(append(r.Auras(), AuraOn{Aura: Exhausted.Kind(), Stacks: stacks})) <= 0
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
