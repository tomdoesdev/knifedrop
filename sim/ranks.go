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
	FrontRanks = 2 // how many of those can reach you, and you them
	pushRanks  = 2 // so a push always gets someone out of the front
	mostRanked = 9 // counting everyone who's waiting
)

// nowhere is for someone who's died, so there's nobody to find there.
const nowhere Rank = -1

// Waiting is being too far back to do anything, or have anything done to you.
func (r Rank) Waiting() bool { return r >= Ranks }

// Front is close enough for an enemy to hit you up close.
func (r Rank) Front() bool { return r < FrontRanks }

// swept is whether an attack that hits several ranks, aimed at this one, also hits
// another. It reaches the rank on either side.
func (r Rank) swept(other Rank) bool {
	return !other.Waiting() && r-1 <= other && other <= r+1
}

// pushed is where a push would put someone, if there's anywhere to go.
func (r Rank) pushed() (to Rank, ok bool) {
	to = min(r+pushRanks, Ranks-1)
	return to, to != r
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

// tooFar is whether there's an enemy in a rank, but a card doesn't reach that many deep. An
// empty rank is never too far, because you can set something down in any of them.
func (f *Fight) tooFar(card CardKind, at Rank) bool {
	return card.Reach > 0 && f.canAim(at) && f.before(at) >= card.Reach
}

// before is how many enemies are closer to you than a rank. Gaps don't count.
func (f *Fight) before(target Rank) int {
	n := 0
	for _, e := range f.Enemies {
		if e.At < target {
			n++
		}
	}
	return n
}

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

// advance moves an enemy to the front, or into the line if it was waiting for
// room. If there isn't any, it stays put.
func (f *Fight) advance(e *Enemy) {
	if e.At.Waiting() {
		if at, free := freeRank(f.Enemies, f.claimed); free {
			e.At = at
			f.tell(e.num, Event{Kind: EnemyJoined, Target: at})
		}
		return
	}
	for at := range Rank(FrontRanks) {
		if f.enemyAt(at) < 0 && !f.claimed(at) {
			f.moveTo(e, at)
			return
		}
	}
	f.tell(e.num, Event{Kind: EnemyWaited})
}

// retreat moves an enemy behind everyone else.
func (f *Fight) retreat(e *Enemy) {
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

// lineUp puts enemies in ranks. Anyone who has to be at the front to attack goes
// first.
func lineUp(ids []EnemyID) []Enemy {
	enemies := make([]Enemy, len(ids))
	next := Rank(0)
	for _, front := range []bool{true, false} {
		for i, id := range ids {
			if id.needsFront() == front {
				enemies[i] = NewEnemy(id, next)
				next++
			}
		}
	}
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
func (id EnemyID) needsFront() bool {
	return slices.ContainsFunc(NewEnemy(id, 0).kind().plan, func(m Move) bool { return m.Front })
}
