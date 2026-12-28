package sim

import "fmt"

// Every enemy has one attack on the clock, or something else it's busy with. A
// clock moves on as your turn ends, and whatever has run out lands. You can break
// an attack before then, or delay it, but a delayed one hits harder.

// MostTurns limits a move's base duration and the forecast. Starting
// conditions and delays can put a hit beyond that forecast.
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
func (e *Enemy) begin() {
	m := e.move()
	more := e.extraWindup(m)
	e.clock, e.worn = clock{left: m.turns() + more, taken: e.worn}, 0
}

// extraWindup never turns a quick hit or a preparation into a slow attack.
func (e Enemy) extraWindup(m Move) int {
	if m.Damage > 0 && m.turns() > 1 {
		return max(1-m.turns(), e.slowBy)
	}
	return 0
}

// setPace works out how much slower someone's next attacks are, whenever their auras change.
// What they've already started keeps to its own time.
func (f *Fight) setPace(who Subject) {
	if i := f.enemyNumbered(who); i >= 0 {
		f.Enemies[i].slowBy = f.extra(who, ExtraTurns) - f.extra(who, FewerTurns)
	}
}

// SetClock picks how many turns are left until its move lands, counting this one.
func (e *Enemy) SetClock(n int) error {
	if most := e.move().turns(); n < 1 || n > most {
		return fmt.Errorf("that takes a %s from 1 to %d turns, not %d", e.Name(), most, n)
	}
	e.left, e.stepSet = n, true
	return nil
}

// ToBreak is how much more damage would break an enemy's attack, or 0 if nothing can. It's
// half as much again for each one you've already broken, so nobody can be stopped forever.
func (f *Fight) ToBreak(e Enemy) int {
	n := f.breaksAt(e)
	if n == 0 || e.reeling || e.unsure {
		return 0
	}
	return max(1, n+(n*e.broken+1)/2-e.taken)
}

// breaksAt is how much it takes the first time, or 0 if you can't.
func (f *Fight) breaksAt(e Enemy) int {
	m := e.move()
	if m.Breaks > 0 || !f.answered(beforeUnbreakable) {
		return m.Breaks
	}
	return f.asks(You, beforeUnbreakable, f.about(e.num, f.damageFrom(e, m))).total()
}

// Delays counts the extra turns added to the current move.
func (e Enemy) Delays() int { return e.delays }

// Reeling is having just had an attack broken.
func (e Enemy) Reeling() bool { return e.reeling }

// Lands is how many turns there are until its move lands, counting this one, or 0
// if nothing's on its clock. It can't know if there'll be room where it's going.
func (f *Fight) Lands(e Enemy) int {
	if e.reeling || e.At.Waiting() {
		return 0
	}
	if e.Next().outOfPlace { // which it can't do while it's stuck, whether or not it's losing turns
		return e.left + 1 + max(f.turnsLost(e), f.stuckFor(e))
	}
	return e.left + f.turnsLost(e)
}

// Attack is how hard its move will hit when it lands.
func (f *Fight) Attack(e Enemy) int {
	if e.reeling || f.willMiss(e) {
		return 0
	}
	return f.lookingAhead(max(0, f.Lands(e)-1), func() int { return f.damageFrom(e, e.move()) })
}

// PlannedDamage is how hard an enemy will hit if you end your turn now.
func (f *Fight) PlannedDamage(e Enemy) int {
	if f.Lands(e) != 1 {
		return 0
	}
	return f.Attack(e)
}

// Coming is how much all the enemies will hit for on each of the next few turns,
// starting with this one. This turn's is only what would get through to you, after
// everything that would stop some of it. The ones after are in full, because your block
// fades, and nobody knows how much breath you'll have. It only counts what's already on
// their clocks, because what they'll start after that isn't known.
func (f *Fight) Coming() []int { return f.PreviewTurn().Coming }

// Only future attacks are known in advance without running the turn.
func (f *Fight) laterAttacks() []int {
	coming := make([]int, MostTurns)
	for _, e := range f.Enemies {
		if n := f.Lands(e); n > 1 && n <= len(coming) {
			coming[n-1] += f.Attack(e)
		}
	}
	return coming
}

// debt is how much harder a move hits for being delayed. It's half as much again
// each time.
func (e Enemy) debt(m Move) int { return (m.Damage*e.delays + 1) / 2 }

// strain counts a hit towards breaking an attack.
func (f *Fight) strain(e *Enemy, n int) {
	left := f.ToBreak(*e)
	if left == 0 {
		return
	}
	if f.swinging && f.Shelter(*e).N == 0 {
		n += f.asks(You, beforeBreak, f.about(e.num, n)).total()
	}
	if e.taken += n; n >= left {
		f.breakAttack(e)
	}
}

func (f *Fight) breakAttack(e *Enemy) {
	m := f.about(e.num, f.damageFrom(*e, e.move()))
	e.broken++
	e.useStep()
	e.reeling = !f.stopped(e.num, beforeReeling)
	f.tell(e.num, Event{Kind: EnemyBroken, Target: e.At, Text: unlessReeling(*e)})
	if !e.reeling {
		f.windsUp(e.num)
	}
	f.dropGuard(e.num)
	f.happens(You, onBreak, m) // last, because it could kill them
}

// unlessReeling is what an enemy does instead, if breaking its attack didn't stop it.
func unlessReeling(e Enemy) string {
	if e.reeling {
		return ""
	}
	return "It starts its next move at once"
}

// delay gives you another turn before a move lands.
func (f *Fight) delay(target Rank) { f.delayMove(target, 1, "") }

// Charge delay debt only for turns actually added to the current move.
func (f *Fight) delayMove(target Rank, turns int, filter string) {
	i := f.enemyAt(target)
	if i < 0 || f.Enemies[i].reeling {
		return
	}
	e := &f.Enemies[i]
	if filter != "" && (filter == "preparation") != (e.move().Prepares != "") {
		return
	}
	e.left += turns
	e.delays += turns
	f.tell(e.num, Event{Kind: EnemyDelayed, Text: plural("turn")(turns), Amount: f.Attack(*e), Blocked: e.left})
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
