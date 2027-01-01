package main

import (
	"fmt"
	"io"
	"strings"

	"knifedrop/engine"
)

// The hand, the choice of a branch and a paid reveal all use the exact
// public definition. No hidden offers are considered until the pick exists.
func describe(out io.Writer, c engine.Card) {
	name := c.Name
	if c.ID > 0 { // a card on offer isn't a copy yet
		name = fmt.Sprintf("%s #%d", c.Name, c.ID)
	}
	fmt.Fprintf(out, "%s · %s · %s\n", name, engine.CostLabel(c), strings.Join(engine.CardText(c), " · "))
	showConditions(out, c.Explains)
}

func showStakes(out io.Writer, r *engine.Run, v engine.View) {
	if v.Decision == engine.Fight {
		showIncoming(out, r, v)
	}
	for _, offer := range v.Offers {
		describe(out, offer)
	}
	if v.Decision == engine.Camp {
		fmt.Fprintf(out, "Rest recovers %d HP.\n", v.Heal)
	}
	if v.Upgrades > 0 && v.Combat == nil && !r.Finished() {
		showBranches(out, v.Deck)
	}
}

// Forecast the real end-turn command before the player chooses a move.
func showIncoming(out io.Writer, r *engine.Run, v engine.View) {
	a := v.Combat.Ability
	fmt.Fprintf(out, "%s (%s, %d/%d per %s) · %s %s\n", a.Name, engine.AbilitySocket(a).Label, a.Remaining, a.Charges, a.Refresh, a.Text, a.Hint)
	f, err := r.Forecast(engine.Command{Number: v.Number, Action: "end"})
	if err != nil {
		f.Uncertain = true
	}
	fmt.Fprintln(out, "End now · "+engine.Incoming(f))
	if !f.Uncertain {
		showImpact(out, v.Combat, f)
	}
}

func showBranches(out io.Writer, cards []engine.Card) {
	for _, c := range cards {
		for i, branch := range c.Upgrades {
			fmt.Fprintf(out, "%s #%d branch %d → ", c.Name, c.ID, i+1)
			describe(out, branch)
		}
	}
}
