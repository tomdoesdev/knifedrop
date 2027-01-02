package fight

import (
	"cmp"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
)

// A gift is an aura on its way to someone. Giver is the side it comes from,
// which decides when it counts down.
type gift struct {
	core.Request
	to, giver, source ID
	parent            int
}

// Grant gives an aura to someone who may already have it. One that's on its
// way out is never renewed. They get a new one.
func (t *Resolver) grant(g gift) error {
	list, def := t.auras(g.to), t.Pack.Auras[g.Aura]
	if !t.welcome(g.to, g.giver, g.Aura) {
		return nil
	}
	fresh := state.New(def, g.Amount, cmp.Or(g.Turns, def.Turns), g.giver)
	fresh.Fresh = g.giver != you || t.waking
	i := slices.IndexFunc(*list, func(a state.Aura) bool { return t.same(a, g.Aura) })
	if i >= 0 && def.Again != "apart" {
		renew(&(*list)[i], fresh, def)
		return t.given(g, (*list)[i], "grown")
	}
	fresh.Stacks = t.room(*list, g.Aura, fresh.Stacks)
	fresh.Copy = t.Copy(g.Aura)
	*list = append(*list, fresh)
	return t.given(g, fresh, "gained")
}

// Welcome says if someone can get an aura. Ones that are apart can run out of
// room. Any other can at least start its time again.
func (t *Resolver) welcome(to, giver ID, key string) bool {
	list, def := t.auras(to), t.Pack.Auras[key]
	if list == nil || def.Ends == "giver" && !t.mortal(giver) {
		return false
	}
	return def.Again != "apart" || t.room(*list, key, 1) > 0
}

// Mortal is a giver who can still die. Without one, something that ends with
// its giver would never end.
func (t *Resolver) mortal(id ID) bool { return id != you && t.alive(id) }

func (t *Resolver) given(g gift, a state.Aura, when string) error {
	h := held{g.to, a}
	return t.lifecycle(h, when, t.announce("aura", h, g.source, g.parent))
}

func (t *Resolver) same(a state.Aura, key string) bool {
	return a.Key == key && !t.ending[a.ID] && !t.currentAttack.leaving[a.ID]
}

// Room is how many of the new stacks fit beside those that are apart.
func (t *Resolver) room(list []state.Aura, key string, n int) int {
	most := t.Pack.Auras[key].Limit()
	for _, a := range list {
		if t.same(a, key) {
			most -= a.Stacks
		}
	}
	return max(0, min(n, most))
}

// Renew follows the aura's own choice. The count for "every" always goes on,
// or something slow that you keep renewing would never happen.
func renew(a *state.Aura, fresh state.Aura, def core.Aura) {
	if def.Again == "extend" {
		a.Turns = longer(a.Turns, fresh.Turns)
		return
	}
	if def.Again == "" {
		a.Stacks = min(def.Limit(), a.Stacks+fresh.Stacks)
	}
	if remaining(fresh) >= remaining(*a) {
		a.Turns, a.From, a.Fresh = fresh.Turns, fresh.From, fresh.Fresh
	}
}

// Longer adds turns. None means no limit, and that wins.
func longer(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return min(core.MaxTurns, a+b)
}

// Remaining compares time left in half turns. Yours ends at the start of a
// turn, and an enemy's after the enemies act. Getting an aura again never
// makes it shorter.
func remaining(a state.Aura) int {
	switch {
	case a.Turns == 0:
		return 1 << 30
	case a.From == you:
		return 2 * a.Turns
	case a.Fresh:
		return 2*a.Turns + 1
	}
	return 2*a.Turns - 1
}
