package player

import (
	"strings"

	"knifedrop/sim"
)

// Row is the dungeon you're in, as you know it. You're never told what's under a card, unless you've
// looked.
type Row struct {
	Stacks *Stacks    `json:"stacks"`
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Level  int        `json:"level"`
	Levels int        `json:"levels"`
	Phase  sim.Phase  `json:"phase"`
	Found  []DeckCard `json:"found"` // offered for the permanent deck
	Picks  int        `json:"picks"` // how many of those you can still take

	FoundFragments []Fragment `json:"foundFragments"`  // offered instead of cards
	Decline        int        `json:"decline"`         // memories you'd get for taking none of them
	Rerolls        int        `json:"rerolls"`         // how many more times you can ask for others
	Of             []string   `json:"of"`              // the classes they're from
	Visit          *Visit     `json:"visit,omitempty"` // what the stop you're at has for you

	Keeper   bool   `json:"keeper"`
	Seen     int    `json:"seen"`   // threat levels you've reached
	NextAt   int    `json:"nextAt"` // the threat that reaches the next
	Next     string `json:"next"`   // what that will do
	Advice   string `json:"advice"` // how to choose
	Collars  int    `json:"collars"`
	Choosing bool   `json:"choosing"`
}

// RowCard is anything you can meet in a dungeon.
type RowCard struct {
	Summary string          `json:"summary"` // main effect, with full rules in Text
	ID      sim.DelveCardID `json:"id"`
	Num     int             `json:"num"`
	Name    string          `json:"name"`
	Kind    sim.DelveKind   `json:"kind"`
	Level   int             `json:"level"`
	Text    string          `json:"text"`
	Signs   []sim.Signs     `json:"signs"`
	Who     []sim.EnemyID   `json:"who"` // you'd fight
	Elite   bool            `json:"elite"`
}

func rowOf(r *sim.Run) *Row {
	d := r.Delve
	if d == nil {
		return nil
	}
	plan := d.Plan()
	v := &Row{
		ID: plan.ID, Name: plan.Name, Level: d.Level, Levels: len(plan.Levels), Phase: d.Phase,
		Found: []DeckCard{}, FoundFragments: []Fragment{}, Of: []string{}, Visit: visitOf(r),
		Keeper: d.Door, Seen: d.Seen, NextAt: (d.Seen + 1) * sim.ThreatLevel, Next: d.Catalog.Rouses(d.Seen + 1), Collars: d.Collars,
	}
	if d.Phase == sim.Choosing {
		v.choose(r, d.Found[0])
	}
	v.showStacks(r, plan.Stacks)
	return v
}

func (v *Row) choose(r *sim.Run, f sim.Found) {
	v.Choosing, v.Picks, v.Decline, v.Rerolls = true, f.Picks, f.Decline, f.Again
	v.Found, v.FoundFragments = list(f.Cards, func(id sim.CardID) DeckCard { return foundCard(r, id) }), list(f.Fragments, display{r.Catalog}.fragmentOf)
	v.Of = list(f.Of, func(id sim.ClassID) string { return id.Kind(r.Catalog).Name })
}

// foundCard is a preview of a card reward.
func foundCard(r *sim.Run, id sim.CardID) DeckCard {
	c := display{r.Catalog}.cardWith(id, 1)
	if c.Item {
		c.Copies = copiesOf(r, id)
	}
	return c
}

func (d display) rowCard(c *sim.DelveCard) RowCard {
	k, text := c.Kind(d.Catalog), c.Text(d.Catalog)
	summary, _, _ := strings.Cut(text, ". ")
	return RowCard{
		ID: c.ID, Num: c.Num, Name: k.Name, Kind: k.Kind, Level: c.Level, Who: append([]sim.EnemyID{}, c.Who(d.Catalog)...),
		Text: text, Summary: summary, Signs: linesOf(c.Signs(d.Catalog)), Elite: k.Elite || len(k.Classes) > 0,
	}
}

// delveChoice describes something you can do between fights that isn't about one card.
func delveChoice(r *sim.Run, c sim.Command) (name, note string) {
	switch c.Kind {
	case sim.FaceKeeper:
		return "Fight", "Face the Keeper with your current equipment"
	case sim.LeaveStop:
		return leaveChoice(r.Delve)
	}
	return "Look for others", "Swap these memory fragments for different ones. You can only do this once"
}
