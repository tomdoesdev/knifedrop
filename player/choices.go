package player

import (
	"fmt"
	"strings"

	"knifedrop/sim"
)

// Choice is something you can do between fights, and what it costs.
type Choice struct {
	Name    string
	Note    string
	Command sim.Command
	Leaves  bool // it ends the run
}

// choices lists everything except walking, putting things down, techniques, gear,
// and the row's cards. The view has those already.
func choices(r *sim.Run) []Choice {
	var all []Choice
	if !r.Between() {
		return all
	}
	rest := "Silent, because you're at a shrine"
	if noise := r.RestNoise(); noise > 0 {
		rest = fmt.Sprintf("Adds %d attention", noise)
	}
	if n := r.Strains(); n > 0 {
		rest = fmt.Sprintf("Clears 1 of your %d Strain. %s", n, rest)
	}
	for _, c := range r.Legal() {
		choice := Choice{Command: c}
		switch c.Kind {
		case sim.Step, sim.PutDown, sim.Learn, sim.Refuse, sim.Wear, sim.PlaceCard, sim.TakeBack, sim.GiveUp, sim.Buckle, sim.PickCard:
			continue
		case sim.BashDoor, sim.PickUp, sim.Pray, sim.Wait, sim.UseStairs:
			choice.Name, choice.Note = exploreChoice(r, c)
			choice.Leaves = c.Kind == sim.UseStairs && leaves(r.Dungeon)
		case sim.WalkOn, sim.GoDown:
			choice.Name, choice.Note = delveChoice(r, c)
		case sim.Rest:
			choice.Name, choice.Note = "Rest", rest
		case sim.Eat:
			food := c.Item.Kind()
			choice.Name = "Rest, and eat a " + food.Name
			choice.Note = fmt.Sprintf("Puts %d Well Rested in your deck. %s", food.Rested, rest)
		case sim.TakeIdol:
			weight := sim.Idol.Kind().Weight
			choice.Name = "Take the golden idol"
			choice.Note = fmt.Sprintf("Weighs %d, so %d of your exertion bar would be blocked. Get it out for a better win",
				weight, pips(r.Weight()+weight))
		case sim.NextFight:
			choice.Name = fmt.Sprintf("Go on to fight %d of %d", r.Number+1, r.Fights())
			choice.Note = fmt.Sprintf("Adds %d attention", sim.FightNoise)
			if r.IdolHere {
				choice.Note += ". The idol stays here"
			}
			if len(r.Offer) > 0 {
				choice.Note += ". You'd lose the chance to learn something"
			}
		}
		all = append(all, choice)
	}
	return all
}

// exploreChoice describes something you can do where you are.
func exploreChoice(r *sim.Run, c sim.Command) (name, note string) {
	switch c.Kind {
	case sim.BashDoor:
		name = "Bash down the iron door"
		note = fmt.Sprintf("Adds %d attention, and brings whoever's near", sim.BashNoise)
	case sim.PickUp:
		item := c.Item.Kind()
		name, note = "Take the "+item.Name, strings.ToUpper(item.Text[:1])+item.Text[1:]+fmt.Sprintf(". Weighs %d", item.Weight)
		if now, then := pips(r.Weight()), pips(r.Weight()+item.Weight); then > now {
			note += fmt.Sprintf(", so %d of your exertion bar would be blocked", then)
		}
	case sim.Pray:
		name, note = "Pray at the shrine", fmt.Sprintf("Takes away %d attention, once", min(sim.ShrineQuiet, r.Attention))
	case sim.Wait:
		name, note = "Wait", "Lets a turn go by"
	case sim.UseStairs:
		d := r.Dungeon
		switch {
		case leaves(d):
			name, note = "Leave the dungeon", "Ends the run, with everything you're carrying"
		case d.Floor().Map.At(d.At) == sim.StairsUp:
			name, note = "Climb the stairs", "Back up to the "+strings.ToLower(d.Floors[d.Depth-1].Name)
		default:
			name, note = "Go down the stairs", fmt.Sprintf("To floor %d of %d", d.Depth+2, len(d.Floors))
		}
	}
	return name, note
}

// leaves says whether the stairs you're on lead out.
func leaves(d *sim.Dungeon) bool { return d.Depth == 0 && d.Floor().Map.At(d.At) == sim.StairsUp }
