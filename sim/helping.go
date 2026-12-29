package sim

import "slices"

// Enemies can help each other, by taking hits for whoever's behind them, or with an aura that the
// others have for as long as they live. They can't while they're off balance or losing a turn.
// It's only a pause, and it holds until every enemy has acted, so it doesn't matter who's in front.

// canHelp is whether an enemy can do anything for the others, on the turn that's being worked out.
func (f *Fight) canHelp(e Enemy) bool {
	return f.ahead >= f.helpless(e)
}

// helpless is how many turns an enemy can't help for, counting this one. It looks at the grants
// themselves, because which of them count depends on this.
func (f *Fight) helpless(e Enemy) int {
	n := sumOf(f.grants, func(g grant) int {
		return countIf(g.on == e.num && g.aura.Kind(f.Catalog).listens(beforeAct), max(g.stacks, g.left))
	})
	return pick(e.reeling || e.idle, max(1, n), n)
}

// paused is whether an aura does nothing for now, because the enemy who's giving it can't help.
func (f *Fight) paused(g grant) bool {
	if g.left > 0 && g.left <= f.ahead { // it'll have run out by then
		return true
	}
	if g.until != untilDeath || g.on == You || g.on == g.from.enemy {
		return false
	}
	i := f.enemyNumbered(g.from.enemy)
	return i >= 0 && !f.canHelp(f.Enemies[i])
}

// holds is whether anything's keeping up an aura, even if it's paused.
func (f *Fight) holds(h heldAura) bool { return slices.ContainsFunc(f.grants, h.keptBy) }

// lookingAhead works something out as it'll be in some turns from now, when some enemies will be
// able to help again, and some auras will have run out.
func (f *Fight) lookingAhead(turns int, do func() int) int {
	was := f.ahead
	f.ahead = turns
	defer func() { f.ahead = was }()
	return do()
}

// noteIdle remembers who can't help as the enemies start to act. They recover one at a time, and it
// shouldn't matter who goes first.
func (f *Fight) noteIdle() {
	for i := range f.Enemies {
		f.Enemies[i].idle = !f.canHelp(f.Enemies[i])
	}
}

func (f *Fight) allRecover() {
	for i := range f.Enemies {
		f.Enemies[i].idle = false
	}
}
