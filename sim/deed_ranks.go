package sim

import (
	"cmp"
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

// span is the ranks that something reaches, whoever's in them. You don't aim it at anyone.
type span struct{ First, Last Rank }

var everyRank = span{0, Ranks - 1}

// fillRank reads one end of some ranks, which count from 1 in a file. A swap with only one
// keeps both ends the same.
func (g *given) fillRank(d *Deed, arg ActionArg) {
	if arg.Optional && !g.more() {
		return
	}
	what := map[string]string{"from_rank": "the first rank", "to_rank": "the last rank", "first_rank": "a rank", "second_rank": "another rank"}[arg.Key]
	q := quantityIn(g.next())
	g.reject(len(q.By) > 0 || q.Fixed < 1 || q.Fixed > Ranks, "%s needs %s, from 1 to %d", g.name, what, Ranks)
	at := Rank(q.Fixed - 1)
	switch arg.Key {
	case "to_rank":
		g.reject(d.Ranks.First > at, "%s needs the first rank before the last one", g.name)
		d.Ranks.Last = at
	case "second_rank":
		g.reject(d.Ranks.First == at, "swap needs two different ranks")
		d.Ranks.Last = at
	default:
		d.Ranks = span{at, at}
	}
}

func (s span) size() int { return int(s.Last-s.First) + 1 }

func (s span) String() string {
	switch s.size() {
	case 1:
		return fmt.Sprintf("rank %d", s.First+1)
	case 2:
		return fmt.Sprintf("ranks %d and %d", s.First+1, s.Last+1)
	}
	return fmt.Sprintf("ranks %d to %d", s.First+1, s.Last+1)
}

// in is everyone in those ranks. Find them before doing anything, because that could move them.
func (s span) in(f *Fight) []Subject {
	var all []Subject
	for at := s.First; at <= s.Last; at++ {
		if f.canAim(at) {
			all = append(all, f.whoIsAt(at))
		}
	}
	return all
}

// A trailing option applies to this deed only. Removing it before reading
// the ranks keeps swap(rank, option) unambiguous alongside swap(a, b).
func (g *given) allowImmobilized() bool {
	last := len(g.args) - 1
	if last < 0 || g.args[last] != lua.LString("allow_immobilized") {
		return false
	}
	g.args = g.args[:last]
	return true
}

func drags(f *Fight, _ Subject, m moment, _ Deed, _ int) { f.drag(m.rank(f)) }

// stepsPast retains the original swap's targeting and player
// movement checks. Only the enemies' immunity can be overridden.
func stepsPast(f *Fight, _ Subject, m moment, d Deed, _ int) {
	f.displace(m.rank(f), 0, EnemyMoved, d.Allow)
}

// moves goes a distance, and not to a rank. A push that doesn't say how far
// keeps its unnumbered sign and two-rank default.
func moves(f *Fight, _ Subject, m moment, d Deed, _ int) {
	switch {
	case d.Distance == 0:
		f.push(m.rank(f))
	case d.Do == "pull":
		f.moveBy(m.rank(f), -d.Distance, d.Allow)
	default:
		f.moveBy(m.rank(f), d.Distance, d.Allow)
	}
}

func sayMove(way string) wording {
	return func(_ *content, d Deed) string { return way + plural("rank")(int(cmp.Or(d.Distance, pushRanks))) }
}

// swaps follows the target even after earlier deeds moved it. Two
// different ranks look up who's there when it happens, and need no aim.
func swaps(f *Fight, _ Subject, m moment, d Deed, _ int) {
	if d.swapsRanks() {
		f.exchange(d.Ranks.First, d.Ranks.Last, d.Allow)
	} else {
		f.exchange(m.rank(f), d.Ranks.First, d.Allow)
	}
}

// swapsRanks is whether it was given two ranks, so it's for whoever's there.
func (d Deed) swapsRanks() bool { return d.Do == "swap" && d.Ranks.First != d.Ranks.Last }

func saySwap(_ *content, d Deed) string {
	if d.swapsRanks() {
		return "swap the enemies in " + d.Ranks.First.Place() + " and " + d.Ranks.Last.Place()
	}
	return "swap the target with the enemy in " + d.Ranks.First.Place()
}

// strikesRanks resolves each target’s hits before the next. If it’s from an aura,
// it isn't you hitting them.
func strikesRanks(f *Fight, _ Subject, m moment, d Deed, n int) {
	for _, who := range d.Ranks.in(f) {
		m.them = who
		f.blows(m, n, d.Times, d.Type)
	}
}

// appliesToRanks gives everyone in those ranks an aura. It isn't an attack.
func appliesToRanks(f *Fight, _ Subject, _ moment, d Deed, n int) { f.giveAuras(d.Ranks.in(f), d, n) }
