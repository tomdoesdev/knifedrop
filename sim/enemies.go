package sim

import "fmt"

type EnemyID string

const (
	Skeleton  EnemyID = "skeleton"
	Archer    EnemyID = "archer"
	Cutthroat EnemyID = "cutthroat"
	Ogre      EnemyID = "ogre"
)

type Enemy struct {
	ID      EnemyID
	At      Square
	Health  int
	step    int  // where it is in its plan
	blinded bool // loses its next action
	stepSet bool // its first step was chosen, not rolled
}

// Move is one step of an enemy's plan.
type Move struct {
	Damage   int
	Front    bool   // can only be done from the front row
	Daze     bool   // adds a Daze to your discard pile if any damage gets through
	Retreat  bool   // slips to the back row afterwards
	Prepares string // does nothing yet, but warns you about what's next

	advance bool // moves to the front instead, because the real move needs it
}

type enemyKind struct {
	name       string
	health     int
	plan       []Move // repeated in order
	fixedStart bool   // always starts with the first step, instead of a random one
}

var enemyKinds = map[EnemyID]enemyKind{
	Skeleton: {name: "Skeleton", health: 18, plan: []Move{
		{Damage: 8, Front: true}, {Damage: 8, Front: true}, {Damage: 5, Front: true, Daze: true}}},
	Archer: {name: "Archer", health: 12, plan: []Move{
		{Damage: 5}, {Prepares: "takes aim"}, {Damage: 12}}},
	Cutthroat: {name: "Cutthroat", health: 14, plan: []Move{
		{Damage: 9, Front: true, Retreat: true}}},
	Ogre: {name: "Ogre", health: 46, fixedStart: true, plan: []Move{
		{Prepares: "raises its club"}, {Damage: 18, Front: true}}},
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

// Encounter is a set of enemies to fight.
type Encounter struct {
	Name    string
	Enemies []Enemy
}

// Practice is one enemy, to learn with.
var Practice = Encounter{"Practice", []Enemy{NewEnemy(Skeleton, Square{0, 0})}}

// Encounters are the fights in a run, in order.
var Encounters = []Encounter{
	{"Fight 1", []Enemy{NewEnemy(Skeleton, Square{0, 0}), NewEnemy(Archer, Square{0, 2})}},
	{"Fight 2", []Enemy{NewEnemy(Skeleton, Square{0, 0}), NewEnemy(Cutthroat, Square{0, 2}), NewEnemy(Archer, Square{1, 2})}},
	{"Fight 3", []Enemy{NewEnemy(Skeleton, Square{0, 0}), NewEnemy(Skeleton, Square{1, 0}), NewEnemy(Cutthroat, Square{0, 2})}},
	{"Fight 4", []Enemy{NewEnemy(Skeleton, Square{0, 0}), NewEnemy(Skeleton, Square{1, 0}), NewEnemy(Archer, Square{0, 2}), NewEnemy(Cutthroat, Square{1, 2})}},
	{"Fight 5", []Enemy{NewEnemy(Ogre, Square{0, 0}), NewEnemy(Skeleton, Square{1, 0}), NewEnemy(Archer, Square{0, 2})}},
}
