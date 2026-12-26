package sim

import (
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// You can aim a card at anyone in the line. Some do something extra to whoever's standing in
// certain ranks, which is their super effective range.

// zone is the ranks a card is super effective in, and what else it does there.
type zone struct {
	ranks []Rank
	deeds []deed
}

const inRange = "in_range" // what a card also does to someone in its range

// has is whether a rank is one of them.
func (z zone) has(at Rank) bool { return slices.Contains(z.ranks, at) }

// name is how to say which ranks they are.
func (z zone) name() string {
	first, last := z.ranks[0]+1, z.ranks[len(z.ranks)-1]+1
	switch last - first {
	case 0:
		return fmt.Sprintf("rank %d", first)
	case 1:
		return fmt.Sprintf("ranks %d and %d", first, last)
	}
	return fmt.Sprintf("ranks %d to %d", first, last)
}

// positions describes the lit floor dots on a card. Use the fixed spaces
// in the enemy line, even if some of the spaces are empty.
func (z zone) positions() string {
	first, last := z.ranks[0]+1, z.ranks[len(z.ranks)-1]+1
	switch {
	case first == 1 && last == 2:
		return "the front two spots"
	case first == 3 && last == 4 && Ranks == 6:
		return "the middle two spots"
	case first == Ranks-2 && last == Ranks:
		return "the back three spots"
	case first == last:
		return fmt.Sprintf("enemy spot %d", first)
	}
	return fmt.Sprintf("enemy spots %d to %d", first, last)
}

// readZone reads both halves of it, if a card has one.
func (in *interpreter) readZone(d *definition) zone {
	if !d.has("range") && !d.has(inRange) {
		return zone{}
	}
	d.need("range", inRange)
	return zone{ranks: d.ranks("range"), deeds: in.onCard(d, in.readDeeds(d, inRange))}
}

// ranks reads the first and last of some ranks next to each other, counting from 1.
func (d *definition) ranks(field string) []Rank {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	first, last := rankIn(t, 1), rankIn(t, 2)
	if t.Len() != 2 || first < 1 || last < first {
		d.fail("%s should be the first and last rank, such as { 1, 2 }", field)
		return nil
	}
	var all []Rank
	for n := first; n <= last; n++ {
		all = append(all, Rank(n-1))
	}
	return all
}

// rankIn is one number in a list, or 0 if it isn't a rank.
func rankIn(t *lua.LTable, i int) int {
	v, _ := t.RawGetInt(i).(lua.LNumber)
	n, ok := whole(v)
	if !ok || n > Ranks {
		return 0
	}
	return n
}

// sayZone adds a card's range to what it says about itself.
func (in *interpreter) sayZone(d *definition, z zone, c *CardKind) {
	if z.ranks == nil {
		return
	}
	if !c.Targeted {
		d.fail("range needs something to aim at")
	}
	c.Range = z.ranks
	c.Super = fmt.Sprintf("Super effective in %s: %s", z.name(), use{deeds: z.deeds}.describe(d, &in.content, CardKind{}))
	extra := in.signing().when(means(SignSuper), z.deeds)
	c.Signs = append(c.Signs, extra...)
	if d.has("critical") {
		// Bind the lower caption to in_range alone. The same effect can
		// appear in both halves with different values.
		reader := descriptionReader{&CardKind{Signs: extra}, in.auras}
		reader.readTemplate(d, "critical")
		c.Critical = reader.Description
		c.Super = fmt.Sprintf("Critical effect in %s — %s", z.positions(), c.Critical.String())
	}
}

// SuperAt is whether a card does something extra to whoever's in a rank.
func (f *Fight) SuperAt(card Card, at Rank) bool {
	return f.canAim(at) && slices.Contains(f.Kind(card).Range, at)
}

// sheltered is what's left of a hit on someone who's behind an enemy that takes hits for them.
func (f *Fight) sheltered(who Enemy, n Sum) Sum {
	off := f.shelter(who, n.total())
	return n.with(Part{-min(off.N, n.total()), off.What})
}

// shelter is how much that takes off, and whose it is. If there are several, only the
// best one counts.
func (f *Fight) shelter(who Enemy, size int) Part {
	var most Part
	for _, e := range f.Enemies {
		if e.At >= who.At {
			continue
		}
		if off := f.asks(e.num, beforeHitBehind, f.about(who.num, size)); off.total() > most.N {
			most = Part{off.total(), fmt.Sprintf("the %s's %s", f.which(e.num), off.names())}
		}
	}
	return most
}

// inShelter is whether anyone in front of someone would take hits for them, however small.
func (f *Fight) inShelter(who Enemy) bool {
	return slices.ContainsFunc(f.Enemies, func(e Enemy) bool {
		return e.At < who.At && slices.ContainsFunc(f.Auras(e.num), func(a AuraOn) bool { return a.answers(beforeHitBehind) })
	})
}
