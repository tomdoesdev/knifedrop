package sim

import "slices"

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

// countIf keeps an amount only when it contributes to a counter.
func countIf(yes bool, n int) int {
	if yes {
		return n
	}
	return 0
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
