package sim

import "testing"

// Every map can be crossed, whichever way you go, and has somewhere to rest.
func TestEveryMapWorks(t *testing.T) {
	for seed := range uint64(300) {
		checkMap(t, seed, startDelve(seed, Delves()[0].ID).Delve)
	}
}

func checkMap(t *testing.T, seed uint64, d *Delve) {
	t.Helper()
	camps, reached := 0, map[int]bool{wayIn: true}
	for i, s := range d.Stops {
		camps += oneIf(s.Kind().Rest)
		if !reached[i] || (len(s.Paths) == 0) != s.Kind().Down {
			t.Fatalf("seed %d: stop %d is a dead end, or can't be reached: %+v", seed, i, d.Stops)
		}
		checkPaths(t, seed, d, s, reached)
	}
	if camps == 0 || d.checkMap() != nil {
		t.Fatalf("seed %d: a broken map: %+v", seed, d.Stops)
	}
}

// checkPaths also notes where they go.
func checkPaths(t *testing.T, seed uint64, d *Delve, s Stop, reached map[int]bool) {
	t.Helper()
	for _, p := range s.Paths {
		reached[p.To] = true
		if d.Stops[p.To].Column != s.Column+1 || s.Kind().Rest && p.Rounds < leavingCamp {
			t.Fatalf("seed %d: a path that shouldn't be there: %+v from %+v", seed, p, s)
		}
	}
}

// There's more in your way the further you go, and less on the way to a camp.
func TestFixedCards(t *testing.T) {
	d := startDelve(1, Delves()[0].ID).Delve
	usual := d.Plan().Levels[0].Fixed
	for i, s := range d.Stops[1:] {
		d.To = i + 1
		want := usual + oneIf(s.Column > pastMiddle) - oneIf(s.Kind().Quiet)
		if got := d.fixedCards(); got != want {
			t.Errorf("%d fixed cards on the way to %+v, want %d", got, s, want)
		}
	}
}
