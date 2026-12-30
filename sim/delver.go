package sim

import "math/rand/v2"

// delver is you on the board: everything that happens there, apart from the fights.
// It's made for as long as it takes to do one thing, and keeps nothing of its own.
//
// It never sees a fight. It says who you've met, and is told when you've beaten
// them. So a real run and a look at what's ahead follow the same rules, and only
// differ in what they do about a fight.
type delver struct {
	*Person
	Delve  *Delve
	seed   uint64
	stream *rand.Rand // card-local rolls keep looking at a shop independent of future loot

	prizes  []Payout // what each prize gave you
	gives   []string // what the one you're claiming now has given you so far
	looking bool     // it's only a look at what's ahead
	events  []Event
	met     *Clash  // who you'd fight, if you've just reached them
	outcome Outcome // of the whole run
}

func newDelver(you *Person, d *Delve, seed uint64) *delver {
	return &delver{Person: you, Delve: d, seed: seed, outcome: Ongoing}
}

// Lasting statuses can also arrive or expire between fights.
func (v *delver) emit(e Event) {
	if e.Aura == "" || !e.Aura.Kind(v.Catalog).Hidden {
		v.events = append(v.events, e)
	}
}

func (v *delver) count(kind EventKind) int {
	return countWhere(v.events, func(e Event) bool { return e.Kind == kind })
}

// luck is random, but the same every time for the same run. It's counted instead
// of kept, so that it can be saved.
func (v *delver) luck() *rand.Rand {
	if v.stream != nil {
		return v.stream
	}
	v.Delve.Rolled++
	return rand.New(rand.NewPCG(v.seed, 2<<32+uint64(v.Delve.Rolled)))
}

func (v *delver) chance(percent int) bool { return v.luck().IntN(100) < percent }

// Cards use Lua weights. Walk in the supplied order
// and make just one roll so saved seeds replay identically.
type weightedID[ID ~string] struct {
	id     ID
	weight int
}

func totalWeight[ID ~string](from []weightedID[ID]) int {
	return sumOf(from, func(w weightedID[ID]) int { return w.weight })
}

func pickWeighted[ID ~string](v *delver, from []weightedID[ID]) ID {
	roll := v.luck().IntN(totalWeight(from))
	for _, w := range from {
		roll -= w.weight
		if roll < 0 {
			return w.id
		}
	}
	panic("missing weighted choice")
}
