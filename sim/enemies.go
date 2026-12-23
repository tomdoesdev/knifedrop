package sim

import (
	"fmt"
)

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

func NewEnemy(id EnemyID, at Square) Enemy {
	e := Enemy{ID: id, At: at}
	e.Health = e.kind().health
	return e
}

func (e Enemy) kind() enemyKind { return lookup(loaded.enemies, e.ID, "enemy") }

// Known says whether there's an enemy with this ID.
func (id EnemyID) Known() bool { _, ok := loaded.enemies[id]; return ok }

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
	if m.Front && !e.At.Front() || e.At.Waiting() {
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
