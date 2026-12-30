package sim

import (
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// levels is how much of something there is. It's either one number, or a list of one for
// each level.
func (g *given) levels(what string) Levels {
	var all Levels
	v := g.next()
	list, ok := v.(*lua.LTable)
	g.reject(ok && !denseList(list), "%s needs a dense list of levels", g.name)
	g.reject(ok && list.Len() != len(all), "%s needs a number for each of %d levels", g.name, len(all))
	for i := range all {
		if ok {
			v = list.RawGetInt(i + 1)
		}
		all[i] = g.atLevel(v, what)
	}
	g.reject(all == (Levels{}), "%s needs %s, at some level", g.name, what)
	return all
}

func (g *given) atLevel(v lua.LValue, what string) int {
	n, ok := whole(v)
	g.reject(!ok || n < 0, "%s needs %s: a whole number, or a list of one for each level", g.name, what)
	return n
}

// bind reads the arguments prescribed by the operation. A fixed action
// happens once at every danger level.
func (a *rowAction) bind(g *given) rowDeed {
	r := rowDeed{rowAction: a, name: g.name, n: Levels{1, 1, 1}}
	switch {
	case a.on != "":
		r.aura = AuraID(g.id("an aura"))
		if g.more() {
			r.n = g.levels("stacks")
		}
		r.term = g.term()
	case a.needs == needsDie:
		r.die = g.diePart(a == rowDeeds["swap_die"])
	case a.unit != "":
		r.n = g.levels(a.unit)
	}
	g.finish()
	return r
}

// readRowDeeds reads a list of things that happen on the board.
func (in *interpreter) readRowDeeds(d *definition, list lua.LValue, field string) []rowDeed {
	var all []rowDeed
	for _, w := range d.writtenIn(list, field) {
		action, ok := rowDeeds[w.name]
		if !ok {
			d.fail("%s: %s is only for fights", field, w.name)
			return nil
		}
		r := action.bind(&given{written: w, L: d.L})
		in.checkRowDeed(d, r)
		in.checkDiePart(d, &r)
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
	d.reject(!ok, "there's no aura called %q", r.aura)
	d.reject(r.on == youHave && a.listens(beforeAct), "%s only works on enemies", r.aura)
}

// readRowList reads a list, and makes sure that everything in it means something there.
func (in *interpreter) readRowList(d *definition, field string, wrong func(rowDeed) bool) []rowDeed {
	all := in.readRowDeeds(d, d.get(field, lua.LTTable), field)
	d.refuseRow(field, all, wrong)
	return all
}

// readHappenings reads a list of what happens to you outside a fight. An aura has to
// outlast one, or you'd never have it.
func (in *interpreter) readHappenings(d *definition, field string) []rowDeed {
	all := in.readRowList(d, field, func(r rowDeed) bool { return r.notForPlayer() || r.needs != "" })
	if r, found := find(all, func(r rowDeed) bool { return r.on == youHave && !r.term.or(in.auras[r.aura].usual).Outlasts() }); found {
		d.fail("%s: %s would be gone before the next fight, because it doesn't say when it ends", field, r.aura)
	}
	return all
}

func (r rowDeed) notForPlayer() bool { return r.say == nil && r.needs != needsDie && r.on != youHave }

func (r rowDeed) notToACard() bool { return r.name != growing }

// doing is whether a list has a deed in it.
func doing(all []rowDeed, name string) bool {
	return slices.ContainsFunc(all, func(r rowDeed) bool { return r.name == name })
}

// readGains reads what each level after the first lets monsters do, as a list for each.
func (in *interpreter) readGains(d *definition) [][]rowDeed {
	t, ok := d.get("gains", lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	d.checkList(t, "gains")
	var all [][]rowDeed
	for i := range t.Len() {
		does := in.readRowDeeds(d, t.RawGetInt(i+1), "gains")
		d.reject(does == nil, `gains should be a list for each level, such as { { apply("gnawing") }, ... }`)
		d.refuseRow("gains", does, func(r rowDeed) bool { return r.on != theyHave })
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

// readFinds reads what happens at a stop. It's described as what you find there, so it can't be anything
// else.
func (in *interpreter) readFinds(d *definition, field string) []rowDeed {
	return in.readRowList(d, field, func(r rowDeed) bool { return r.found == nil })
}
