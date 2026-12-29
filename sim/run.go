package sim

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	FullThreat  = 100 // when the Keeper comes for you
	ExhaustedAt = 5   // how many Strains turn into Exhaustion
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrFullHealth = errors.New("you already have full health")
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
func (cat *Catalog) NewRun(seed uint64, s RunSetup) (*Run, []Event) {
	s.MaxHealth = cmp.Or(s.MaxHealth, StartingHealth)
	r := &Run{Person: newPerson(cat, s.Setup), Outcome: Ongoing, seed: seed}
	r.Fight = noFight(r.Person)
	r.Delve = &Delve{Catalog: cat, ID: s.Delve.ID, At: -1, Seen: min(mostSeen, s.Threat/ThreatLevel)}
	r.delve(func(v *delver) { v.enterStair(s.Delve) })
	return r, r.takeEvents()
}

// noFight stands in for the last fight when there wasn't one. All that matters
// is that you won it.
func noFight(you *Person) *Fight {
	return &Fight{fightState: fightState{Person: you, Outcome: Won}}
}

// SingleFight wraps a fight that's already set up, as a run with nothing after it.
func SingleFight(f *Fight) *Run {
	return &Run{Person: f.Person, Number: 1, Fight: f, Outcome: f.Outcome}
}

// Between says whether you're free to move on, because you aren't in a
// fight.
func (r *Run) Between() bool { return r.Outcome == Ongoing && r.Fight.Outcome == Won }

// Auras lists what you have, in a fight or between them.
func (r *Run) Auras() []AuraOn {
	if r.Fight.Outcome == Won {
		return r.outsideAuras()
	}
	return r.Fight.Auras(You)
}

// Apply does what a command says, in the fight or between fights. If it isn't
// allowed, it returns an error and changes nothing.
func (r *Run) Apply(c Command) ([]Event, error) { return r.ApplyRecording(c, nil) }

// ApplyRecording lets a session record an accepted move against the
// pre-action hand and board. Check Lua permissions exactly once. A failed
// write leaves the move unplayed, while a failed play remains reproducible.
func (r *Run) ApplyRecording(c Command, record func() error) ([]Event, error) {
	if err := r.Check(c); err != nil {
		return nil, err
	}
	c = c.clone() // freeze the accepted selections before giving control to the recorder
	if record != nil {
		if err := record(); err != nil {
			return nil, err
		}
	}
	return r.apply(c), nil
}

func (r *Run) apply(c Command) []Event {
	switch {
	case c.Kind.combat():
		r.events = append(r.events, r.Fight.applyChecked(c)...)
	case c.Kind == Cheating:
		between := r.Between()
		if !between {
			r.Fight.enter(Playing)
		}
		cheats[c.Cheat.Do].do(r, *c.Cheat)
		if between {
			return r.takeEvents()
		}
		r.Fight.settle()
		r.events = append(r.events, r.Fight.takeEvents()...)
	default:
		betweenCommands[c.Kind].do(r, c)
		return r.takeEvents()
	}
	// Only commands applied inside the current fight belong to its replay.
	r.actions = append(r.actions, c)
	r.catchUp()
	return r.takeEvents()
}

// Check says why a command isn't allowed, or returns nil if it is.
func (r *Run) Check(c Command) error {
	if c.Kind.combat() {
		return r.Fight.Check(c)
	}
	switch {
	case r.Outcome != Ongoing:
		return ErrRunOver
	case c.Kind == Cheating:
		change := take(&c.Cheat)
		if err := c.noArguments(); err != nil {
			return err
		}
		return r.canCheat(change)
	case !r.Between():
		return ErrInFight
	}
	if action, ok := betweenCommands[c.Kind]; ok {
		return action.check(r, c)
	}
	return ErrNotNow
}

// Legal lists the commands you could give right now, for tests and bots.
func (r *Run) Legal() []Command {
	if !r.Between() {
		return r.Fight.Legal()
	}
	between := slices.Concat(r.Delve.commands(), r.Delve.visitCommands(r.Person), r.waysToImbue())
	if r.Delve.canDress() {
		between = append(between, r.gearCommands()...)
	}
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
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
	// The command that starts an encounter is a board action. No combat
	// command will come along to resolve a lethal opening for us.
	if f.Outcome != Ongoing {
		r.catchUp()
	}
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

	r.tire()
	switch {
	case r.MaxHealth() <= 0:
		r.finish(Lost)
	case r.Delve == nil:
		r.finish(Won)
	default:
		standing := r.Fight.left
		if r.delve(func(v *delver) { v.beatStair(standing) }); r.Outcome != Ongoing {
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
	if r.Fight.Outcome == Won {
		return r.strains()
	}
	return r.Fight.Strains()
}

// Exhaustion is how many stacks you have.
func (r *Run) Exhaustion() int {
	a, _ := find(r.Auras(), func(a AuraOn) bool { return a.ID == Exhausted })
	return a.Stacks
}

// WouldExhaust says whether winning this fight with some more Strains would be
// enough to exhaust you, and whether that would kill you.
func (r *Run) WouldExhaust(more int) (exhausts, kills bool) {
	stacks := (r.Fight.Strains() + more) / ExhaustedAt
	return stacks > 0, stacks > 0 && r.maxHealth(append(r.Auras(), AuraOn{Aura: Exhausted.Kind(r.Catalog), Stacks: stacks})) <= 0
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
