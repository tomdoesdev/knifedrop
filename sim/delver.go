package sim

import "math/rand/v2"

// delver is you in the row: everything that happens there, apart from the fights.
// It's made for as long as it takes to do one thing, and keeps nothing of its own.
//
// It never sees a fight. It says who you've met, and is told when you've beaten
// them. So a real run and a look at what's ahead follow the same rules, and only
// differ in what they do about a fight.
type delver struct {
	*Person
	Delve *Delve
	seed  uint64

	prizes  []Payout // guaranteed rewards, kept separate from random memories
	events  []Event
	met     *Clash  // who you'd fight, if you've just reached them
	outcome Outcome // of the whole run
}

func newDelver(you *Person, d *Delve, seed uint64) *delver {
	return &delver{Person: you, Delve: d, seed: seed, outcome: Ongoing}
}

func (v *delver) emit(e Event) { v.events = append(v.events, e) }

func (v *delver) count(kind EventKind) int {
	n := 0
	for _, e := range v.events {
		if e.Kind == kind {
			n++
		}
	}
	return n
}

// leftBehind is how many items you've had no room for.
func (v *delver) leftBehind() int {
	n := 0
	for _, e := range v.events {
		if e.Kind == ItemsLeft {
			n += e.Amount
		}
	}
	return n
}

// luck is random, but the same every time for the same run. It's counted instead
// of kept, so that it can be saved.
func (v *delver) luck() *rand.Rand {
	v.Delve.Rolled++
	return rand.New(rand.NewPCG(v.seed, 2<<32+uint64(v.Delve.Rolled)))
}

func (v *delver) chance(percent int) bool { return v.luck().IntN(100) < percent }
