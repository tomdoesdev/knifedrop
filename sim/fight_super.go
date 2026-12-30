package sim

import (
	"fmt"
	"slices"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

// You can aim a card at anyone in the line, unless it has only_ranks. Some do something extra to whoever's standing in
// certain ranks, which is their super effective range.

// zone is the ranks a card is super effective in, and what else it does there.
type zone struct {
	ranks []Rank
	deeds []Deed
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
	d.checkList(t, field)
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
	n, ok := whole(t.RawGetInt(i))
	return countIf(ok && n <= Ranks, n)
}

// sayZone adds a card's range to what it says about itself.
func (in *interpreter) sayZone(d *definition, z zone, c *CardKind) {
	if z.ranks == nil {
		return
	}
	d.reject(!c.Targeted, "range needs something to aim at")
	// The play closure keeps the real zone. Only advertise ranks with
	// a visible bonus, otherwise aiming would give away a hidden grant.
	text := (use{deeds: z.deeds}).describe(d, &in.content, CardKind{})
	if text != "" || d.has("critical") {
		c.Range = z.ranks
		c.Super = fmt.Sprintf("In %s: %s", z.name(), text)
	}
	extra := in.signing().when(means(SignSuper), z.deeds)
	c.Signs, c.Acts = append(c.Signs, extra...), append(c.Acts, in.signing().acts(SignSuper, z.deeds)...)
	if d.has("critical") {
		// Bind the lower caption to in_range alone. The same effect can
		// appear in both halves with different values.
		c.Critical = in.caption(d, "critical", &CardKind{Signs: extra})
		c.Super = fmt.Sprintf("In %s: %s", z.name(), c.Critical.String())
	}
}

const onlyRanks = "only_ranks" // where a card can be aimed, if it can't be aimed everywhere

// readOnlyRanks also makes sure that you're told, in the card's own sentence if it has one.
func readOnlyRanks(d *definition, c *CardKind) {
	c.OnlyRanks = d.ranks(onlyRanks)
	if c.OnlyRanks == nil {
		return
	}
	d.reject(!c.Targeted, "%s needs something to aim at", onlyRanks)
	d.reject(d.has("description") && !strings.Contains(d.text("description"), "{"+onlyRanks+"}"), "the description needs to say {%s}", onlyRanks)
	c.Text = fmt.Sprintf("only %s: %s", zone{ranks: c.OnlyRanks}.name(), c.Text)
}

const canTarget = "can_target" // who a card can be aimed at, if it doesn't work on everyone

func (in *interpreter) readCanTarget(d *definition, c *CardKind) {
	ask, name := in.script(d, canTarget, looks), d.what
	if ask == nil {
		return
	}
	d.reject(!c.Targeted || c.Sets(), "%s needs an enemy to aim at", canTarget)
	c.canTarget = func(f *Fight, at Rank) bool {
		yes, ok := ask(f, at).(lua.LBool)
		if !ok {
			panic(name + ", " + canTarget + ": it has to return true or false")
		}
		return bool(yes)
	}
}

// SuperAt is whether a card does something extra to whoever's in a rank.
func (f *Fight) SuperAt(card Card, at Rank) bool {
	return f.canAim(at) && slices.Contains(f.kind(card).Range, at)
}

// sheltered is what's left of a hit on someone who's being guarded, or who's behind an enemy that
// takes hits for them.
func (f *Fight) sheltered(who Enemy, n Sum) Sum {
	off := f.shelter(who, n.total())
	return n.with(Part{-min(off.N, n.total()), off.What})
}

// shelter is how much that takes off, and whose it is. If there are several, only the
// best one counts.
func (f *Fight) shelter(who Enemy, size int) Part {
	most := f.guardOn(who, size)
	for _, e := range f.Enemies {
		if e.At >= who.At || !f.canGuard(e) {
			continue
		}
		if off := f.asks(e.num, beforeHitBehind, f.about(who.num, size)); off.total() > most.N {
			most = Part{off.total(), fmt.Sprintf("the %s's %s", f.which(e.num), off.names())}
		}
	}
	return most
}

// Shelter is how much of a hit of 100 someone in front would take for them, and whose doing it
// is. It's nothing if nobody would.
func (f *Fight) Shelter(who Enemy) Part { return f.shelter(who, 100) }
