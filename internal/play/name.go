package play

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/engine"
)

// A thing is something that a player can point at. Two things with the same
// look are the same to the player, so either will do.
type thing struct {
	id         engine.ID
	name, look string
	more       string // what else tells it apart, if you have to ask
}

// A list has things in the order they're shown, so a number can mean a place.
type list struct {
	what string
	all  []thing
}

func (x thing) String() string { return fmt.Sprintf("%s (#%d)", x.name+x.more, x.id) }

// Called says if this is what someone means by s: its name, or all that kdh says
// about it.
func (x thing) called(s string) bool {
	return x.id != 0 && (strings.EqualFold(x.name, s) || strings.EqualFold(x.name+x.more, s))
}

// Find reads a place, a name or a "#12".
func (l list) find(x any) (engine.ID, error) {
	if n, ok := whole(x); ok {
		return l.place(n)
	}
	s, ok := x.(string)
	if !ok {
		return 0, fmt.Errorf("say which of the %s by its name, its place or its #", l.what)
	}
	if strings.HasPrefix(s, "#") {
		return l.exact(s)
	}
	return l.named(s)
}

func (l list) place(n int) (engine.ID, error) {
	if n < 1 || n > len(l.all) || l.all[n-1].id == 0 {
		return 0, fmt.Errorf("there’s nothing at %d in the %s", n, l.what)
	}
	return l.all[n-1].id, nil
}

func (l list) exact(s string) (engine.ID, error) {
	n, err := strconv.Atoi(s[1:])
	id := engine.ID(n)
	if err != nil || n == 0 || !slices.ContainsFunc(l.all, func(x thing) bool { return x.id == id }) {
		return 0, fmt.Errorf("there’s no %s in the %s. It has %s", s, l.what, l.names())
	}
	return id, nil
}

func (l list) named(s string) (engine.ID, error) {
	same, err := l.called(s)
	if err != nil {
		return 0, err
	}
	return choose(s, same)
}

// Keep all copies for a payment, which may need more than one of them.
func (l list) called(s string) ([]thing, error) {
	same := slices.DeleteFunc(slices.Clone(l.all), func(x thing) bool { return !x.called(s) })
	if len(same) == 0 {
		return nil, fmt.Errorf("there’s no %q in the %s. It has %s", s, l.what, l.names())
	}
	return same, nil
}

// Choose takes the first if they all look the same, and asks if they don't.
func choose(s string, same []thing) (engine.ID, error) {
	for _, x := range same {
		if x.look != same[0].look {
			return 0, fmt.Errorf("%s fits more than one thing: %s. Say which", s, spoken(same))
		}
	}
	return same[0].id, nil
}

func (l list) names() string {
	there := slices.DeleteFunc(slices.Clone(l.all), func(x thing) bool { return x.id == 0 })
	if len(there) == 0 {
		return "nothing"
	}
	return spoken(there)
}

func spoken(all []thing) string {
	out := make([]string, len(all))
	for i, x := range all {
		out[i] = x.String()
	}
	return strings.Join(out, ", ")
}

func stacks(v engine.View) list {
	l := list{what: "stacks"}
	for i, r := range v.Stacks {
		l.all = append(l.all, thing{id: r.ID, name: r.Name, look: fmt.Sprint(i)})
	}
	return l
}

func belt(v engine.View) list {
	l := list{what: "belt"}
	for _, x := range v.Belt {
		l.all = append(l.all, thing{id: x.ID, name: x.Name, look: fmt.Sprint(x.Text, x.Remaining, x.Charges)})
	}
	return l
}

func cards(what string, cards []engine.Card) list {
	l := list{what: what}
	for _, c := range cards {
		l.all = append(l.all, thing{id: c.ID, name: c.Name, look: fmt.Sprintf("%+v", unmarked(c))})
	}
	return l
}

// Unmarked is a card without the numbers that only tell copies apart.
func unmarked(c engine.Card) engine.Card {
	c.ID, c.Explains = 0, plain(c.Explains)
	c.Upgrades = slices.Clone(c.Upgrades)
	for i := range c.Upgrades {
		c.Upgrades[i].ID = 0
	}
	return c
}

func gear(v engine.View) list {
	l := list{what: "gear"}
	for _, x := range v.Gear {
		id := x.ID
		x.ID = 0
		l.all = append(l.all, thing{id: id, name: x.Name, look: fmt.Sprintf("%+v", x)})
	}
	return l
}

// Foes are never the same, because each has its own place.
func foes(b *engine.Combat) list {
	l := list{what: "line of enemies"}
	for i, e := range b.Foes {
		l.all = append(l.all, thing{id: e.ID, name: e.Name, look: fmt.Sprint(i)})
	}
	return l
}

func dice(v engine.View) list {
	l := list{what: "dice"}
	for i, d := range v.Dice {
		l.all = append(l.all, thing{id: d.ID, name: d.Name, look: alike(d), more: fmt.Sprintf(" in place %d", i+1)})
	}
	return l
}

func plain(all []engine.Condition) []engine.Condition {
	out := slices.Clone(all)
	for i := range out {
		out[i].ID = 0
	}
	return out
}

// Alike is everything about a die apart from the numbers that only tell two
// dice apart. Each of its faces has those too.
func alike(d engine.Die) string {
	d.ID = 0
	text := faces(d)
	d.Faces, d.Explains = [6]engine.Roll{}, plain(d.Explains)
	return text + fmt.Sprintf("%+v", d)
}

// Rolls are named by what they show. Two that show the same can still come
// from dice that do different things.
func rolls(b *engine.Combat) list {
	l := list{what: "rolls"}
	for _, r := range b.Rolls {
		x := thing{id: r.ID, name: engine.Shows(r), more: engine.Besides(r)}
		if i := slices.IndexFunc(b.Pool, func(d engine.Die) bool { return d.ID == r.Die }); i >= 0 {
			x.look = fmt.Sprint(x.name, x.more, r.Face, r.AbilityValue, alike(b.Pool[i]))
		}
		l.all = append(l.all, x)
	}
	return l
}

// Several reads a list of different copies, such as the cards to redraw. The
// same name again means the next one like it.
func (l list) several(x any) ([]engine.ID, error) {
	all, ok := x.([]any)
	if !ok || len(all) == 0 {
		return nil, fmt.Errorf("list what you mean from the %s", l.what)
	}
	left := list{l.what, slices.Clone(l.all)}
	var out []engine.ID
	for _, one := range all {
		id, err := left.find(one)
		if err != nil {
			return nil, l.spent(one, err)
		}
		out = append(out, id)
		left.all[slices.IndexFunc(left.all, func(x thing) bool { return x.id == id })] = thing{} // the others keep their places
	}
	return out, nil
}

// Spent tells something that was already used from something that isn't there.
func (l list) spent(one any, err error) error {
	if _, missing := l.find(one); missing != nil {
		return err
	}
	return fmt.Errorf("%v is in your list more often than in the %s", one, l.what)
}
