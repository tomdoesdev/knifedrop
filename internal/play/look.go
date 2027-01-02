package play

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/engine"
)

const perPage = 20

// Looks are what a player can ask to see in full, with the # of each thing.
var looks = map[string]func(*Table, engine.View) page{
	"hand": func(_ *Table, v engine.View) page {
		if v.Combat == nil {
			return nil
		}
		return copies(v.Combat.Hand)
	},
	"deck":    func(_ *Table, v engine.View) page { return copies(v.Deck) },
	"offers":  func(_ *Table, v engine.View) page { return copies(v.Offers) },
	"dice":    func(_ *Table, v engine.View) page { return pool(v) },
	"foes":    func(_ *Table, v engine.View) page { return lineup(v.Combat) },
	"gear":    func(_ *Table, v engine.View) page { return kit(v) },
	"stacks":  func(_ *Table, v engine.View) page { return rooms(v) },
	"choices": func(t *Table, v engine.View) page { return choices(t, v) },
}

func (t *Table) look(l line) (string, error) {
	what, _ := l.words["look"].(string)
	show, ok := looks[what]
	if !ok {
		return "", fmt.Errorf("you can look at: %s", strings.Join(slices.Sorted(maps.Keys(looks)), ", "))
	}
	n := 1
	if l.has("page") {
		if n, ok = whole(l.words["page"]); !ok || n < 1 {
			return "", fmt.Errorf("a page is a number from 1")
		}
	}
	return leaf(what, show(t, t.run.View()), n)
}

// Leaf is one page of a long list, with how to ask for the next.
func leaf(what string, all page, n int) (string, error) {
	if len(all) == 0 {
		return "Nothing in " + what + " now", nil
	}
	if n-1 > (len(all)-1)/perPage {
		return "", fmt.Errorf("there’s no page %d of %s", n, what)
	}
	from := (n - 1) * perPage
	to := min(from+perPage, len(all))
	out := slices.Clone(all[from:to])
	if to < len(all) {
		out.say(fmt.Sprintf("%d more. Next: {\"look\":%q,\"page\":%d}", len(all)-to, what, n+1))
	}
	return out.String(), nil
}

func tag(id engine.ID) string { return fmt.Sprintf("#%d ", id) }

// An offer that isn't a copy yet has no # that lasts.
func copies(all []engine.Card) (p page) {
	for i, c := range all {
		if c.ID > 0 {
			p.card(tag(c.ID), c)
		} else {
			p.card(fmt.Sprintf("%d ", i+1), c)
		}
		for j, x := range c.Upgrades {
			p.card(fmt.Sprintf("  Upgrade %d: ", j+1), x)
		}
	}
	return p
}

// Pool is every die in the fight, or only yours outside one.
func pool(v engine.View) (p page) {
	all := v.Dice
	if v.Combat != nil {
		all = v.Combat.Pool
	}
	for _, d := range all {
		p.say(tag(d.ID)+d.Name, showing(v.Combat, d), engine.DieOut(d), "faces "+faces(d))
		p.conditions("  ", d.Explains)
	}
	return p
}

func showing(b *engine.Combat, d engine.Die) string {
	if b == nil {
		return ""
	}
	var out []string
	for _, r := range b.Rolls {
		if r.Die == d.ID {
			out = append(out, fmt.Sprintf("shows %s (#%d)%s", engine.Face(r), r.ID, becomes(r)))
		}
	}
	return strings.Join(out, ", ")
}

// Becomes is what your ability would make of a roll.
func becomes(r engine.Roll) string {
	if r.AbilityValue == 0 {
		return ""
	}
	return fmt.Sprintf(", ability makes it %d", r.AbilityValue)
}

func faces(d engine.Die) string {
	var out []string
	for _, r := range d.Faces {
		out = append(out, engine.Face(r))
	}
	return strings.Join(out, ", ")
}

func lineup(b *engine.Combat) (p page) {
	if b == nil {
		return nil
	}
	for i, e := range b.Foes {
		e.Name = tag(e.ID) + e.Name
		p.foe(i+1, e)
	}
	return p
}

func kit(v engine.View) (p page) {
	for _, x := range v.Gear {
		p.say(tag(x.ID)+x.Name, x.Kind, drawn(x), seat(v, x), x.Text)
	}
	for _, b := range v.Containers {
		p.say(fmt.Sprintf("%s (%q)", b.Name, b.Key), size(b))
	}
	return p
}

func seat(v engine.View, x engine.Item) string {
	if len(v.Containers) == 0 {
		return ""
	}
	if x.Place.Container == "" {
		return "in your backpack, so it does nothing"
	}
	box := v.Container(x.Place.Container)
	if box.Slot {
		return "in " + box.Name
	}
	return fmt.Sprintf("in %s, column %d, row %d, turn %d", box.Name, x.Place.X+1, x.Place.Y+1, x.Place.Turn)
}

func size(b engine.Container) string {
	if b.Slot {
		return "holds one item"
	}
	return fmt.Sprintf("%d columns, %d rows: %s", b.Columns, b.Rows, drawing(b.Cells))
}

// Drawn is an item the way round that it is now. One cell needs no picture.
func drawn(x engine.Item) string {
	if len(x.Turns) == 0 || len(x.Turns[x.Place.Turn]) < 2 {
		return ""
	}
	return "shape " + drawing(x.Turns[x.Place.Turn])
}

// Drawing has one word for each row, as in Lua. A dot is a gap.
func drawing(s engine.Shape) string {
	var rows [][]byte
	for _, c := range s {
		for len(rows) <= c.Y {
			rows = append(rows, nil)
		}
		for len(rows[c.Y]) < c.X {
			rows[c.Y] = append(rows[c.Y], '.')
		}
		rows[c.Y] = append(rows[c.Y], '#')
	}
	wide := 0
	for _, r := range rows {
		wide = max(wide, len(r))
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = string(r) + strings.Repeat(".", wide-len(r))
	}
	return strings.Join(out, " ")
}

func rooms(v engine.View) (p page) {
	p.table(v)
	for i, r := range v.Stacks {
		if r.ID != 0 {
			p.say(fmt.Sprintf("Stack %d is %s", i+1, tag(r.ID)))
		}
	}
	return p
}

// Choices are all the legal moves, each with its own line to copy.
func choices(t *Table, v engine.View) (p page) {
	for _, c := range Offers(t.run) {
		p = append(p, Exact(c)+"  "+headline(v, c))
	}
	return p
}
