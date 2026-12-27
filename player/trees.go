package player

import (
	"cmp"
	"slices"

	"knifedrop/sim"
)

// Tree is one way of fighting. You can always see all of them.
type Tree struct {
	ID        sim.TreeID `json:"id"`
	Name      string     `json:"name"`
	Text      string     `json:"text"`
	Open      bool       `json:"open"`
	Why       string     `json:"why"` // you can't open it now, or nothing if you can
	Keystones []Keystone `json:"keystones"`
	Minors    []Talent   `json:"minors"`
}

// Keystone is someone you could have been, and every major that leads to.
type Keystone struct {
	Talent
	Steps [][]Talent `json:"steps"` // by which of your majors it would be
}

// Talent is something you could remember, or have.
type Talent struct {
	ID     sim.TalentID `json:"id"`
	Name   string       `json:"name"`
	Text   string       `json:"text"`
	Signs  []sim.Signs  `json:"signs"`
	Price  int          `json:"price"` // in memories
	Taken  bool         `json:"taken"`
	Why    string       `json:"why"`              // you can't take it now, or nothing if you can
	Leads  []string     `json:"leads"`            // to these majors, if it's one itself
	Cards  []DeckCard   `json:"cards"`            // what it puts in your deck
	Trades []Trade      `json:"trades,omitempty"` // one permanent copy to exchange
}

// Tier is a kind of talent, and how much room you have for them.
type Tier struct {
	Tier  sim.Tier `json:"tier"`
	Taken int      `json:"taken"`
	Room  int      `json:"room"`
	Price int      `json:"price"`
}

func tiersOf(r *sim.Run) []Tier {
	return list(sim.Tiers, func(t sim.Tier) Tier {
		return Tier{Tier: t, Taken: r.Taken(t), Room: t.Room(), Price: t.Price()}
	})
}

func treesOf(r *sim.Run) []Tree {
	return list(sim.Trees(), func(t sim.Tree) Tree {
		return Tree{
			ID: t.ID, Name: t.Name, Text: t.Text, Open: slices.Contains(r.Trees, t.ID),
			Why:       why(r, sim.Command{Kind: sim.OpenTree, Tree: t.ID}),
			Keystones: list(t.Keystones, func(id sim.TalentID) Keystone { return keystoneOf(r, id) }),
			Minors:    list(t.Minors, func(id sim.TalentID) Talent { return talentOf(r, id) }),
		}
	})
}

func keystoneOf(r *sim.Run, id sim.TalentID) Keystone {
	return Keystone{Talent: talentOf(r, id), Steps: list(id.Kind().Steps(), func(step []sim.TalentID) []Talent {
		return list(step, func(major sim.TalentID) Talent {
			t := talentOf(r, major)
			t.Leads = list(id.Kind().Paths[major], func(next sim.TalentID) string { return next.Kind().Name })
			return t
		})
	})}
}

func talentOf(r *sim.Run, id sim.TalentID) Talent {
	t := id.Kind()
	c := sim.Command{Kind: sim.Remember, Talent: id}
	trades := tradesFor(r, t)
	if len(trades) > 0 {
		c.Num = trades[0].Num
	}
	return Talent{
		ID: id, Name: t.Name, Text: t.Text, Signs: linesOf(t.Signs()), Price: t.Tier.Price(), Taken: slices.Contains(r.Talents, id),
		Why: why(r, c), Trades: trades, Leads: []string{}, Cards: teaches(r, t),
	}
}

// all is everything in a tree. A major can be in it more than once.
func (t Tree) all() []Talent {
	all := slices.Clone(t.Minors)
	for _, k := range t.Keystones {
		all = append(append(all, k.Talent), slices.Concat(k.Steps...)...)
	}
	return all
}

// teaches is each card a talent gives you, and how many.
func teaches(r *sim.Run, t sim.Talent) []DeckCard {
	var each []sim.DeckEntry
	for _, id := range r.Teaches(t.ID) {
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
		return t.Why == "" || slices.ContainsFunc(t.all(), func(each Talent) bool { return each.Why == "" })
	})
}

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
		k := p.Kind()
		return Placed{Num: p.Num, At: p.At, ID: p.Card, Name: k.Name, Text: p.Does(), Face: grownFace(k, p.Growth), Strikes: k.Strikes(), Left: p.Left, Moves: movesOf(f, p)}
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

// Trade identifies a copy to give up. Identical copies from the same
// source share one choice, just as they share one slot in the deck view.
type Trade struct {
	DeckCard
	Num int `json:"num"`
}

// tradesFor keeps the source visible when two talents teach the same card.
func tradesFor(r *sim.Run, t sim.Talent) []Trade {
	if !r.Between() || slices.Contains(r.Talents, t.ID) {
		return nil
	}
	var choices []Trade
	for _, card := range r.Replacements(t) {
		from := cmp.Or(card.Source(), "Starting deck")
		i := slices.IndexFunc(choices, func(c Trade) bool { return c.ID == card.ID && c.From == from })
		if i >= 0 {
			choices[i].Count++
			continue
		}
		entry := sim.DeckEntry{Card: card.ID, From: from, Count: 1}
		choices = append(choices, Trade{DeckCard: viewDeck(entry), Num: card.Num})
	}
	return choices
}
