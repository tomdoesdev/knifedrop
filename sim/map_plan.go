package sim

import (
	"cmp"
	"fmt"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// A level's map is a few columns of stops, with paths between them. Each column is for one sort of
// stop, so however you go, you meet the same number of elites and pass the same number of camps. A dungeon says how many of
// each in Lua, and which stops there could be.

// MapPlan is how to draw the map of one level.
type MapPlan struct {
	Steps  int // stops on the way to the stairs, not counting them
	Wide   int // the most stops side by side
	Paths  int // how many ways are drawn from one end to the other. They can share stops
	Fights int // how many of the steps are ordinary fights
	Elites int // and how many are elites
	Camps  int
	Mix    int // the chance in percent that an ordinary stop is the other sort
	Kin    int // the chance in percent that an elite is sure to share one of your classes

	LedBy []DelveCardID // the elites there could be

	Loud, Quiet       []stopWeight
	Elite, Camp, Down StopID
}

// stopWeight is a stop, and how likely it is.
type stopWeight struct {
	id     StopID
	weight int
}

// The sorts of column.
type sortOfStop int

const (
	quietStop sortOfStop = iota
	loudStop
	eliteStop
	campStop
)

// sorts is what each column's for, in order.
func (m MapPlan) sorts(v *delver) []sortOfStop {
	all := make([]sortOfStop, m.Steps)
	taken := make([]bool, m.Steps)
	put := func(i int, s sortOfStop) { all[i], taken[i] = s, true }
	for i := range m.Camps { // the last is just before the stairs
		put(m.Steps-1-i*(m.Steps/m.Camps), campStop)
	}
	left := m.Fights
	if left > 0 {
		put(0, loudStop)
		left--
	}
	free := m.free(taken)
	for i := range m.Elites { // spread out, so you have time to get ready for each
		put(free[(2*i+1)*len(free)/(2*m.Elites)], eliteStop)
	}
	free = m.free(taken)
	shuffled(v.luck(), free)
	for _, i := range free[:left] {
		put(i, loudStop)
	}
	return all
}

func (m MapPlan) free(taken []bool) []int {
	var all []int
	for i, is := range taken {
		if !is {
			all = append(all, i)
		}
	}
	return all
}

// drawMap makes a new one for this level.
func (v *delver) drawMap() {
	d := v.Delve
	m := d.Plan().Levels[d.Level-1].Map
	lanes := v.drawPaths(m)
	d.Travel = Travel{Stops: []Stop{{Lane: m.Wide / 2}}}
	at := make([]map[int]int, m.Steps) // which stop is in each lane
	for i, s := range m.sorts(v) {
		at[i] = map[int]int{}
		used := lanesIn(lanes, i)
		for n, id := range v.chooseStops(m, s, i, len(used)) {
			at[i][used[n]] = len(d.Stops)
			d.Stops = append(d.Stops, Stop{ID: id.ID, Guard: id.Guard, Column: i + 1, Lane: used[n]})
		}
	}
	stairs := len(d.Stops)
	d.Stops = append(d.Stops, Stop{ID: m.Down, Column: m.Steps + 1, Lane: m.Wide / 2})
	for _, path := range lanes {
		from := wayIn
		for i, lane := range path {
			d.join(from, at[i][lane])
			from = at[i][lane]
		}
		d.join(from, stairs)
	}
}

func (t *Travel) join(from, to int) {
	if s := &t.Stops[from]; !slices.Contains(s.Paths, to) {
		s.Paths = append(s.Paths, to)
		slices.Sort(s.Paths)
	}
}

func lanesIn(paths [][]int, step int) []int {
	var all []int
	for _, p := range paths {
		all = append(all, p[step])
	}
	return slices.Compact(slices.Sorted(slices.Values(all)))
}

// drawPaths is the lane each path is in at every step. No two ever cross, and there are always two or
// more to choose from.
func (v *delver) drawPaths(m MapPlan) [][]int {
	luck := v.luck()
	paths := make([][]int, m.Paths)
	for i := range paths { // they start spread out, from one side to the other
		paths[i] = []int{i * (m.Wide - 1) / (m.Paths - 1)}
	}
	for step := 1; step < m.Steps; step++ {
		least := 0
		for i, p := range paths {
			low, high := m.reach(paths, i, step)
			low = max(low, min(high, least))
			least = low + luck.IntN(high-low+1)
			paths[i] = append(p, least)
		}
	}
	return paths
}

// reach is the first and last lane that a path could go to next. The last path stays clear of the
// first, so they never all join up.
func (m MapPlan) reach(paths [][]int, i, step int) (low, high int) {
	from := paths[i][step-1]
	low, high = max(0, from-1), min(m.Wide-1, from+1)
	switch i {
	case 0:
		high = min(high, m.Wide-2)
	case len(paths) - 1:
		low = min(high, max(low, paths[0][step]+1))
	}
	return low, high
}

// chooseStops is what to put in one column.
func (v *delver) chooseStops(m MapPlan, s sortOfStop, step, n int) []Stop {
	var all []Stop
	if s == eliteStop {
		return v.chooseElites(m, n)
	}
	for range n {
		switch s {
		case campStop:
			all = append(all, Stop{ID: m.Camp})
		default:
			loud := (s == loudStop) != (step > 0 && v.chance(m.Mix))
			all = append(all, Stop{ID: v.oneStop(pickSort(loud, m.Loud, m.Quiet))})
		}
	}
	return all
}

// chooseElites avoids the same one twice in a column, if there are enough of them.
func (v *delver) chooseElites(m MapPlan, n int) []Stop {
	var all []Stop
	var left []DelveCardID
	for range n {
		if len(left) == 0 {
			left = m.LedBy
		}
		from := left
		kin := slices.DeleteFunc(slices.Clone(left), func(id DelveCardID) bool { return !v.CanLearnFrom(id.Kind().Classes) })
		if v.chance(m.Kin) && len(kin) > 0 {
			from = kin
		}
		led := pickOne(v.luck(), from)
		left = slices.DeleteFunc(slices.Clone(left), func(id DelveCardID) bool { return id == led })
		all = append(all, Stop{ID: m.Elite, Guard: led})
	}
	return all
}

func pickSort(loud bool, louds, quiets []stopWeight) []stopWeight {
	if loud {
		return louds
	}
	return quiets
}

func (v *delver) oneStop(from []stopWeight) StopID {
	total := 0
	for _, w := range from {
		total += w.weight
	}
	roll := v.luck().IntN(total)
	i := slices.IndexFunc(from, func(w stopWeight) bool {
		roll -= w.weight
		return roll < 0
	})
	return from[i].id
}

func readMapPlan(d *definition) MapPlan {
	d.need("steps", "wide", "paths", "fights", "camps", "loud", "quiet", "camp", "down")
	m := MapPlan{
		Steps: d.number("steps", 2), Wide: d.number("wide", 2), Paths: d.number("paths", 2), Fights: d.number("fights", 0),
		Elites: d.number("elites", 0), Camps: d.number("camps", 1), Mix: d.number("mix", 0), Kin: d.number("kin", 0), LedBy: ids[DelveCardID](d.list("led_by")),
		Loud: d.weights("loud"), Quiet: d.weights("quiet"), Elite: StopID(d.text("elite")), Camp: StopID(d.text("camp")), Down: StopID(d.text("down")),
	}
	switch {
	case m.Fights+m.Elites+m.Camps > m.Steps:
		d.fail("there are more fights, elites and camps than steps")
	case m.Elites > 0 && (m.Elite == "" || len(m.LedBy) == 0):
		d.fail("elites need led_by, and which stop they're at")
	case max(m.Mix, m.Kin) > 100:
		d.fail("mix and kin are percentages")
	}
	return m
}

// weights reads a table such as { fight = 3, vault = 1 }.
func (d *definition) weights(field string) []stopWeight {
	t, ok := d.get(field, lua.LTTable).(*lua.LTable)
	if !ok {
		return nil
	}
	var all []stopWeight
	t.ForEach(func(k, v lua.LValue) {
		number, _ := v.(lua.LNumber)
		n, exact := whole(number)
		if k.Type() != lua.LTString || !exact || n < 1 {
			d.fail("%s should be stops with how likely each is, such as { camp = 2 }", field)
			return
		}
		all = append(all, stopWeight{StopID(k.String()), n})
	})
	if len(all) == 0 {
		d.fail("%s needs at least 1 stop", field)
	}
	slices.SortFunc(all, func(a, b stopWeight) int { return cmp.Compare(a.id, b.id) }) // because Lua has no order
	return all
}

// checkMap makes sure that everything on a map exists.
func (c content) checkMap(m MapPlan) error {
	all := []StopID{m.Camp, m.Down}
	if m.Elites > 0 {
		all = append(all, m.Elite)
	}
	for _, w := range slices.Concat(m.Loud, m.Quiet) {
		all = append(all, w.id)
	}
	for _, id := range all {
		if _, ok := c.stops[id]; !ok {
			return fmt.Errorf("there's no delve_stop called %q", id)
		}
	}
	if !c.stops[m.Down].Down {
		return fmt.Errorf("%q doesn't go down", m.Down)
	}
	return c.checkElites(m)
}

func (c content) checkElites(m MapPlan) error {
	if err := c.haveDelveCards(m.LedBy...); err != nil {
		return err
	}
	for _, id := range m.LedBy {
		if len(c.delveCards[id].Classes) == 0 {
			return fmt.Errorf("%q needs classes to lead a fight", id)
		}
	}
	return nil
}
