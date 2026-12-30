package sim

import (
	"math/rand/v2"
	"slices"
)

// A grid is made of paths that go up from the bottom row, a square at a time. They split and
// join, but never cross. Any square that no path goes through is empty.

// paths says which places have something on them, in a random order, and the way on from each.
func (b Board) paths(starts, count int, luck *rand.Rand) (places []int, links [][]int) {
	links = make([][]int, b.Places()-b.Wide)
	used := make([]bool, b.Places())
	first := luck.Perm(b.Wide)[:min(starts, b.Wide)]
	for n := range max(count, len(first)) {
		at := first[n%len(first)]
		used[at] = true
		for at < len(links) {
			at = b.onward(links, at, luck)
			used[at] = true
		}
	}
	for _, i := range luck.Perm(len(used)) {
		if used[i] {
			places = append(places, i)
		}
	}
	return places, links
}

// onward takes a path from one place to the next row: straight on, or a column to either side
// unless that would cross another path.
func (b Board) onward(links [][]int, i int, luck *rand.Rand) int {
	col := i % b.Wide
	to := []int{col}
	if col > 0 && !slices.Contains(links[i-1], col) {
		to = append(to, col-1)
	}
	if col < b.Wide-1 && !slices.Contains(links[i+1], col) {
		to = append(to, col+1)
	}
	next := to[luck.IntN(len(to))]
	if !slices.Contains(links[i], next) {
		links[i] = append(links[i], next)
		slices.Sort(links[i])
	}
	return i - col + b.Wide + next
}
