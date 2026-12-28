package sim

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// An enemy can guard another. It picks whoever's worth the most, which each enemy says for itself.
// The guard goes for good once it's defeated, off balance or losing a turn, and it has to guard them
// all over again. That's how it differs from help that only pauses, which helping.go explains.

// guarding is one enemy guarding another.
type guarding struct{ by, who Subject }

// guards is everyone who's being guarded now.
func (f *Fight) guards() []guarding {
	var all []guarding
	for _, g := range f.grants {
		if g.until == untilGuard && g.from.enemy != You && g.left != expired {
			all = append(all, guarding{g.from.enemy, g.on})
		}
	}
	return all
}

// ward is who an enemy would guard, or You if there's nobody. It never picks someone who already has
// a guard, or who's guarding it.
func (f *Fight) ward(by Subject, now []guarding) Subject {
	var could []Enemy
	for _, e := range f.Enemies {
		taken := slices.ContainsFunc(now, func(g guarding) bool { return g.who == e.num || g == guarding{e.num, by} })
		if e.num != by && !e.At.Waiting() && e.kind().worth > 0 && !taken {
			could = append(could, e)
		}
	}
	if len(could) == 0 {
		return You
	}
	return slices.MinFunc(could, func(a, b Enemy) int {
		return cmp.Or(cmp.Compare(b.kind().worth, a.kind().worth), cmp.Compare(a.Health, b.Health), cmp.Compare(a.At, b.At))
	}).num
}

func (f *Fight) guard(by Subject, it gift, stacks int) {
	if who := f.ward(by, f.guards()); who != You {
		f.giveAura(who, it.aura, stacks, it.term)
	}
}

// dropGuard ends whatever an enemy's guarding, if something's stopped it.
func (f *Fight) dropGuard(who Subject) {
	i := f.enemyNumbered(who)
	if i < 0 || f.canHelp(f.Enemies[i]) {
		return
	}
	f.endAuras(giverStopped, true, func(g grant) bool { return g.from.enemy == who && g.until == untilGuard })
}

// guardOn is how much of a hit on someone their own auras stop, and whose doing it is.
func (f *Fight) guardOn(who Enemy, size int) Part {
	off := f.asks(who.num, beforeHit, f.about(who.num, size))
	if off.total() <= 0 {
		return Part{}
	}
	all := f.guards()
	i := slices.IndexFunc(all, func(g guarding) bool { return g.who == who.num })
	if i < 0 {
		return Part{off.total(), "its " + off.names()}
	}
	return Part{off.total(), fmt.Sprintf("the %s's %s", f.which(all[i].by), off.names())}
}

// WillGuard is who an enemy's about to guard, or nothing. Whoever acts before it could guard
// someone first.
func (f *Fight) WillGuard(e Enemy) string {
	if !f.plansGuard(e) {
		return ""
	}
	now := f.guards()
	for _, o := range slices.SortedFunc(slices.Values(f.Enemies), func(a, b Enemy) int { return cmp.Compare(a.At, b.At) }) {
		if o.At < e.At && f.plansGuard(o) && f.Lands(o) == 1 {
			now = append(now, guarding{o.num, f.ward(o.num, now)})
		}
	}
	if who := f.ward(e.num, now); who != You {
		return f.which(who)
	}
	return ""
}

func (f *Fight) plansGuard(e Enemy) bool {
	return f.Lands(e) > 0 && slices.ContainsFunc(e.move().lands, func(d deed) bool { return d.wards })
}

// endsWithGuard makes sure that stopping an enemy ends its guard.
func endsWithGuard(it gift) func(*content) error {
	return func(c *content) error {
		if a, ok := c.auras[it.aura]; ok && it.term.or(a.usual).Until != untilGuard {
			return errors.New(`guard needs an aura with ends = "guard"`)
		}
		return nil
	}
}

func canGuard(L *lua.LState) int {
	f, can := self(L), false
	if who, ok := subject(L, 2); ok {
		can = f.ward(who, f.guards()) != You
	}
	L.Push(lua.LBool(can))
	return 1
}

func isGuarding(L *lua.LState) int {
	who, ok := subject(L, 2)
	L.Push(lua.LBool(ok && slices.ContainsFunc(self(L).guards(), func(g guarding) bool { return g.by == who })))
	return 1
}
