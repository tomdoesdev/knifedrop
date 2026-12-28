package sim

import (
	"fmt"
	"slices"
)

// Rank is where an enemy stands in the line, seen from the side. 0 is the closest
// to you, and it's written as r1. Anyone past the last rank is waiting for room.
type Rank int

const (
	Ranks      = 6 // how many fit in the line
	FrontRanks = 2 // how many of those can hit you up close
	BackRanks  = 2 // and how many are far enough away to aim, or cast anything
	pushRanks  = 2 // so a push always gets someone out of the front
	mostRanked = 9 // counting everyone who's waiting
)

// nowhere is for someone who's died, so there's nobody to find there.
const nowhere Rank = -1

// Waiting is being too far back to do anything, or have anything done to you.
func (r Rank) Waiting() bool { return r >= Ranks }

// Front is close enough for an enemy to hit you up close.
func (r Rank) Front() bool { return r < FrontRanks }

// Back is far enough away for an Archer or a Mage to do anything.
func (r Rank) Back() bool { return r >= Ranks-BackRanks && !r.Waiting() }

// swept is whether an attack that hits several ranks, aimed at this one, also hits
// another. It reaches the rank on either side.
func (r Rank) swept(other Rank) bool {
	return !other.Waiting() && r-1 <= other && other <= r+1
}

// Place is how to say it to the player.
func (r Rank) Place() string { return fmt.Sprintf("rank %d", r+1) }

func (r Rank) String() string { return fmt.Sprintf("r%d", int(r)+1) }

func (r Rank) MarshalText() ([]byte, error) { return []byte(r.String()), nil }

func (r *Rank) UnmarshalText(b []byte) error {
	if len(b) == 2 && b[0] == 'r' && b[1] >= '1' && b[1] < '1'+mostRanked {
		*r = Rank(b[1] - '1')
		return nil
	}
	return fmt.Errorf("%q isn't a rank, such as r1", b)
}

func (f *Fight) enemyAt(r Rank) int {
	return slices.IndexFunc(f.Enemies, func(e Enemy) bool { return e.At == r })
}

// canAim is whether there's anyone in a rank you could aim at.
func (f *Fight) canAim(r Rank) bool { return f.enemyAt(r) >= 0 && !r.Waiting() }

// freeRank is where someone new would stand, if there's room: behind everyone
// else, or in the furthest gap if the line reaches the end. Some ranks can be out of
// bounds.
func freeRank(enemies []Enemy, shut func(Rank) bool) (at Rank, ok bool) {
	if behind := lastTaken(enemies) + 1; behind < Ranks && !shut(behind) {
		return behind, true
	}
	for at := Rank(Ranks - 1); at >= 0; at-- {
		if !shut(at) && !slices.ContainsFunc(enemies, func(e Enemy) bool { return e.At == at }) {
			return at, true
		}
	}
	return 0, false
}

// lastTaken is the furthest rank anyone's in, or -1 if nobody's in the line.
func lastTaken(enemies []Enemy) Rank {
	last := Rank(-1)
	for _, e := range enemies {
		if !e.At.Waiting() {
			last = max(last, e.At)
		}
	}
	return last
}

// getInPlace moves an enemy towards where its move works from, or into the line if it was
// waiting for room. If it can't get all the way, it gets as close as it can.
func (f *Fight) getInPlace(e *Enemy) {
	if f.staysPut(*e) {
		return
	}
	if e.At.Waiting() {
		f.stepIn(e)
		return
	}
	if at, free := f.closest(*e); free {
		f.moveTo(e, at)
		return
	}
	if !e.move().Back || !f.changePlaces(e) {
		f.tell(e.num, Event{Kind: EnemyWaited})
	}
}

// closest is the best free rank on the way to where an enemy wants to be, if there is one.
func (f *Fight) closest(e Enemy) (at Rank, ok bool) {
	return find(e.wayThere(), func(at Rank) bool { return f.enemyAt(at) < 0 && !f.claimed(at) })
}

// wayThere is every rank between an enemy and the end of the line it's heading for, with that
// end first.
func (e Enemy) wayThere() []Rank {
	var way []Rank
	if e.move().Back {
		for at := Rank(Ranks - 1); at > e.At; at-- {
			way = append(way, at)
		}
		return way
	}
	for at := range e.At {
		way = append(way, at)
	}
	return way
}

// changePlaces is for when there are no gaps. An enemy heading back swaps with the furthest
// one who's heading forward, or they'd block each other forever. It takes both their turns.
// Only the one heading back has to look, because it's closer to you, so it acts first.
func (f *Fight) changePlaces(e *Enemy) bool {
	if f.claimed(e.At) {
		return false
	}
	for _, at := range e.wayThere() {
		if i := f.enemyAt(at); i >= 0 && !f.claimed(at) && f.stepsForward(f.Enemies[i]) {
			f.Enemies[i].swapped = true
			f.swapInto(f.enemyNumbered(e.num), at)
			f.tell(e.num, Event{Kind: EnemyMoved, Target: at})
			return true
		}
	}
	return false
}

// stepsForward is whether an enemy would spend its turn heading for the front.
func (f *Fight) stepsForward(e Enemy) bool {
	_, loses := f.losesTurn(e)
	return e.Next().outOfPlace && e.move().Front && !e.reeling && !loses && !f.stuck(e)
}

// stepIn puts an enemy who was waiting in the line, if there's room.
func (f *Fight) stepIn(e *Enemy) {
	if at, free := freeRank(f.Enemies, f.claimed); free {
		e.At = at
		f.tell(e.num, Event{Kind: EnemyJoined, Target: at})
	}
}

// retreat moves an enemy behind everyone else.
func (f *Fight) retreat(e *Enemy) {
	if f.staysPut(*e) {
		return
	}
	others := slices.DeleteFunc(slices.Clone(f.Enemies), func(o Enemy) bool { return o.num == e.num })
	at, free := f.behind(others)
	if !free {
		f.tell(e.num, Event{Kind: EnemyWaited})
		return
	}
	f.moveTo(e, at)
}

// behind is somewhere to stand behind some others, which is never at the front. If the only
// gaps are there, there's nowhere.
func (f *Fight) behind(others []Enemy) (at Rank, ok bool) {
	if len(others) == 0 {
		return FrontRanks, true
	}
	at, free := freeRank(others, f.claimed)
	at = max(at, FrontRanks)
	taken := slices.ContainsFunc(others, func(o Enemy) bool { return o.At == at })
	return at, free && !taken
}

func (f *Fight) moveTo(e *Enemy, at Rank) {
	e.At = at
	f.tell(e.num, Event{Kind: EnemyMoved, Target: at})
}

// lineUp puts enemies in ranks, so they start in place. Anyone who has to be at the front goes
// first, and anyone who has to be at the back starts there, even if that leaves a gap.
func lineUp(cat *Catalog, ids []EnemyID) []Enemy {
	enemies := make([]Enemy, len(ids))
	next := Rank(0)
	put := func(which func(EnemyID) bool) {
		for i, id := range ids {
			if which(id) {
				enemies[i] = cat.NewEnemy(id, next)
				next++
			}
		}
	}
	put(func(id EnemyID) bool { return id.needsFront(cat) })
	put(func(id EnemyID) bool { return !id.needsFront(cat) && !id.needsBack(cat) })
	backers := slices.DeleteFunc(slices.Clone(ids), func(id EnemyID) bool { return !id.needsBack(cat) })
	next = max(next, Ranks-Rank(len(backers)))
	put(func(id EnemyID) bool { return id.needsBack(cat) })
	return enemies
}

// neverWaits gives someone the last rank, if they'd have had to wait for room.
func neverWaits(enemies []Enemy, id EnemyID) {
	waiting := slices.IndexFunc(enemies, func(e Enemy) bool { return e.ID == id && e.At.Waiting() })
	last := slices.IndexFunc(enemies, func(e Enemy) bool { return e.At == Ranks-1 })
	if waiting >= 0 && last >= 0 {
		enemies[last].At, enemies[waiting].At = enemies[waiting].At, enemies[last].At
	}
}

// needsFront is whether any of its attacks only work from the front.
func (id EnemyID) needsFront(cat *Catalog) bool {
	return slices.ContainsFunc(id.plan(cat), func(m Move) bool { return m.Front })
}

// needsBack is whether anything it does only works from the back. Nobody needs both.
func (id EnemyID) needsBack(cat *Catalog) bool {
	return slices.ContainsFunc(id.plan(cat), func(m Move) bool { return m.Back })
}

func (id EnemyID) plan(cat *Catalog) []Move { return lookup(cat.enemies, id, "enemy").plan }

// collide is pushing two enemies into each other.
func (f *Fight) collide(pushed, into Subject) {
	if into == You {
		return
	}
	for _, who := range []Subject{pushed, into} {
		if f.here(who) {
			f.happens(You, onCollide, f.about(who, 0))
		}
	}
}

// whoIsAt is the enemy in a rank, or You if nobody's in the line there.
func (f *Fight) whoIsAt(at Rank) Subject {
	if i := f.enemyAt(at); i >= 0 && !at.Waiting() {
		return f.Enemies[i].num
	}
	return You
}

// inLine is everyone who isn't waiting. It's for going through them when some might
// die on the way.
func (f *Fight) inLine() []Subject {
	return collect(f.Enemies, func(e Enemy) (Subject, bool) { return e.num, !e.At.Waiting() })
}
