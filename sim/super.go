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
	c.Signs = append(c.Signs, in.signing().when(means(SignSuper), z.deeds)...)
}

// SuperAt is whether a card does something extra to whoever's in a rank.
func (f *Fight) SuperAt(card Card, at Rank) bool {
	return f.canAim(at) && slices.Contains(f.Kind(card).Range, at)
}

// sheltered is what's left of a hit on someone who's behind an enemy that takes hits for them.
// It's rounded up, so a hit always does something.
func (f *Fight) sheltered(who Enemy, n int) int { return n - n*min(f.shelter(who), 100)/100 }

// shelter is the percentage that takes off. If there are several, only the best one counts.
func (f *Fight) shelter(who Enemy) int {
	most := 0
	for _, e := range f.Enemies {
		if e.At < who.At {
			most = max(most, f.extra(e.num, Shelter))
		}
	}
	return most
}
