package sim

import "slices"

// An aura can keep up another one for as long as someone has it, such as giving you Fierce for
// however much your enemies are bleeding. How much is asked again whenever anyone's auras
// change, so it's always right, and nobody's told each time. The rest of the rules only see the
// aura that's kept up, the same as if anything else had given it.

// kept is what someone should have because of another of their auras.
type kept struct {
	heldAura
	by     AuraID
	stacks int
}

func (k kept) is(g grant) bool { return k.keptBy(g) && g.from.keeps && g.from.name == string(k.by) }

func (k kept) grant() grant {
	return grant{on: k.who, aura: k.id, from: source{name: string(k.by), keeps: true}, stacks: k.stacks}
}

// keepUp makes everyone have as much as they should of anything that's kept up.
func (f *Fight) keepUp() {
	if !slices.ContainsFunc(f.grants, func(g grant) bool { return g.from.keeps || g.aura.Kind(f.Catalog).keeps() }) {
		return
	}
	should := f.shouldKeep()
	f.grants = slices.DeleteFunc(f.grants, func(g grant) bool {
		return g.from.keeps && !slices.ContainsFunc(should, func(k kept) bool { return k.is(g) })
	})
	for _, k := range should {
		if i := slices.IndexFunc(f.grants, k.is); i >= 0 {
			f.grants[i] = k.grant() // where it was, so they stay in the same order
		} else {
			f.grants = append(f.grants, k.grant())
		}
	}
}

// shouldKeep leaves out whatever comes to nothing.
func (f *Fight) shouldKeep() []kept {
	var all []kept
	var asked []heldAura
	for _, g := range f.grants {
		h := heldAura{g.on, g.aura}
		if a := g.aura.Kind(f.Catalog); a.keeps() && !slices.Contains(asked, h) {
			asked = append(asked, h)
			all = append(all, f.keptUpBy(h, a)...)
		}
	}
	return all
}

// keptUpBy is everything one aura keeps up. If it keeps up the same thing for 2 reasons, they add up.
func (f *Fight) keptUpBy(h heldAura, a Aura) []kept {
	var all []kept
	for _, p := range a.parts {
		if p.keepsUp == "" || !p.only.counts(h.who.side()) {
			continue
		}
		m := reaction{aura: &a, part: &p}.told(moment{stacks: f.Stacks(h.who, h.id)})
		if n := p.howMuch(f, h.who, m); n > 0 {
			all = f.keepMore(all, kept{heldAura{h.who, p.keepsUp}, a.ID, n})
		}
	}
	return all
}

func (f *Fight) keepMore(all []kept, more kept) []kept {
	most := more.id.Kind(f.Catalog).MaxStacks
	if i := slices.IndexFunc(all, func(k kept) bool { return k.heldAura == more.heldAura }); i >= 0 {
		all[i].stacks = min(all[i].stacks+more.stacks, most)
		return all
	}
	more.stacks = min(more.stacks, most)
	return append(all, more)
}

func (a Aura) keeps() bool {
	return slices.ContainsFunc(a.parts, func(p part) bool { return p.keepsUp != "" })
}

// onEnemies is how much of an aura every enemy in the fight has between them.
func (f *Fight) onEnemies(id AuraID) int {
	return sumOf(f.Enemies, func(e Enemy) int { return f.Stacks(e.num, id) })
}

// turnsLeft is how many more turns someone has an aura for, or 0 if time doesn't end it.
func (f *Fight) turnsLeft(who Subject, id AuraID) int {
	a, _ := find(f.Auras(who), func(a AuraOn) bool { return a.ID == id })
	return a.Left
}
