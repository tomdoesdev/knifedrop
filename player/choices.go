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
	rest := fmt.Sprintf("Adds %d threat", sim.CampThreat)
	if n := r.Strains(); n > 0 {
		rest = fmt.Sprintf("Clears 1 of your %d Strain. %s", n, rest)
	}
	if r.Delve != nil && !r.Delve.Used {
		rest = fmt.Sprintf("Adds a %s card to your deck. %s", sim.WellRested.Kind().Name, rest)
	}
	for _, c := range r.Legal() {
		choice := Choice{Command: c}
		switch c.Kind {
		case sim.Remember, sim.OpenTree, sim.SelectSlot, sim.ReplaceSlot, sim.ForceSlot, sim.PlaceCard, sim.TakeBack, sim.Equip, sim.Unequip, sim.PickCard, sim.Imbue:
			continue
		case sim.UndoPick, sim.CommitLine, sim.WalkOn, sim.TakePath, sim.OpenUp, sim.ResetBoard:
			choice.Name, choice.Note = delveChoice(r, c)
		case sim.Rest:
			choice.Name, choice.Note = "Rest", rest
		case sim.PrepareGear:
			choice.Name = "Prepare equipment"
			choice.Note = fmt.Sprintf("Gives you 1 more equipment slot, so you'll have %d. You can't also rest here. Adds %d threat", r.Slots+1, sim.CampThreat)
		}
		all = append(all, choice)
	}
	return all
}
