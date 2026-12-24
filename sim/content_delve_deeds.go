package sim

import (
	"cmp"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// levels is how much of something there is. It's either one number, or a list of one for
// each level.
func (g *given) levels(what string) Levels {
	var all Levels
	v := g.next()
	list, ok := v.(*lua.LTable)
	if ok && list.Len() != len(all) {
		g.fail("%s needs a number for each of %d levels", g.name, len(all))
	}
	for i := range all {
		if ok {
			v = list.RawGetInt(i + 1)
		}
		all[i] = g.atLevel(v, what)
	}
	if all == (Levels{}) {
		g.fail("%s needs %s, at some level", g.name, what)
	}
	return all
}

func (g *given) atLevel(v lua.LValue, what string) int {
	number, given := v.(lua.LNumber)
	n, ok := whole(number)
	if !given || !ok || n < 0 {
		g.fail("%s needs %s: a whole number, or a list of one for each level", g.name, what)
	}
	return n
}

// stacks is one, if it's left out.
func (g *given) stacks() Levels {
	if !g.more() {
		return Levels{1, 1, 1}
	}
	return g.levels("stacks")
}

// readRowDeeds reads a list of things that happen in the row.
func (in *interpreter) readRowDeeds(d *definition, list lua.LValue, field string) []rowDeed {
	var all []rowDeed
	for _, w := range d.writtenIn(list, field) {
		read, ok := rowDeeds[w.name]
		if !ok {
			d.fail("%s: %s is only for fights", field, w.name)
			return nil
		}
		g := &given{written: w, L: d.L}
		r := read(g)
		g.finish()
		r.name = w.name
		in.checkRowDeed(d, r)
		all = append(all, r)
	}
	return all
}

// checkRowDeed makes sure there's an aura to give you. Auras are always read first.
func (in *interpreter) checkRowDeed(d *definition, r rowDeed) {
	if r.aura == "" {
		return
	}
	a, ok := in.auras[r.aura]
	switch {
	case !ok:
		d.fail("there's no aura called %q", r.aura)
	case r.yours && a.losesTurn():
		d.fail("%s only works on enemies", r.aura)
	}
}

// readRowList reads a list, and makes sure that everything in it means something there.
func (in *interpreter) readRowList(d *definition, field string, wrong func(rowDeed) bool) []rowDeed {
	all := in.readRowDeeds(d, d.get(field, lua.LTTable), field)
	d.refuseRow(field, all, wrong)
	return all
}

func (r rowDeed) neverHappens() bool { return r.say == nil }
func (r rowDeed) neverStarts() bool  { return r.starts == nil }
func (r rowDeed) notAPower() bool    { return r.on == nil }

// readGains reads what each level after the first lets monsters do, as a list for each.
func (in *interpreter) readGains(d *definition) [][]rowDeed {
	t, ok := d.get("gains", lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var all [][]rowDeed
	for i := range t.Len() {
		does := in.readRowDeeds(d, t.RawGetInt(i+1), "gains")
		if does == nil {
			d.fail(`gains should be a list for each level, such as { { apply("gnawing") }, ... }`)
		}
		d.refuseRow("gains", does, func(r rowDeed) bool { return r.can == nil })
		all = append(all, does)
	}
	return all
}

// refuseRow is for deeds that mean nothing in a list.
func (d *definition) refuseRow(field string, all []rowDeed, wrong func(rowDeed) bool) {
	if r, found := find(all, wrong); found {
		d.fail("%s: %s can't be used here", field, r.name)
	}
}

// readNearby reads lists of deeds, each for a different kind of neighbour.
func (in *interpreter) readNearby(d *definition, field string, wrong func(who string, r rowDeed) bool) []nearby {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var all []nearby
	t.ForEach(func(k, v lua.LValue) {
		who := k.String()
		if k.Type() != lua.LTString || v.Type() != lua.LTTable {
			d.fail("%s should be lists, each for a kind of card, such as { treasure = { ... } }", field)
			return
		}
		does := in.readRowDeeds(d, v, field+"."+who)
		d.refuseRow(field+"."+who, does, func(r rowDeed) bool { return wrong(who, r) })
		all = append(all, nearby{who, does})
	})
	slices.SortFunc(all, func(a, b nearby) int { return cmp.Compare(a.who, b.who) }) // because Lua has no order
	return all
}

// noUseBeside is whether a deed does nothing to a kind of neighbour. Treasure can only be
// worth something else, and nothing can do that to a monster.
func noUseBeside(who string, r rowDeed) bool {
	switch DelveKind(who) {
	case Treasure:
		return r.near == nil || r.appraise == nil
	case Monsters, KeeperCard:
		return r.near == nil || r.appraise != nil
	}
	return r.near == nil
}

// noUseForEach is whether a deed does nothing for a kind of card, whatever's beside it.
func (k DelveCardKind) noUseForEach(r rowDeed) bool {
	switch {
	case k.fights():
		return r.each == nil || r.aura == ""
	case k.Kind == Treasure:
		return r.each == nil || r.appraise == nil
	}
	return r.each == nil || r.do == nil
}

// readFinds reads what happens at a stop on the map. It's described as what you find there,
// so it can't be anything else.
func (in *interpreter) readFinds(d *definition, field string, costs bool) []rowDeed {
	return in.readRowList(d, field, func(r rowDeed) bool { return r.found == nil || r.costly && !costs })
}
