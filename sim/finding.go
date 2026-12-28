package sim

import (
	"fmt"
	"slices"
)

// find is the first thing in a list that matches.
func find[T any](all []T, matches func(T) bool) (found T, ok bool) {
	if i := slices.IndexFunc(all, matches); i >= 0 {
		return all[i], true
	}
	return found, false
}

// union adds whatever isn't already there.
func union[T comparable](all, more []T) []T {
	for _, each := range more {
		if !slices.Contains(all, each) {
			all = append(all, each)
		}
	}
	return all
}

// pick selects between already known values. Keep side effects and work
// that depends on a successful check behind explicit branches.
func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

func countIf(yes bool, n int) int { return pick(yes, n, 0) }

// Use errorIf for shared command errors and invalidIf for diagnostics
// which should only be formatted when a constraint fails.
func errorIf(invalid bool, err error) error { return pick(invalid, err, nil) }

func invalidIf(invalid bool, format string, args ...any) error {
	if invalid {
		return fmt.Errorf(format, args...)
	}
	return nil
}

// Lua formulas use 1 for a true condition and 0 for false.
func oneIf(yes bool) int { return countIf(yes, 1) }

// project preserves game order and leaves an empty result nil, as expected
// by optional Lua fields and saved lists.
func project[T, U any](items []T, convert func(T) U) []U {
	if len(items) == 0 {
		return nil
	}
	out := make([]U, len(items))
	for i, v := range items {
		out[i] = convert(v)
	}
	return out
}

// collect selects and projects in a single pass. Combat uses this to
// snapshot only the targets in range before an effect can move them.
func collect[T, U any](items []T, selectItem func(T) (U, bool)) []U {
	var out []U
	for _, item := range items {
		if v, ok := selectItem(item); ok {
			out = append(out, v)
		}
	}
	return out
}

// sumOf totals contributions without allocating an intermediate slice.
func sumOf[T any](items []T, value func(T) int) int {
	n := 0
	for _, item := range items {
		n += value(item)
	}
	return n
}

// checkEach stops on the first failure. Later checks may depend on the
// definitions or IDs that earlier checks resolved.
func checkEach[T any](all []T, check func(T) error) error {
	for _, v := range all {
		if err := check(v); err != nil {
			return err
		}
	}
	return nil
}
