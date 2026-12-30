package sim

import "slices"

// A dungeon can say how tough each kind of fight is, such as making the small ones harder. The rules
// only pick which fights it means. Lua says which auras everyone in them gets, so you can always see
// that they have them, and why.

// FightKind is some of a dungeon's fights, and what every enemy in them starts with.
type FightKind struct {
	Name     string
	from, to int  // how much danger, and 0 means any
	after    int  // only once you've won this many ordinary fights
	keeper   bool // it's only for the Keeper. No other kind ever is
	gives    []rowDeed
}

func (in *interpreter) readFights(d *definition) []FightKind {
	var all []FightKind
	for _, t := range d.records("fights", "fight") {
		if t.blank() { // an empty list, such as when every setting is turned off
			continue
		}
		t.need("name", "gives")
		k := FightKind{Name: t.text("name"), from: t.number("from", 1), to: t.number("up_to", 1), after: t.number("after", 0), keeper: t.flag("keeper"),
			gives: in.readRowList(t, "gives", func(r rowDeed) bool { return r.name != "apply" })}
		t.reject(k.keeper && k.from+k.to > 0, "from and up_to are how much danger, so they aren't for the Keeper")
		t.reject(k.to > 0 && k.to < k.from, "up_to can't be less than from")
		t.finish()
		all = append(all, k)
	}
	return all
}

func (k FightKind) means(c Clash, fought int) bool {
	if k.keeper || c.Keeper {
		return k.keeper && c.Keeper
	}
	return fought >= k.after && c.Danger >= k.from && (k.to == 0 || c.Danger <= k.to)
}

// toughen gives everyone who's there what their kind of fight does. Whoever joins later doesn't get it.
func (m *muster) toughen(fought int) {
	for _, k := range m.d.plan().Fights {
		if !k.means(m.Clash, fought) {
			continue
		}
		cat := m.d.Catalog
		auras := project(k.gives, func(r rowDeed) AuraStack { return r.gives(r.n.At(1), k.Name) })
		for i := range m.Auras {
			m.Auras[i] = append(m.Auras[i], slices.Clone(auras)...)
		}
		if names := stackedUp(cat, auras); names != "" {
			m.because("%s. Every enemy has %s: %s", k.Name, names, does(cat, auras, theyHave))
		}
	}
}

// setHealth works out the most health an enemy can have, whenever its auras change. If that goes up,
// it gets the difference. If it goes down, it only loses what it no longer has room for.
func (f *Fight) setHealth(who Subject) {
	i := f.enemyNumbered(who)
	if i < 0 {
		return
	}
	e := &f.Enemies[i]
	usual, before := e.kind().health, e.MaxHealth()
	e.full = max(1, usual+percentOf(usual, f.extra(who, MaxHealthGained))-usual*min(f.extra(who, MaxHealthLost), 100)/100)
	switch {
	case e.full > before:
		e.Health += e.full - before
	case e.full < before:
		e.Health = min(e.Health, e.full)
	}
}
