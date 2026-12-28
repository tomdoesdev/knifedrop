package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Placed is a card you've put in the line.
type Placed struct {
	Num  int        `json:"num"`
	At   sim.Rank   `json:"at"`
	ID   sim.CardID `json:"id"`
	Name string     `json:"name"`
	Text string     `json:"text"`
	Face
	Strikes bool       `json:"strikes"` // it lands, whoever's there
	Left    int        `json:"left"`    // turns until it does
	Moves   []sim.Rank `json:"moves"`   // where you could move it now
}

func placedIn(f *sim.Fight) []Placed {
	set := slices.SortedStableFunc(slices.Values(f.Placed), func(a, b sim.Placed) int { return cmp.Compare(a.At, b.At) })
	return list(set, func(p sim.Placed) Placed {
		k := p.Kind(f.Catalog)
		return Placed{Num: p.Num, At: p.At, ID: p.Card, Name: k.Name, Text: p.Does(f.Catalog), Face: display{f.Catalog}.grownFace(k, p.Growth), Strikes: k.Strikes(), Left: p.Left, Moves: movesOf(f, p)}
	})
}

func movesOf(f *sim.Fight, p sim.Placed) []sim.Rank {
	moves := []sim.Rank{}
	for at := range sim.Rank(sim.Ranks) {
		if f.Check(sim.Command{Kind: sim.Shift, Index: p.Num, Target: at}) == nil {
			moves = append(moves, at)
		}
	}
	return moves
}

// why is the reason you can't do something, or nothing if you can.
func why(r *sim.Run, c sim.Command) string {
	if err := r.Check(c); err != nil {
		return err.Error()
	}
	return ""
}
