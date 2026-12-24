package player

import (
	"fmt"

	"knifedrop/sim"
)

// Choice is something you can do between fights, and what it costs.
type Choice struct {
	Name    string
	Note    string
	Command sim.Command
}

// choices lists everything except your talents and the board's cards. The view has
// those already.
func choices(r *sim.Run) []Choice {
	var all []Choice
	if !r.Between() {
		return all
	}
	rest := fmt.Sprintf("Adds %d threat", sim.RestThreat)
	if n := r.Strains(); n > 0 {
		rest = fmt.Sprintf("Clears 1 of your %d Strain. %s", n, rest)
	}
	for _, c := range r.Legal() {
		choice := Choice{Command: c}
		switch c.Kind {
		case sim.Remember, sim.OpenTree, sim.PlaceCard, sim.TakeBack, sim.GiveUp, sim.Buckle, sim.PickCard:
			continue
		case sim.WalkOn, sim.TakePath, sim.OpenUp:
			choice.Name, choice.Note = delveChoice(r, c)
		case sim.Rest:
			choice.Name, choice.Note = "Rest", rest
		case sim.Eat:
			food := c.Item.Kind()
			choice.Name = "Rest, and eat a " + food.Name
			choice.Note = fmt.Sprintf("Puts %d Well Rested in your deck. %s", food.Rested, rest)
		}
		all = append(all, choice)
	}
	return all
}
