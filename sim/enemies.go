package sim

import (
	"cmp"
	"fmt"
	"strings"
)

type EnemyID string

type Enemy struct {
	catalog *Catalog // resolves the plan even outside a fight
	ID      EnemyID
	At      Rank
	Health  int
	full    int     // the most health it can have, if its auras change that
	step    int     // where it is in its plan
	num     Subject // to tell it apart from others like it, once a fight starts
	stepSet bool    // its first step was chosen, not rolled
	acted   bool    // it has used up at least one step
	unsure  bool    // it needs to choose its next step
	broken  int     // how many of its attacks you've broken
	slowBy  int     // extra turns on each slow attack, from auras. It can be fewer
	swapped bool    // someone took its place this turn, which took its turn too
	idle    bool    // it couldn't help the others as they started to act, so it can't until they've finished
	worn    int     // damage that already counts towards breaking its next one
	clock
}

// Move is one step of an enemy's plan.
type Move struct {
	Damage   int
	Type     DamageType
	Front    bool   // can only be done from the front
	Back     bool   // can only be done from the back
	Prepares string // does no damage, but something else
	Turns    int    // how long it takes, if it's more than one
	Breaks   int    // how much damage breaks it before it lands, if it's slow
	WindsUp  string // what it looks like while you wait, if it's slow

	name      string // for enemies that choose
	onHurting hook   // anything else it does if damage gets through, or nil
	onLand    hook   // and what it does either way
	hits      []Deed // what those are made of, for its plan
	lands     []Deed
	text      string // what its scripts do, for the player

	outOfPlace bool // it has to move first, because the real move doesn't work from there
}

type enemyKind struct {
	name       string
	health     int
	plan       []Move                  // repeated in order
	fixedStart bool                    // always starts with the first step, instead of a random one
	choose     func(*Fight, Enemy) int // picks a step from the plan, instead of repeating it
	auras      []AuraStack             // it always has these
	onDeath    hook                    // what comes of it dying, or nil
	leaves     []Deed                  // and what that's made of
	debug      bool                    // it's only for tests
	worth      int                     // how much the others want to guard it. Nobody guards it at 0
}

// NewEnemy starts the enemy's clock from this catalog's plan, even
// when a preview needs the enemy before there is a fight.
func (cat *Catalog) NewEnemy(id EnemyID, at Rank) Enemy {
	e := Enemy{catalog: cat, ID: id, At: at}
	e.Health = e.kind().health
	e.begin()
	return e
}

func (id EnemyID) kind(cat *Catalog) enemyKind { return lookup(cat.enemies, id, "enemy") }

func (e Enemy) kind() enemyKind { return e.ID.kind(e.catalog) }

// Known says whether there's an enemy with this ID.
func (id EnemyID) Known(cat *Catalog) bool { _, ok := cat.enemies[id]; return ok }

// SetStep picks what the enemy does next, counting its plan from 1.
func (e *Enemy) SetStep(n int) error {
	if n < 1 || n > len(e.kind().plan) {
		return fmt.Errorf("a %s has steps 1 to %d, not %d", e.Name(), len(e.kind().plan), n)
	}
	e.step, e.stepSet = n-1, true
	e.begin()
	return nil
}

// Subject is for looking up its auras.
func (e Enemy) Subject() Subject { return e.num }

func (e Enemy) Name() string { return e.kind().name }

// MaxHealth counts whatever its auras add or take away.
func (e Enemy) MaxHealth() int { return cmp.Or(e.full, e.kind().health) }

// Leaves is what comes of it dying, or nothing.
func (e Enemy) Leaves() string {
	return strings.Join(e.catalog.landings(e.kind().leaves), ", ")
}

// move is what's on its clock.
func (e Enemy) move() Move { return e.kind().plan[e.step] }

// Next is what the enemy is busy with. One too far back for its move has to get
// into place, and its clock stops until it does.
func (e Enemy) Next() Move {
	m := e.move()
	if e.At.Waiting() || !m.worksFrom(e.At) {
		return Move{outOfPlace: true}
	}
	return m
}

func (m Move) worksFrom(at Rank) bool {
	return (!m.Front || at.Front()) && (!m.Back || at.Back())
}

// FromBack is whether it has to be at the back for what it's doing.
func (e Enemy) FromBack() bool { return e.move().Back }

// useStep moves on to the next step of its plan. An enemy that thinks waits
// until your turn starts, so it can see what you'll see.
func (e *Enemy) useStep() {
	e.acted = true
	if k := e.kind(); k.choose != nil {
		e.unsure = true
	} else {
		e.step = (e.step + 1) % len(k.plan)
		e.begin()
	}
}

// Name is the display name before the enemy enters a rank.
func (id EnemyID) Name(cat *Catalog) string { return id.kind(cat).name }
