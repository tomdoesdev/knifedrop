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

// A number accepts any mark. Text can name the mark and other details.
// An exact ID always selects just that physical roll.
func (l list) matchingRolls(x any) (reference, error) {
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
	return reference{{id: id}}, nil
}

// Naming one die requires all its matches to be interchangeable.
func (l list) roll(x any) (reference, error) {
	ref, err := l.matchingRolls(x)
	if err != nil {
		return nil, err
	}
	return ref, interchangeable(fmt.Sprint(x), ref)
}

// Each entry needs a separate roll from the engine's payment.
type payment []reference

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
	slices.SortStableFunc(out, func(a, b reference) int { return cmp.Compare(len(a), len(b)) })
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
		if err := interchangeable(free[0].name, free); err != nil {
			return err
		}
	}
	return nil
}

func (p payment) count(ref reference) (n int) {
	for _, other := range p {
		if slices.EqualFunc(other, ref, func(a, b thing) bool { return a.id == b.id }) {
			n++
		}
	}
	return n
}

// Individual rolls can look identical even when two payments advance
// different counters. Only compare payments left by the other fields.
func (p payment) distinguish(b *engine.Combat, choices []engine.Command) error {
	if len(p) < 2 || len(choices) < 2 {
		return nil
	}
	first := choices[0]
	shared := sharesCounter(b, first)
	for _, c := range choices[1:] {
		if sharesCounter(b, c) != shared {
			return fmt.Errorf("these dice can pay in different ways. Say which, such as %s or %s", Exact(first), Exact(c))
		}
	}
	return nil
}

// Only one die can be borrowed. Spending both of its rolls matters
// when the binding counts uses, even if each roll looks like another die.
func sharesCounter(b *engine.Combat, c engine.Command) bool {
	seen := map[engine.ID]bool{}
	for _, r := range b.Rolls {
		if !r.BindingCounts || !c.Pays(r.ID) {
			continue
		}
		if seen[r.Die] {
			return true
		}
		seen[r.Die] = true
	}
	return false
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
