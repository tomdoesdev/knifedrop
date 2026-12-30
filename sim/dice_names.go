package sim

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// DieRef names a die by what you can see, such as 5, or 5:jagged. If two that aren't the same would still have the
// same name, it can end with the die's number, such as 5#12.
type DieRef struct {
	Shows int
	With  []string // enchantments that are working on it, or what kind it is
	Num   int
}

var dieRef = regexp.MustCompile(`^(\d+)((?::[a-z][a-z0-9_]*)*)(?:#(\d+))?$`)

// ReadDieRef reads the name of a die.
func ReadDieRef(text string) (DieRef, error) {
	m := dieRef.FindStringSubmatch(text)
	if m == nil {
		return DieRef{}, fmt.Errorf("%q isn't a die. Write what it shows, such as 5, or 5:jagged", text)
	}
	r := DieRef{With: splitNames(m[2])}
	r.Shows, _ = strconv.Atoi(m[1])
	r.Num, _ = strconv.Atoi(m[3])
	return r, nil
}

func splitNames(text string) []string {
	return slices.DeleteFunc(strings.Split(text, ":"), func(s string) bool { return s == "" })
}

func (r DieRef) String() string {
	text := strings.Join(append([]string{strconv.Itoa(r.Shows)}, r.With...), ":")
	if r.Num > 0 {
		text += fmt.Sprintf("#%d", r.Num)
	}
	return text
}

// MarshalJSON is only a number, if that's all it needs.
func (r DieRef) MarshalJSON() ([]byte, error) {
	if len(r.With) == 0 && r.Num == 0 {
		return json.Marshal(r.Shows)
	}
	return json.Marshal(r.String())
}

func (r *DieRef) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) != nil {
		text = string(data)
	}
	var err error
	*r, err = ReadDieRef(text)
	return err
}

func (r DieRef) fits(d Die) bool {
	return d.Shows == r.Shows && (r.Num == 0 || r.Num == d.Num) && !slices.ContainsFunc(r.With, func(name string) bool {
		return string(d.Kind) != name && !slices.Contains(d.Working(), EnchantmentID(name))
	})
}

// FindDice finds dice by name, in the same order. If a few of them fit, it's the one with the fewest enchantments.
func (f *Fight) FindDice(refs []DieRef) ([]int, error) {
	var nums []int
	for _, r := range refs {
		d, ok := f.findDie(r, nums)
		if !ok {
			return nil, fmt.Errorf("you don't have a die for each of %v. You have %s", refs, f.diceSay(f.Dice))
		}
		nums = append(nums, d.Num)
	}
	return nums, nil
}

func (f *Fight) findDie(r DieRef, used []int) (Die, bool) {
	return find(plainestFirst(f.Dice), func(d Die) bool { return r.fits(d) && !slices.Contains(used, d.Num) })
}

// plainestFirst is so that nothing uses up a special die when another would do.
func plainestFirst(dice []Die) []Die {
	return slices.SortedStableFunc(slices.Values(dice), func(a, b Die) int { return cmp.Compare(len(a.On), len(b.On)) })
}

// NameDice is the shortest name for each of some dice that finds the same ones again.
func (f *Fight) NameDice(nums []int) []DieRef {
	dice, _ := f.chosenDice(nums)
	var refs []DieRef
	for i, d := range dice {
		refs = append(refs, f.nameDie(d, nums[:i]))
	}
	return refs
}

// FindUnpaid finds a die by name that isn't one of these.
func (f *Fight) FindUnpaid(paid []int, r DieRef) (int, error) {
	d, ok := f.findDie(r, paid)
	if !ok {
		return 0, fmt.Errorf("you don't have a die for %v, apart from any you're paying with. You have %s", r, f.diceSay(f.Dice))
	}
	return d.Num, nil
}

// NameUnpaid is the name of the die that a command enchants, if there is one.
func (f *Fight) NameUnpaid(c Command) *DieRef {
	d, ok := find(f.Dice, func(d Die) bool { return d.Num == c.Die })
	if !ok {
		return nil
	}
	return new(f.nameDie(d, c.Dice))
}

func (f *Fight) nameDie(d Die, used []int) DieRef {
	short := DieRef{Shows: d.Shows}
	full := DieRef{Shows: d.Shows, With: project(d.Working(), func(id EnchantmentID) string { return string(id) })}
	for _, r := range []DieRef{short, full} {
		// One that only looks the same could be a different die next turn.
		if found, _ := f.findDie(r, used); found.Num == d.Num {
			return r
		}
	}
	return DieRef{Shows: d.Shows, Num: d.Num}
}

func (f *Fight) diceSay(dice []Die) string {
	return strings.Join(project(dice, func(d Die) string { return d.says(f.Catalog) }), ", ")
}

// ReadOwnDie reads one of your own dice, such as plain_die:jagged:wolf@6. A number after @ is the side it goes on.
func ReadOwnDie(text string) (OwnDie, error) {
	names := strings.Split(text, ":")
	o := OwnDie{Kind: DieKindID(names[0])}
	for _, name := range names[1:] {
		id, at, onSide := strings.Cut(name, "@")
		e := Enchanted{ID: EnchantmentID(id)}
		if onSide {
			var err error
			if e.Side, err = strconv.Atoi(at); err != nil || e.Side < 1 {
				return o, fmt.Errorf("%q should end with the side it goes on, from 1 to %d", name, dieSides)
			}
		}
		o.Enchantments = append(o.Enchantments, e)
	}
	return o, nil
}

// String is the other way round.
func (o OwnDie) String() string {
	text := string(o.Kind)
	for _, e := range o.Enchantments {
		text += ":" + string(e.ID)
		if e.Side > 0 {
			text += "@" + strconv.Itoa(e.Side)
		}
	}
	return text
}

// called is what to call one of your dice, with everything you've added.
func (o OwnDie) called(cat *Catalog) string {
	name := o.Kind.kind(cat).Name
	if len(o.Enchantments) == 0 {
		return name
	}
	added := project(o.Enchantments, func(e Enchanted) string {
		n := e.ID.kind(cat).Name
		if e.Side > 0 {
			n += fmt.Sprintf(" on side %d", e.Side)
		}
		return n
	})
	return fmt.Sprintf("%s (%s)", name, strings.Join(added, ", "))
}

// Lendable is one of your own dice that you could borrow.
type Lendable struct {
	Own  int    `json:"own"` // which it is, from 1
	Name string `json:"name"`
	Net  DieNet `json:"net"`
}

// Lendables is every different one, or nothing if they're all the same.
func (f *Fight) Lendables() []Lendable {
	return collect(f.waysToBorrow(), func(c Command) (Lendable, bool) {
		if c.To == 0 {
			return Lendable{}, false
		}
		own := f.yours()[c.To-1]
		return Lendable{c.To, own.called(f.Catalog), f.netOf(upcomingDie{own, c.To}, f.Round)}, true
	})
}

// FirstLike is the number of the first die you have that's the same as this one in every way.
func (f *Fight) FirstLike(d Die) int {
	first, _ := find(f.Dice, d.like)
	return cmp.Or(first.Num, d.Num)
}
