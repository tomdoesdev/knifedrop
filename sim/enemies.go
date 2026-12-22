package sim

import "fmt"

type EnemyID string

const Skeleton EnemyID = "skeleton"

type Enemy struct {
	ID     EnemyID
	At     Square
	Health int
	step   int // where it is in its plan
}

// Move is one step of an enemy's plan.
type Move struct {
	Damage int
	Daze   bool // adds a Daze to your discard pile if any damage gets through
}

type enemyKind struct {
	name   string
	health int
	plan   []Move // repeated in order, starting from a random step
}

var enemyKinds = map[EnemyID]enemyKind{
	Skeleton: {name: "Skeleton", health: 18, plan: []Move{{Damage: 8}, {Damage: 8}, {Damage: 5, Daze: true}}},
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
	e.step = n - 1
	return nil
}

func (e Enemy) Name() string { return e.kind().name }

func (e Enemy) MaxHealth() int { return e.kind().health }

// Next is what the enemy will do when you end your turn.
func (e Enemy) Next() Move { return e.kind().plan[e.step] }
