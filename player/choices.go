package player

import "knifedrop/sim"

// Choice is something you can do between fights, and what it costs.
type Choice struct {
	Name    string
	Note    string
	Command sim.Command
}

// choices lists everything except your fragments, what a stop offers you, and the board's cards. The
// view has those already.
func choices(r *sim.Run) []Choice {
	var all []Choice
	if !r.Between() {
		return all
	}
	for _, c := range r.Legal() {
		choice := Choice{Command: c}
		switch c.Kind {
		case sim.SelectSlot, sim.ReplaceSlot, sim.ForceSlot, sim.Equip, sim.Unequip, sim.Merge, sim.PickCard, sim.Imbue, sim.TakeOffer,
			sim.UseStack, sim.PassStack, sim.UseTool:
			continue
		case sim.UndoPick, sim.CommitLine, sim.WalkOn, sim.Reroll, sim.LeaveStop, sim.FaceKeeper:
			choice.Name, choice.Note = delveChoice(r, c)
		}
		all = append(all, choice)
	}
	return all
}
