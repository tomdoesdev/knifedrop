package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Tree is one way of fighting. You can always see all of them.
type Tree struct {
	ID    sim.TreeID `json:"id"`
	Name  string     `json:"name"`
	Text  string     `json:"text"`
	Open  bool       `json:"open"`
	Why   string     `json:"why"` // you can't open it now, or nothing if you can
	Steps [][]Talent `json:"steps"`
}

// Talent is something you could remember, or have.
type Talent struct {
	ID    sim.TalentID `json:"id"`
	Name  string       `json:"name"`
	Text  string       `json:"text"`
	Price int          `json:"price"` // in memories
	Taken bool         `json:"taken"`
	Why   string       `json:"why"`   // you can't take it now, or nothing if you can
	Cards []DeckCard   `json:"cards"` // what it puts in your deck
}

func treesOf(r *sim.Run) []Tree {
	return list(sim.Trees(), func(t sim.Tree) Tree {
		return Tree{
			ID: t.ID, Name: t.Name, Text: t.Text, Open: slices.Contains(r.Trees, t.ID),
			Why: why(r, sim.Command{Kind: sim.OpenTree, Tree: t.ID}),
			Steps: list(t.Steps, func(step []sim.TalentID) []Talent {
				return list(step, func(id sim.TalentID) Talent { return talentOf(r, id) })
			}),
		}
	})
}

func talentOf(r *sim.Run, id sim.TalentID) Talent {
	t := id.Kind()
	return Talent{
		ID: id, Name: t.Name, Text: t.Text, Price: sim.TalentPrice, Taken: slices.Contains(r.Talents, id),
		Why: why(r, sim.Command{Kind: sim.Remember, Talent: id}), Cards: teaches(t),
	}
}

// teaches is each card a talent gives you, and how many.
func teaches(t sim.Talent) []DeckCard {
	var each []sim.DeckEntry
	for _, id := range t.Cards {
		if i := slices.IndexFunc(each, func(e sim.DeckEntry) bool { return e.Card == id }); i >= 0 {
			each[i].Count++
			continue
		}
		each = append(each, sim.DeckEntry{Card: id, From: t.Name, Count: 1})
	}
	return list(each, viewDeck)
}

// why is the reason you can't do something, or nothing if you can.
func why(r *sim.Run, c sim.Command) string {
	if err := r.Check(c); err != nil {
		return err.Error()
	}
	return ""
}

// canGrow is whether there's anything you could remember, or a tree you could open.
func canGrow(trees []Tree) bool {
	return slices.ContainsFunc(trees, func(t Tree) bool {
		return t.Why == "" || slices.ContainsFunc(slices.Concat(t.Steps...), func(each Talent) bool { return each.Why == "" })
	})
}

// Placed is a card you've put in the line.
type Placed struct {
	Num     int        `json:"num"`
	At      sim.Rank   `json:"at"`
	ID      sim.CardID `json:"id"`
	Name    string     `json:"name"`
	Text    string     `json:"text"`
	Strikes bool       `json:"strikes"` // it lands, whoever's there
	Left    int        `json:"left"`    // turns until it does
	Moves   []sim.Rank `json:"moves"`   // where you could move it now
}

func placedIn(f *sim.Fight) []Placed {
	set := slices.SortedStableFunc(slices.Values(f.Placed), func(a, b sim.Placed) int { return cmp.Compare(a.At, b.At) })
	return list(set, func(p sim.Placed) Placed {
		k := p.Card.Kind()
		return Placed{Num: p.Num, At: p.At, ID: p.Card, Name: k.Name, Text: p.Does(), Strikes: k.Strikes(), Left: p.Left, Moves: movesOf(f, p)}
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
