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
	if r.Delve != nil && !r.Delve.Used {
		rest = fmt.Sprintf("Puts a %s card in your deck. %s", sim.WellRested.Kind().Name, rest)
	}
	for _, c := range r.Legal() {
		choice := Choice{Command: c}
		switch c.Kind {
		case sim.Remember, sim.OpenTree, sim.SelectSlot, sim.ReplaceSlot, sim.ForceSlot, sim.PlaceCard, sim.TakeBack, sim.Equip, sim.Unequip, sim.PickCard:
			continue
		case sim.UndoPick, sim.CommitLine, sim.WalkOn, sim.TakePath, sim.OpenUp, sim.ResetBoard:
			choice.Name, choice.Note = delveChoice(r, c)
		case sim.Rest:
			choice.Name, choice.Note = "Rest", rest
		}
		all = append(all, choice)
	}
	return all
}
