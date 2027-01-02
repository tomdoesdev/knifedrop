package play

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/engine"
)

// A thing pairs a name with a physical identity. Keep the comparison
// separate from the words a player can use to point at a copy.
type thing struct {
	id         engine.ID
	name, look string
	die        *dieState // dice have rules that their printed names leave out
	more       string    // what else tells it apart, if you have to ask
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

// A reference keeps interchangeable copies until the legal commands
// decide which can be used. Omitted fields only match an empty place.
type reference []thing

func (r reference) matches(id engine.ID) bool {
	if r == nil {
		return id == 0
	}
	return slices.ContainsFunc(r, func(x thing) bool { return x.id == id })
}

// Find takes one copy when the caller needs a single identity.
func (l list) find(x any) (engine.ID, error) {
	ref, err := l.references(x)
	if err != nil {
		return 0, err
	}
	if err := interchangeable(fmt.Sprint(x), ref); err != nil {
		return 0, err
	}
	return ref[0].id, nil
}

// Only a name can refer to more than one copy. A place or an ID
// always means that particular object, even when it cannot be used.
func (l list) references(x any) (reference, error) {
	if n, ok := whole(x); ok {
		id, err := l.place(n)
		return reference{{id: id}}, err
	}
	s, ok := x.(string)
	if !ok {
		return nil, fmt.Errorf("say which of the %s by its name, its place or its #", l.what)
	}
	if strings.HasPrefix(s, "#") {
		id, err := l.exact(s)
		return reference{{id: id}}, err
	}
	return l.called(s)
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

// Called keeps all matches. A payment may need more than one of them.
func (l list) called(s string) ([]thing, error) {
	same := slices.DeleteFunc(slices.Clone(l.all), func(x thing) bool { return !x.called(s) })
	if len(same) == 0 {
		return nil, fmt.Errorf("there’s no %q in the %s. It has %s", s, l.what, l.names())
	}
	return same, nil
}

// Interchangeable asks for an exact reference if the choice matters.
func interchangeable(s string, same []thing) error {
	first := same[0]
	for _, x := range same[1:] {
		if x.look != first.look || !x.die.same(first.die) {
			return fmt.Errorf("%s fits more than one thing: %s. Say which", s, spoken(same))
		}
	}
	return nil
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
		l.all = append(l.all, thing{id: d.ID, name: d.Name, die: &dieState{owned: d}, more: diePlace(i)})
	}
	return l
}

func diePlace(i int) string { return fmt.Sprintf(" in place %d", i+1) }

func plain(all []engine.Condition) []engine.Condition {
	out := slices.Clone(all)
	for i := range out {
		out[i].ID = 0
	}
	return out
}

// DieState compares the permanent die and, in the tray, the current
// roll. Two identical faces can have different hold or ability options.
type dieState struct {
	owned engine.Die
	roll  engine.Roll
}

func (a *dieState) same(b *dieState) bool {
	if a == nil || b == nil {
		return a == b
	}
	x, y := &a.owned, &b.owned
	return sameRoll(a.roll, b.roll) && x.Name == y.Name && x.Binding == y.Binding &&
		x.Spent == y.Spent && x.Resting == y.Resting &&
		slices.EqualFunc(x.Faces[:], y.Faces[:], sameRoll) &&
		slices.EqualFunc(x.Explains, y.Explains, sameCondition)
}

// Physical IDs distinguish copies. Keep every other field, including
// the identities of marks and enchants even if their names coincide.
func sameRoll(a, b engine.Roll) bool {
	a.ID, a.Die, b.ID, b.Die = 0, 0, 0, 0
	return a == b
}

// Binding progress belongs to the die and can affect the next roll.
func sameCondition(a, b engine.Condition) bool {
	return a.Name == b.Name && a.Turns == b.Turns && a.Stacks == b.Stacks &&
		a.Harmful == b.Harmful && slices.Equal(a.Effects, b.Effects)
}

// Rolls are named by what they show. Two that show the same can still come
// from dice that do different things.
func rolls(b *engine.Combat) list {
	l := list{what: "rolls"}
	for _, r := range b.Rolls {
		x := thing{id: r.ID, name: engine.Shows(r), more: engine.Besides(r), die: &dieState{roll: r}}
		if i := slices.IndexFunc(b.Pool, func(d engine.Die) bool { return d.ID == r.Die }); i >= 0 {
			x.die.owned = b.Pool[i]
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
