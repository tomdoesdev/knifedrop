package sim

import "fmt"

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

// damageRanks hits everyone in those ranks once, including in forecasts. If it's from an aura,
// it isn't you hitting them.
func damageRanks(g *given, to span, whom string) deed {
	q := g.amount("damage")
	return deed{reach: to.size(), blow: true, say: words("%d damage to "+whom, q), show: signs(SignDamaging, q), do: some(q, func(f *Fight, _ Subject, m moment, n int) {
		for _, who := range to.in(f) {
			f.reachedBy(m, who, n)
		}
	})}
}

func (f *Fight) reachedBy(m moment, who Subject, n int) {
	i := f.enemyNumbered(who)
	switch {
	case i < 0: // they died before it got to them
	case m.card:
		f.hit(f.Enemies[i].At, n)
	default:
		f.damage(f.Enemies[i].At, n, Physical)
	}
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
