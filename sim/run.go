package sim

import (
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	RationHealing      = 12
	RestNoise          = 8
	FightNoise         = 3
	HuntAt             = 100 // the attention that ends the run
	LevelSize          = 25  // each level brings an extra enemy to the next fight
	maxFatiguePerFight = 2
	deadlyFatigue      = 10
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrNoRations  = errors.New("you have no rations left")
	ErrFullHealth = errors.New("you can't heal any further")
	ErrNoFatigue  = errors.New("you have no Fatigue to clear")
	ErrNoIdol     = errors.New("there's no idol here")
)

// Run is several fights in a row, with a chance to rest between them. During a
// fight, the Fight has the latest pack.
type Run struct {
	Number  int // which fight you're on, from 1
	Fight   *Fight
	Outcome Outcome

	Health    int
	Fatigue   int // stacks. Each one lowers your maximum health
	Attention int

	Satchel []CardID
	Belt    []CardID
	Baggage []CardID

	Rested   bool // since the last fight, so eating more is silent
	IdolHere bool // you can pick it up before the next fight
	Ambush   int  // extra enemies in this fight. Beating each one earns a Potion

	seed       uint64
	adventurer AdventurerID
	deck       []CardID
	fights     [][]Enemy
	idolAfter  int
	answered   int // attention levels that have already sent someone
	events     []Event
}

// RunSetup is who you play as, what you bring, and who you'll fight.
type RunSetup struct {
	Adventurer AdventurerID
	Deck       []CardID
	Satchel    []CardID
	Belt       []CardID
	Baggage    []CardID
	Fights     [][]Enemy
	IdolAfter  int // which fight the idol is found after, or 0 for never

	Health    int
	Fatigue   int
	Attention int
}

// NewRun starts the first fight. The same seed, setup, and commands always give
// the same run.
func NewRun(seed uint64, s RunSetup) (*Run, []Event) {
	r := &Run{
		Outcome: Ongoing, Health: s.Health, Fatigue: s.Fatigue, Attention: s.Attention,
		Satchel: slices.Clone(s.Satchel), Belt: slices.Clone(s.Belt), Baggage: slices.Clone(s.Baggage),
		seed: seed, adventurer: s.Adventurer, deck: s.Deck, fights: s.Fights, idolAfter: s.IdolAfter,
	}
	r.nextFight()
	return r, r.takeEvents()
}

// SingleFight wraps a fight that's already set up, as a run with nothing after it.
func SingleFight(f *Fight) *Run {
	return &Run{Number: 1, Fight: f, Outcome: Ongoing, Health: f.Health, Attention: f.Attention}
}

// Between says whether you've won a fight and haven't started the next one.
func (r *Run) Between() bool { return r.Outcome == Ongoing && r.Fight.Outcome == Won }

// Fights is how many there are in the whole run.
func (r *Run) Fights() int { return max(1, len(r.fights)) }

func (r *Run) MaxHealth() int { return StartingHealth - r.Fatigue*StartingHealth/deadlyFatigue }

// CouldDieOfFatigue warns that one more fight could be enough to kill you.
func (r *Run) CouldDieOfFatigue() bool { return r.Fatigue+maxFatiguePerFight >= deadlyFatigue }

// NextAmbush is how many extra enemies the noise so far will bring to the next
// fight.
func (r *Run) NextAmbush() int { return r.Attention/LevelSize - r.answered }

// HasIdol says whether you're carrying it. If you win the run, you got it out.
func (r *Run) HasIdol() bool { return slices.Contains(r.Baggage, Idol) }

// Weight is everything you're carrying, in the fight or between fights.
func (r *Run) Weight() int {
	if r.Between() {
		return weigh(r.Satchel, r.Belt, r.Baggage)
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
	case EatToHeal, EatForFatigue:
		r.eat(c.Kind)
	case TakeIdol:
		r.IdolHere = false
		r.Baggage = append(r.Baggage, Idol)
		r.emit(Event{Kind: IdolTaken})
	case NextFight:
		r.nextFight()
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
	if c.Kind < EatToHeal {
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
	case (c.Kind == EatToHeal || c.Kind == EatForFatigue) && !slices.Contains(r.Baggage, Ration):
		return ErrNoRations
	case c.Kind == EatToHeal && r.Health >= r.MaxHealth():
		return ErrFullHealth
	case c.Kind == EatForFatigue && r.Fatigue == 0:
		return ErrNoFatigue
	case c.Kind == TakeIdol && !r.IdolHere:
		return ErrNoIdol
	}
	return nil
}

// Legal lists the commands you could give right now, for tests and bots.
func (r *Run) Legal() []Command {
	if !r.Between() {
		return r.Fight.Legal()
	}
	between := []Command{{Kind: EatToHeal}, {Kind: EatForFatigue}, {Kind: TakeIdol}, {Kind: NextFight}}
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
}

// eat uses up a ration. The first one after a fight means stopping to rest,
// which is when you're noticed.
func (r *Run) eat(why CommandKind) {
	i := slices.Index(r.Baggage, Ration)
	r.Baggage = slices.Delete(r.Baggage, i, i+1)
	if !r.Rested {
		r.Rested = true
		r.emit(Event{Kind: Rested})
		r.makeNoise(RestNoise)
	}
	if why == EatForFatigue {
		r.Fatigue--
		r.emit(Event{Kind: FatigueCleared, Amount: r.MaxHealth()})
	} else {
		healed := min(RationHealing, r.MaxHealth()-r.Health)
		r.Health += healed
		r.emit(Event{Kind: Healed, Amount: healed})
	}
	r.checkHunt()
}

func (r *Run) nextFight() {
	r.Number++
	r.Rested, r.IdolHere = false, false
	r.emit(Event{Kind: FightStarted, Amount: r.Number})

	enemies := slices.Clone(r.fights[r.Number-1])
	r.Ambush = r.NextAmbush()
	r.answered += r.Ambush
	for range r.Ambush {
		extra := NewEnemy(Cutthroat, freeSquare(enemies))
		enemies = append(enemies, extra)
		r.emit(Event{Kind: Ambushed, Name: extra.Name(), Target: extra.At})
	}
	// After counting the ambush, so what you were warned about is what you get.
	r.makeNoise(FightNoise)

	f, events := NewFight(r.fightSeed(), Setup{
		Adventurer: r.adventurer, Health: r.Health, MaxHealth: r.MaxHealth(), Attention: r.Attention,
		Deck: r.deck, Satchel: r.Satchel, Belt: r.Belt, Baggage: r.Baggage, Enemies: enemies,
	})
	r.Fight = f
	r.events = append(r.events, events...)
	r.checkHunt()
}

// fightSeed only depends on the run and the fight's number, so a fight is the
// same however the last one went.
func (r *Run) fightSeed() uint64 {
	return rand.New(rand.NewPCG(r.seed, uint64(r.Number))).Uint64()
}

// freeSquare fills the back row first, then the middle, from the left.
func freeSquare(enemies []Enemy) Square {
	for row := GridSize - 1; row >= 0; row-- {
		for col := range GridSize {
			at := Square{col, row}
			if !slices.ContainsFunc(enemies, func(e Enemy) bool { return e.At == at }) {
				return at
			}
		}
	}
	panic("the grid is full") // three ambushes and four enemies still leave two squares
}

// catchUp brings the run up to date after something happens in a fight.
func (r *Run) catchUp() {
	f := r.Fight
	r.Health, r.Attention = max(0, f.Health), f.Attention
	switch f.Outcome {
	case Lost:
		r.finish(Lost)
		return
	case Ongoing:
		r.checkHunt()
		return
	}

	r.Satchel, r.Belt, r.Baggage = f.pack()
	for range r.Ambush {
		r.Satchel = append(r.Satchel, Potion)
		r.emit(Event{Kind: ItemFound, Name: Potion.Card().Name})
	}
	r.tire()
	switch {
	case r.Fatigue >= deadlyFatigue:
		r.finish(Lost)
	case r.Number >= r.Fights():
		r.finish(Won)
	default:
		if r.Number == r.idolAfter && !r.HasIdol() {
			r.IdolHere = true
			r.emit(Event{Kind: IdolFound})
		}
		r.checkHunt()
	}
}

// tire gives each stack of Overexertion a chance of becoming Fatigue. The odds
// are never shown: the choice was whether to overexert at all.
func (r *Run) tire() {
	gained := 0
	for range r.Fight.Overexertion() {
		gained += r.Fight.rng.IntN(2)
	}
	if gained = min(gained, maxFatiguePerFight); gained == 0 {
		return
	}
	r.Fatigue = min(r.Fatigue+gained, deadlyFatigue)
	r.Health = min(r.Health, r.MaxHealth())
	r.emit(Event{Kind: FatigueGained, Amount: gained})
}

func (r *Run) checkHunt() {
	if r.Outcome == Ongoing && r.Attention >= HuntAt {
		r.emit(Event{Kind: Hunted})
		r.finish(Lost)
	}
}

func (r *Run) finish(o Outcome) {
	r.Outcome = o
	if r.Fights() == 1 {
		return // the fight has already said how it went
	}
	r.emit(Event{Kind: RunEnded, Name: string(o), Amount: r.Number})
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

// pack is what you still have after winning. Only used consumables are gone, so
// anything you dropped goes back where it was.
func (f *Fight) pack() (satchel, belt, baggage []CardID) {
	for _, id := range slices.Concat(f.Satchel, f.Bag, f.Hand, f.Draw, f.Discard) {
		if id.Card().Item() {
			satchel = append(satchel, id)
		}
	}
	belt = slices.Concat(f.Belt, f.beltDrops)
	baggage = slices.Clone(f.Baggage)
	fromBelt := slices.Clone(f.beltDrops)
	for _, id := range f.Dropped {
		if i := slices.Index(fromBelt, id); i >= 0 {
			fromBelt = slices.Delete(fromBelt, i, i+1)
		} else if id.Card().Play == nil {
			baggage = append(baggage, id)
		} else {
			satchel = append(satchel, id)
		}
	}
	return satchel, belt, baggage
}
