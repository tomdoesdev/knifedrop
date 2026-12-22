package sim

import "fmt"

type EnemyID string

// Cutthroat is who ambushes you, so the rules name it.
const Cutthroat EnemyID = "cutthroat"

type Enemy struct {
	ID      EnemyID
	At      Square
	Health  int
	step    int     // where it is in its plan
	num     Subject // to tell it apart from others like it, once a fight starts
	stepSet bool    // its first step was chosen, not rolled
	acted   bool    // it has used up at least one step
	unsure  bool    // it needs to choose its next step
}

// Move is one step of an enemy's plan.
type Move struct {
	Damage   int
	Front    bool   // can only be done from the front row
	Card     CardID // a negative card for your discard pile, if any damage gets through
	Retreat  bool   // slips to the back row afterwards
	Prepares string // does no damage, but warns you about what's next

	name    string // for enemies that choose
	aura    AuraID // for you if damage gets through, or for every other enemy if it only prepares
	stacks  int
	act     func(f *Fight, me Enemy, through int) // anything else it does, knowing how much damage got through
	text    string                                // what act does, for the player
	advance bool                                  // moves to the front instead, because the real move needs it
}

type enemyKind struct {
	name       string
	health     int
	plan       []Move                  // repeated in order
	fixedStart bool                    // always starts with the first step, instead of a random one
	choose     func(*Fight, Enemy) int // picks a step from the plan, instead of repeating it
}

var enemyKinds map[EnemyID]enemyKind // from sim/content/enemies.lua

// join adds an enemy to the fight, and decides where in its plan it starts.
func (f *Fight) join(e Enemy) Subject {
	f.joined++
	e.num = f.joined
	if k := e.kind(); k.choose != nil {
		e.unsure = !e.stepSet
	} else if !k.fixedStart {
		// Rolled even if it isn't needed, so choosing a step changes nothing else.
		if step := f.rng.IntN(len(k.plan)); !e.stepSet {
			e.step = step
		}
	}
	f.Enemies = append(f.Enemies, e)
	return e.num
}

// summon brings someone new into the fight, if there's room. It's only for
// enemies on their own turn, so the newcomer waits for the next one, and you get
// to see its plan first.
func (f *Fight) summon(id EnemyID) bool {
	at, free := freeSquare(f.Enemies)
	if !free {
		return false
	}
	e := NewEnemy(id, at)
	f.emit(Event{Kind: EnemyJoined, Who: f.join(e), Name: e.Name(), Target: at})
	return true
}

// mend heals anyone, up to their usual health.
func (f *Fight) mend(who Subject, n int) {
	if who == You {
		f.heal(n)
		return
	}
	i := f.enemyNumbered(who)
	if i < 0 {
		return
	}
	e := &f.Enemies[i]
	if n = min(n, e.MaxHealth()-e.Health); n > 0 {
		e.Health += n
		f.emit(Event{Kind: EnemyHealed, Who: who, Name: e.Name(), Amount: n})
	}
}

// slip puts a negative card in your discard pile, until the fight ends.
func (f *Fight) slip(id CardID) {
	card := f.newCard(id)
	f.Discard = append(f.Discard, card)
	f.emit(Event{Kind: CardAdded, Card: card, Name: card.Kind().Name})
}

func NewEnemy(id EnemyID, at Square) Enemy {
	e := Enemy{ID: id, At: at}
	e.Health = e.kind().health
	return e
}

func (e Enemy) kind() enemyKind {
	k, ok := enemyKinds[e.ID]
	if !ok {
		panic("no such enemy: " + string(e.ID))
	}
	return k
}

// Known says whether there's an enemy with this ID.
func (id EnemyID) Known() bool { _, ok := enemyKinds[id]; return ok }

// SetStep picks what the enemy does next, counting its plan from 1.
func (e *Enemy) SetStep(n int) error {
	if n < 1 || n > len(e.kind().plan) {
		return fmt.Errorf("a %s has steps 1 to %d, not %d", e.Name(), len(e.kind().plan), n)
	}
	e.step, e.stepSet = n-1, true
	return nil
}

// Subject is for looking up its auras.
func (e Enemy) Subject() Subject { return e.num }

func (e Enemy) Name() string { return e.kind().name }

func (e Enemy) MaxHealth() int { return e.kind().health }

// Next is what the enemy will do when you end your turn. An enemy in the wrong
// row for its move spends the turn getting into place, and does the move later.
func (e Enemy) Next() Move {
	m := e.kind().plan[e.step]
	if m.Front && e.At.Row != 0 {
		return Move{advance: true}
	}
	return m
}

// useStep moves on to the next step of its plan. An enemy that thinks waits
// until your turn starts, so it can see what you'll see.
func (e *Enemy) useStep() {
	e.acted = true
	if k := e.kind(); k.choose != nil {
		e.unsure = true
	} else {
		e.step = (e.step + 1) % len(k.plan)
	}
}

// Rethink is for when a fight has been changed by hand, after its enemies had
// already chosen.
func (f *Fight) Rethink() {
	for i := range f.Enemies {
		if e := &f.Enemies[i]; e.kind().choose != nil && !e.stepSet && !e.acted {
			e.unsure = true
		}
	}
	f.enemiesChoose()
}

// enemiesChoose happens once, as your turn starts. Their plans then stay the
// same until they act.
func (f *Fight) enemiesChoose() {
	for i := range f.Enemies {
		if e := &f.Enemies[i]; e.unsure {
			e.step, e.unsure = e.kind().choose(f, *e), false
		}
	}
}

// Encounter is a set of enemies to fight.
type Encounter struct {
	Name    string
	Enemies []Enemy
}

var (
	Practice   Encounter   // one enemy, to learn with
	Encounters []Encounter // the fights in a run, in order
)

func makeEncounters() {
	Practice = Encounter{"Practice", []Enemy{NewEnemy("skeleton", Square{0, 0})}}

	Encounters = []Encounter{
		{"Fight 1", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("archer", Square{0, 2})}},
		{"Fight 2", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy(Cutthroat, Square{0, 2}), NewEnemy("archer", Square{1, 2})}},
		{"Fight 3", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy(Cutthroat, Square{0, 2})}},
		{"Fight 4", []Enemy{NewEnemy("skeleton", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy("archer", Square{0, 2}), NewEnemy(Cutthroat, Square{1, 2})}},
		{"Fight 5", []Enemy{NewEnemy("ogre", Square{0, 0}), NewEnemy("skeleton", Square{1, 0}), NewEnemy("archer", Square{0, 2})}},
	}
}
