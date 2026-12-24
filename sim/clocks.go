package sim

import "fmt"

// Every enemy has one attack on the clock, or something else it's busy with. A
// clock moves on as your turn ends, and whatever has run out lands. You can break
// an attack before then, or delay it, but a delayed one hits harder.

// MostTurns is the longest anything takes, unless you delay it.
const MostTurns = 4

// clock is how far an enemy has got with its move.
type clock struct {
	left    int  // turns until it lands, counting this one
	taken   int  // damage from hits since it started
	delays  int  // how many times you've delayed it
	reeling bool // you broke its last one, so it starts this one as time passes
}

// turns is how long a move takes. Most land the same turn.
func (m Move) turns() int { return max(1, m.Turns) }

// begin starts the clock for the step it's on.
func (e *Enemy) begin() { e.clock = clock{left: e.kind().plan[e.step].turns()} }

// SetClock picks how many turns are left until its move lands, counting this one.
func (e *Enemy) SetClock(n int) error {
	if most := e.move().turns(); n < 1 || n > most {
		return fmt.Errorf("that takes a %s from 1 to %d turns, not %d", e.Name(), most, n)
	}
	e.left, e.stepSet = n, true
	return nil
}

// ToBreak is how much more damage would break its attack, or 0 if nothing can.
func (e Enemy) ToBreak() int {
	if e.reeling || e.move().Breaks == 0 {
		return 0
	}
	return e.move().Breaks - e.taken
}

// Delays is how many times you've delayed what it's doing.
func (e Enemy) Delays() int { return e.delays }

// Reeling is having just had an attack broken.
func (e Enemy) Reeling() bool { return e.reeling }

// Lands is how many turns there are until its move lands, counting this one, or 0
// if nothing's on its clock. It can't know if there'll be room at the front.
func (f *Fight) Lands(e Enemy) int {
	if e.reeling || e.At.Waiting() {
		return 0
	}
	n := e.left
	if e.Next().advance {
		n++
	}
	if _, loses := f.losesTurn(e); loses {
		n++
	}
	return n
}

// Attack is how hard its move will hit when it lands.
func (f *Fight) Attack(e Enemy) int {
	if e.reeling {
		return 0
	}
	return f.damageFrom(e, e.move())
}

// PlannedDamage is how hard an enemy will hit if you end your turn now.
func (f *Fight) PlannedDamage(e Enemy) int {
	if f.Lands(e) != 1 {
		return 0
	}
	return f.Attack(e)
}

// Coming is how much all the enemies will hit for on each of the next few turns,
// starting with this one. Your block comes off this turn's, and never the ones after,
// because it fades. It only counts what's already on their clocks, because what
// they'll start after that isn't known.
func (f *Fight) Coming() []int {
	coming := make([]int, MostTurns)
	for _, e := range f.Enemies {
		if n := f.Lands(e); n > 0 && n <= len(coming) {
			coming[n-1] += f.Attack(e)
		}
	}
	coming[0] = max(0, coming[0]-f.Block)
	return coming
}

// debt is how much harder a move hits for being delayed. It's half as much again
// each time.
func (e Enemy) debt(m Move) int { return (m.Damage*e.delays + 1) / 2 }

// strain counts a hit towards breaking an attack.
func (f *Fight) strain(e *Enemy, n int) {
	if e.ToBreak() == 0 {
		return
	}
	if e.taken += n; e.ToBreak() > 0 {
		return
	}
	e.useStep()
	e.reeling = !f.Has(e.num, unshaken)
	f.tell(e.num, Event{Kind: EnemyBroken, Target: e.At, Text: unlessReeling(*e)})
	if !e.reeling {
		f.windsUp(e.num)
	}
	f.breathe(f.strength(You, secondWind))
}

// unlessReeling is what an enemy does instead, if breaking its attack didn't stop it.
func unlessReeling(e Enemy) string {
	if e.reeling {
		return ""
	}
	return "It starts again straight away"
}

// delay gives you another turn before a move lands.
func (f *Fight) delay(target Rank) {
	i := f.enemyAt(target)
	if i < 0 || f.Enemies[i].reeling {
		return
	}
	e := &f.Enemies[i]
	e.left++
	e.delays++
	f.tell(e.num, Event{Kind: EnemyDelayed, Amount: f.Attack(*e), Blocked: e.left})
}

// tick moves an enemy's clock on, and says if its move lands.
func (e *Enemy) tick() (lands bool) {
	e.left--
	return e.left == 0
}

// windsUp says that an enemy has started something slow.
func (f *Fight) windsUp(who Subject) {
	i := f.enemyNumbered(who)
	if i < 0 || f.Enemies[i].unsure || f.Enemies[i].move().turns() == 1 {
		return
	}
	f.tell(who, Event{Kind: EnemyWoundUp, Text: f.Enemies[i].move().WindsUp})
}
