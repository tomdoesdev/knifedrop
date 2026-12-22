package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Mood is what a pack is doing.
type Mood string

const (
	Asleep    Mood = "asleep"
	Wandering Mood = "wandering"
	Hunting   Mood = "hunting" // it knows you're here
)

const (
	noticeRange = 6  // how close you can get to someone awake, while the dungeon hasn't noticed you
	scent       = 4  // turns a pack can follow you without seeing you
	headStart   = 10 // steps away from you that the Keeper has to start
	KeeperPace  = 2  // steps he takes for each round you spend fighting
)

// Pack is some enemies who go around together. Touch one, and you fight them all.
type Pack struct {
	Fight int     `json:"fight"` // which of the run's fights this is, from 1
	At    []Point `json:"at"`    // where each of them is, with the leader first
	Mood  Mood    `json:"mood"`
	Goal  *Point  `json:"goal,omitempty"` // where it's going
	Cold  int     `json:"cold,omitempty"` // turns since it last saw you
	Seen  bool    `json:"seen,omitempty"` // you can see it
	Last  []Point `json:"last,omitempty"` // where you remember each of them sleeping. They might not be there any more
}

// Keeper is the owner of the dungeon, on his way to you.
type Keeper struct {
	At     Point `json:"at"`
	Behind int   `json:"behind,omitempty"` // turns until he follows you onto this floor
}

func (f *Floor) packAt(p Point) int {
	return slices.IndexFunc(f.Packs, func(k Pack) bool { return slices.Contains(k.At, p) })
}

// PackEnemies is who's in a pack.
func (r *Run) PackEnemies(p Pack) []Enemy { return r.fights[p.Fight-1] }

func (r *Run) packName(p Pack) string {
	var names []string
	for _, e := range r.PackEnemies(p) {
		names = append(names, e.Name())
	}
	return listed(names)
}

// alertness is how many attention levels the dungeon has reached. Each one makes
// every enemy notice you from further away.
func (r *Run) alertness() int { return r.Attention / LevelSize }

// NoticeRange is how close someone lets you get before they notice you.
func (r *Run) NoticeRange(m Mood) int {
	if m == Asleep {
		return r.alertness() // so at first, you can walk right up to them
	}
	return noticeRange + r.alertness()
}

// inDanger says whether anyone awake is in sight.
func (r *Run) inDanger() bool {
	k := r.Dungeon.Keeper
	return k != nil && k.Behind == 0 && r.CanSee(k.At) ||
		slices.ContainsFunc(r.Dungeon.Floor().Packs, func(p Pack) bool { return p.Seen && p.Mood != Asleep })
}

// pass gives everyone else some turns, unless one of them gets to you first.
func (r *Run) pass(turns int) {
	for range turns {
		r.Dungeon.Turn++
		for i := range r.Dungeon.Floor().Packs {
			if r.movePack(i); !r.Between() {
				return
			}
		}
		if r.moveKeeper(1); !r.Between() {
			return
		}
	}
}

// movePack gives one pack its turn.
func (r *Run) movePack(i int) {
	d, f := r.Dungeon, r.Dungeon.Floor()
	p := &f.Packs[i]
	sees := slices.ContainsFunc(p.At, func(at Point) bool {
		return r.inLine[f.Map.index(at)] && at.steps(d.At) <= r.NoticeRange(p.Mood)
	})
	switch {
	case sees:
		p.Cold = 0
		r.alert(p)
	case p.Mood == Hunting:
		if p.Cold++; p.Cold < scent {
			r.alert(p)
		}
	}
	switch {
	case p.Mood == Asleep, p.Mood == Wandering && d.Turn%2 == 0: // in no hurry
		return
	case p.Mood == Hunting && slices.ContainsFunc(p.At, func(at Point) bool { return at.steps(d.At) == 1 }):
		r.face(i)
		return
	case p.Goal == nil:
		p.Goal = r.somewhere()
	}
	open := func(q Point) bool {
		other := f.packAt(q)
		return walkable(f.Map.At(q)) && (other < 0 || other == i)
	}
	dir, ok := f.Map.toward(p.At[0], f.Map.distances(*p.Goal, open))
	if !ok || p.At[0] == *p.Goal {
		if p.Mood == Hunting {
			p.Mood = Wandering
			r.emit(Event{Kind: PackLost, Name: r.packName(*p)})
		}
		p.Goal = nil
		return
	}
	switch to := dir.From(p.At[0]); {
	case to == d.At:
		r.face(i)
	case open(to): // or someone's standing where it was going, so it waits
		p.follow(to)
	}
}

// follow moves the leader, and everyone else into the place of the one ahead. If
// it turns back on itself, it swaps places with them instead.
func (p *Pack) follow(to Point) {
	last := len(p.At) - 1
	if i := slices.Index(p.At, to); i >= 0 {
		last = i
	}
	copy(p.At[1:last+1], p.At[:last])
	p.At[0] = to
}

// alert tells a pack where you are.
func (r *Run) alert(p *Pack) {
	if p.Mood != Hunting {
		p.Mood = Hunting
		e := Event{Kind: PackAlerted}
		if slices.ContainsFunc(p.At, r.CanSee) {
			e.Name = r.packName(*p)
		}
		r.emit(e)
	}
	at := r.Dungeon.At
	p.Goal = &at
}

// rouse is for a noise that everyone nearby comes to look at.
func (r *Run) rouse(earshot int) {
	f := r.Dungeon.Floor()
	for i := range f.Packs {
		if p := &f.Packs[i]; p.At[0].steps(r.Dungeon.At) <= earshot {
			p.Cold = 0
			r.alert(p)
		}
	}
}

// somewhere picks a tile to wander to. It only depends on the run and the turn,
// so there's nothing extra to save.
func (r *Run) somewhere() *Point {
	m := r.Dungeon.Floor().Map
	luck := rand.New(rand.NewPCG(r.seed, 1<<32+uint64(r.Dungeon.Turn)))
	open := slices.DeleteFunc(m.points(), func(p Point) bool { return !walkable(m.At(p)) })
	return &open[luck.IntN(len(open))]
}

// face starts the fight with a pack.
func (r *Run) face(i int) {
	p := r.Dungeon.Floor().Packs[i]
	r.Dungeon.Facing = p.Fight
	r.beginFight(p.Fight)
}

// surprise gives you a free turn against anyone who was asleep.
func (r *Run) surprise() {
	f := r.Dungeon.Floor()
	i := slices.IndexFunc(f.Packs, func(p Pack) bool { return p.Fight == r.Dungeon.Facing })
	if f.Packs[i].Mood != Asleep {
		return
	}
	for j := range r.PackEnemies(f.Packs[i]) { // and not anyone the noise brought
		r.Fight.SetAura(r.Fight.Enemies[j].Subject(), Surprised, 1)
	}
	r.emit(Event{Kind: CaughtAsleep})
}

// clearPack is for when you've won.
func (r *Run) clearPack() {
	f := r.Dungeon.Floor()
	f.Packs = slices.DeleteFunc(f.Packs, func(p Pack) bool { return p.Fight == r.Dungeon.Facing })
	r.Dungeon.Facing = 0
}

// startHunt brings the Keeper in by the stairs furthest from you.
func (r *Run) startHunt() {
	d, m := r.Dungeon, r.Dungeon.Floor().Map
	far := m.distances(d.At, r.keeperCanCross)
	start, best := d.At, -1
	consider := func(p Point) {
		if n := far[m.index(p)]; n > best {
			start, best = p, n
		}
	}
	for _, stairs := range []byte{StairsUp, StairsDown} {
		if p, ok := m.find(stairs); ok {
			consider(p)
		}
	}
	if best < headStart {
		for _, p := range m.points() {
			if walkable(m.At(p)) {
				consider(p)
			}
		}
	}
	d.Keeper = &Keeper{At: start}
	r.emit(Event{Kind: HuntBegan})
}

// Nothing in his own dungeon stops him, except solid stone.
func (r *Run) keeperCanCross(p Point) bool {
	m := r.Dungeon.Floor().Map
	return m.contains(p) && m.At(p) != Wall
}

// KeeperSteps is how far he has to come.
func (r *Run) KeeperSteps() int {
	d, m := r.Dungeon, r.Dungeon.Floor().Map
	return d.Keeper.Behind + max(0, m.distances(d.At, r.keeperCanCross)[m.index(d.Keeper.At)])
}

// moveKeeper brings him closer. If he reaches you, that's the end.
func (r *Run) moveKeeper(steps int) {
	d := r.Dungeon
	if d == nil || d.Keeper == nil || r.Outcome != Ongoing {
		return
	}
	m, k := d.Floor().Map, d.Keeper
	for range steps {
		if k.Behind > 0 {
			if k.Behind--; k.Behind > 0 {
				continue
			}
			r.emit(Event{Kind: KeeperFollowed})
		} else if dir, ok := m.toward(k.At, m.distances(d.At, r.keeperCanCross)); ok {
			k.At = dir.From(k.At)
		}
		if k.At == d.At {
			r.emit(Event{Kind: Hunted})
			r.finish(Lost)
			return
		}
	}
}

// listed joins names, and counts any that are the same: "2 Skeletons and an Archer".
func listed(names []string) string {
	var parts []string
	for i, name := range names {
		if slices.Contains(names[:i], name) {
			continue
		}
		n := 0
		for _, other := range names {
			if other == name {
				n++
			}
		}
		if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %ss", n, name))
		} else {
			parts = append(parts, article(name))
		}
	}
	if len(parts) == 1 {
		return parts[0]
	}
	last := len(parts) - 1
	text := parts[0]
	for _, part := range parts[1:last] {
		text += ", " + part
	}
	return text + " and " + parts[last]
}
