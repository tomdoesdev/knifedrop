package main

import (
	"slices"
	"testing"

	"knifedrop/engine"
)

// Lookalike offers have no copies yet. Each button must take the card above it.
func TestCardRewardButtons(t *testing.T) {
	var a app
	a.view = engine.View{Decision: engine.Reward, Active: engine.Room{ID: 9}}
	for i := 1; i <= 3; i++ {
		a.view.Offers = append(a.view.Offers, engine.Card{ID: engine.ID(-i), Name: "Jab"})
		a.choices = append(a.choices, engine.Command{Action: "claim", Source: 9, Branch: i})
	}
	a.choices = append(a.choices, engine.Command{Action: "claim", Source: 9})
	var got []int
	for _, c := range testSheet(t, "take_one").Compose(3).Cells {
		if c.Node.Kind == "button" {
			cmd, _ := a.commandFor(a.buttonTarget(c))
			got = append(got, cmd.Branch)
		}
	}
	if !slices.Equal(got, []int{1, 2, 3, 0}) {
		t.Fatalf("buttons take %v", got)
	}
}
