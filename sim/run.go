package sim

import (
	"cmp"
	"errors"
	"math/rand/v2"
	"slices"
)

const (
	RationHealing      = 12
	restNoise          = 8
	FightNoise         = 3
	HuntAt             = 100 // the attention that ends the run
	ExhaustedAt        = 5   // the Fatigue that turns into Exhaustion
	LevelSize          = 25  // each level brings an extra enemy to the next fight
	maxFatiguePerFight = 2
	pipsPerFatigue     = 2
)

var (
	ErrInFight    = errors.New("you can't do that during a fight")
	ErrRunOver    = errors.New("the run is over")
	ErrNoRations  = errors.New("you have no rations left")
	ErrFullHealth = errors.New("you can't heal any further")
	ErrNoFatigue  = errors.New("you have no Fatigue to clear")
	ErrNoIdol     = errors.New("there's no idol here")
)

// Run is several fights, with a chance to rest between them. They're either in a
// row, or waiting for you in a dungeon.
type Run struct {
	*Person // you, shared with the fight

	Dungeon *Dungeon // nil if the fights are in a row

	Number  int // which fight you're on, or were last in, from 1
	Fight   *Fight
	Outcome Outcome

	Rested   bool // since the last fight, so eating more is silent
	IdolHere bool // you can pick it up before the next fight
	Ambush   int  // extra enemies in this fight. Beating each one earns a Potion

	seed      uint64
	fights    [][]Enemy
	idolAfter int
	answered  int // attention levels that have already sent someone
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
}

// NewRun starts the first fight, or puts you on the dungeon's stairs. The same
// seed, setup, and commands always give the same run.
func NewRun(seed uint64, s RunSetup) (*Run, []Event) {
	s.MaxHealth = cmp.Or(s.MaxHealth, StartingHealth)
	r := &Run{Person: newPerson(s.Setup), Outcome: Ongoing, seed: seed, fights: s.Fights, idolAfter: s.IdolAfter}
	if s.Dungeon != nil {
		r.Fight = noFight(r.Person)
		r.enterDungeon(*s.Dungeon)
	} else {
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
	case EatToHeal, EatForFatigue:
		r.eat(c.Kind)
	case TakeIdol:
		r.IdolHere = false
		idol := r.newCard(Idol)
		r.Baggage = append(r.Baggage, idol)
		r.emit(Event{Kind: IdolTaken, Card: idol})
	case NextFight:
		r.beginFight(r.Number + 1)
	case Step, BashDoor, PickUp, PutDown, Wait, Pray, UseStairs:
		r.explore(c)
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
	case (c.Kind == EatToHeal || c.Kind == EatForFatigue) && indexOf(r.Baggage, Ration) < 0:
		return ErrNoRations
	case c.Kind == EatToHeal && r.Health >= r.MaxHealth():
		return ErrFullHealth
	case c.Kind == EatForFatigue && r.Fatigue == 0:
		return ErrNoFatigue
	case c.Kind == TakeIdol && !r.IdolHere:
		return ErrNoIdol
	case c.Kind == NextFight && r.Dungeon != nil:
		return ErrChooseWay
	case (c.Kind == EatToHeal || c.Kind == EatForFatigue) && !r.Rested && r.Dungeon != nil && r.inDanger():
		return ErrNotSafe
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
	between := []Command{{Kind: EatToHeal}, {Kind: EatForFatigue}, {Kind: TakeIdol}, {Kind: NextFight}}
	between = append(r.exploring(), between...)
	return slices.DeleteFunc(between, func(c Command) bool { return r.Check(c) != nil })
}

// eat uses up a ration. The first one after a fight means stopping to rest,
// which is when you're noticed.
func (r *Run) eat(why CommandKind) {
	takeOut(&r.Baggage, indexOf(r.Baggage, Ration))
	resting := !r.Rested
	if resting {
		r.Rested = true
		r.emit(Event{Kind: Rested})
		for _, id := range r.rest() {
			r.emit(Event{Kind: AuraEnded, Text: id.Kind().Name})
		}
		if noise := r.RestNoise(); noise > 0 {
			r.makeNoise(noise)
		}
	}
	if why == EatForFatigue {
		r.Fatigue--
		r.emit(Event{Kind: FatigueCleared, Amount: r.Fatigue})
	} else {
		healed := min(RationHealing, r.MaxHealth()-r.Health)
		r.Health += healed
		r.emit(Event{Kind: Healed, Amount: healed})
	}
	r.checkHunt()
	if resting && r.Dungeon != nil {
		r.pass(restTurns)
	}
}

// RestNoise is what stopping to rest here would cost. Shrines are quiet, even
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
	r.Rested, r.IdolHere = false, false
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
	case r.Dungeon == nil && r.Number >= r.Fights():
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
	r.Fatigue += gained
	r.emit(Event{Kind: FatigueGained, Amount: gained})
	if r.Fatigue >= ExhaustedAt {
		r.exhaust()
	}
}

// exhaust swaps all your Fatigue for something that never goes away. You start
// again from none, so that being tired doesn't only ever make you more tired.
func (r *Run) exhaust() {
	r.Fatigue = 0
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

// CouldExhaust warns that the Fatigue from one more fight could be enough.
func (r *Run) CouldExhaust() bool { return r.Fatigue+maxFatiguePerFight >= ExhaustedAt }

// CouldDieExhausted warns that it could, and that you'd have no health left.
func (r *Run) CouldDieExhausted() bool {
	return r.CouldExhaust() && r.maxHealth(append(r.Auras(), AuraOn{Aura: Exhausted.Kind(), Stacks: 1})) <= 0
}

// checkHunt sees whether you've been too loud. In a dungeon, the Keeper has to
// come and get you. In a row of fights there's nowhere to run, so it's over.
func (r *Run) checkHunt() {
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
func (r *Run) OneFight() bool { return r.Dungeon == nil && r.Fights() == 1 }

func (r *Run) floorName() string {
	if r.Dungeon == nil {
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
