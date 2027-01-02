package play

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"knifedrop/engine"
)

// A roll reference keeps every copy until the complete command is known.
// Only an omitted modification matches an empty place.
type rollRef []thing

func (r rollRef) matches(id engine.ID) bool {
	if r == nil {
		return id == 0
	}
	return slices.ContainsFunc(r, func(x thing) bool { return x.id == id })
}

// A number accepts any mark. Text can name the mark and other details.
// An exact ID always selects just that physical roll.
func (l list) matchingRolls(x any) (rollRef, error) {
	if n, ok := whole(x); ok {
		value := strconv.Itoa(n)
		fits := slices.DeleteFunc(slices.Clone(l.all), func(t thing) bool {
			first, _, _ := strings.Cut(t.name, " ")
			return first != value
		})
		if len(fits) == 0 {
			return nil, fmt.Errorf("no roll shows %d. You have %s", n, l.names())
		}
		return fits, nil
	}
	s, ok := x.(string)
	if !ok {
		return nil, errors.New("each die is a number or a name")
	}
	if !strings.HasPrefix(s, "#") {
		return l.called(s)
	}
	id, err := l.exact(s)
	if err != nil {
		return nil, err
	}
	return rollRef{{id: id}}, nil
}

// Naming one die requires all its matches to be interchangeable.
func (l list) roll(x any) (rollRef, error) {
	ref, err := l.matchingRolls(x)
	if err != nil {
		return nil, err
	}
	_, err = choose(fmt.Sprint(x), ref)
	return ref, err
}

// Each entry needs a separate roll from the engine's payment.
type payment []rollRef

func (l list) payment(x any) (payment, error) {
	all, ok := x.([]any)
	if !ok {
		return nil, errors.New(`list the dice, such as [6] or ["6 Ember"]`)
	}
	out := make(payment, 0, len(all)) // [] explicitly spends nothing
	for _, one := range all {
		ref, err := l.matchingRolls(one)
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	slices.SortStableFunc(out, func(a, b rollRef) int { return cmp.Compare(len(a), len(b)) })
	return out, out.check()
}

// Reserve the narrowest references first, including exact IDs. This checks
// that the tray has enough distinct rolls, even in refusal tests. A payment
// that uses every match need not distinguish the marks on those dice.
func (p payment) check() error {
	taken := map[engine.ID]bool{}
	for i, ref := range p {
		free := slices.DeleteFunc(slices.Clone(ref), func(t thing) bool { return taken[t.id] })
		if len(free) == 0 {
			return errors.New("the payment names a roll more often than it appears in the tray")
		}
		taken[free[0].id] = true
		if len(free) == p[i:].count(ref) {
			continue
		}
		if _, err := choose(free[0].name, free); err != nil {
			return err
		}
	}
	return nil
}

func (p payment) count(ref rollRef) (n int) {
	for _, other := range p {
		if slices.Equal(other, ref) {
			n++
		}
	}
	return n
}

// Try each assignment of at most three sockets. Passing the array by value
// keeps attempts independent. The engine already excludes the roll being
// modified, and the same check serves play, forecasts and refusals.
func (p payment) paid(c engine.Command) bool { return p.fits(c.Payment()) }

func (p payment) fits(left [3]engine.ID) bool {
	if len(p) == 0 {
		return left == [3]engine.ID{}
	}
	for i, id := range left {
		if !p[0].matches(id) {
			continue
		}
		rest := left
		rest[i] = 0
		if p[1:].fits(rest) {
			return true
		}
	}
	return false
}
