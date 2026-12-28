package sim

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

// span is the ranks that something reaches, whoever's in them. You don't aim it at anyone.
type span struct{ first, last Rank }

var everyRank = span{0, Ranks - 1}

// span reads two ranks, which count from 1 in a file.
func (g *given) span() span {
	first, last := g.rank("the first rank"), g.rank("the last rank")
	if first > last {
		g.fail("%s needs the first rank before the last one", g.name)
	}
	return span{first, last}
}

func (g *given) rank(what string) Rank {
	q := quantityIn(g.next())
	if len(q.by) > 0 || q.fixed < 1 || q.fixed > Ranks {
		g.fail("%s needs %s, from 1 to %d", g.name, what, Ranks)
	}
	return Rank(q.fixed - 1)
}

func (s span) size() int { return int(s.last-s.first) + 1 }

func (s span) String() string {
	switch s.size() {
	case 1:
		return fmt.Sprintf("rank %d", s.first+1)
	case 2:
		return fmt.Sprintf("ranks %d and %d", s.first+1, s.last+1)
	}
	return fmt.Sprintf("ranks %d to %d", s.first+1, s.last+1)
}

// in is everyone in those ranks. Find them before doing anything, because that could move them.
func (s span) in(f *Fight) []Subject {
	var all []Subject
	for at := s.first; at <= s.last; at++ {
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

// stepPastDeed retains the original swap's targeting and player
// movement checks. Only the enemies' immunity can be overridden.
func stepPastDeed(g *given) deed {
	allow := g.allowImmobilized()
	return deed{to: toThem, passes: true,
		do:  at(func(f *Fight, from Rank) { f.displace(from, 0, EnemyMoved, allow) }),
		say: words("swap it with the front enemy"), show: showing(SignSwapping)}
}

// moveDeed accepts a distance, not a rank index. The original push()
// keeps its unnumbered sign and two-rank default.
func moveDeed(g *given) deed {
	allow := g.allowImmobilized()
	if g.name == "push" && !g.more() && !allow {
		return deed{to: toThem, do: at((*Fight).push), say: words("push it back " + rankDistance(pushRanks)), show: showing(SignPushing)}
	}
	q := quantityIn(g.next())
	if len(q.by) > 0 || q.fixed < 1 || q.fixed >= Ranks {
		g.fail("%s needs a distance from 1 to %d ranks", g.name, Ranks-1)
	}
	delta, verb, sign := Rank(q.fixed), "push it back ", SignPushing
	if g.name == "pull" {
		delta, verb, sign = -delta, "pull it forward ", SignDragging
	}
	return deed{to: toThem, say: words(verb + rankDistance(q.fixed)), show: signs(sign, q),
		do: at(func(f *Fight, from Rank) { f.moveBy(from, delta, allow) })}
}

func rankDistance(n int) string {
	if n == 1 {
		return "1 rank"
	}
	return fmt.Sprintf("%d ranks", n)
}

// swap(rank) follows the target even after earlier deeds moved it. Two
// fixed ranks look up their occupants at resolution and need no aim.
func swapDeed(g *given) deed {
	allow := g.allowImmobilized()
	first := g.rank("a rank")
	if !g.more() {
		return deed{to: toThem, say: words("swap the target with the enemy in " + first.Place()), show: showing(SignSwapping),
			do: at(func(f *Fight, from Rank) { f.exchange(from, first, allow) })}
	}
	second := g.rank("another rank")
	if first == second {
		g.fail("swap needs two different ranks")
	}
	return deed{say: words("swap the enemies in " + first.Place() + " and " + second.Place()), show: showing(SignSwapping),
		do: func(f *Fight, _ Subject, _ moment) { f.exchange(first, second, allow) }}
}

// damageRanks resolves each target’s hits before the next. If it’s from an aura,
// it isn't you hitting them.
func damageRanks(g *given, to span, whom string) deed {
	q, times, t := g.amount("damage"), g.times(), g.ofType()
	return deed{reach: to.size(), blow: true, say: words("%d damage to "+whom, q), show: hitSigns(SignDamaging, q, times), do: some(q, func(f *Fight, _ Subject, m moment, n int) {
		for _, who := range to.in(f) {
			m.them = who
			f.blows(m, n, times, t)
		}
	})}
}

// hitsRanks is whether it damages everyone in some ranks, and not whoever you aim at.
func (d deed) hitsRanks() bool { return d.blow && d.reach > 0 }

// applyRanks gives everyone in those ranks an aura. It isn't an attack.
func applyRanks(g *given, to span, whom string) deed {
	it := g.gift()
	return deed{gives: it.aura, reach: to.size(), show: it.coins(theyHave),
		say: func(c *content, _ CardKind) string { return whom + it.named(c) },
		do:  some(it.n, func(f *Fight, _ Subject, _ moment, n int) { f.giveAuras(to.in(f), it, n) })}
}
