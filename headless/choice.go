package headless

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

const idolAfter = 2 // the fight you find the idol after, in a whole run

// Choice is what you pick before a run.
type Choice struct {
	Fight      int              `json:"fight"` // 0 for the whole run, or one fight counting from 1. After the last is the practice one
	Adventurer sim.AdventurerID `json:"adventurer"`
	Weapon     string           `json:"weapon"`
	Offhand    string           `json:"offhand"`
	Idol       bool             `json:"idol"` // carry the golden idol
}

// PracticeFight is the choice after all the fights in a run.
func PracticeFight() int { return len(sim.Encounters()) + 1 }

// Setup writes a choice out in full, so old recordings survive changes to the
// gear and fights they used.
func (c Choice) Setup(seed uint64) (RunSetup, error) {
	weapon, armed := sim.FindGear(c.Weapon)
	offhand, held := sim.FindGear(c.Offhand)
	if !armed || !held || weapon.Slot != sim.Weapon || offhand.Slot != sim.Offhand || !c.Adventurer.Known() || c.Fight < 0 || c.Fight > PracticeFight() {
		return RunSetup{}, fmt.Errorf("there's no such choice: %+v", c)
	}
	s := RunSetup{
		Seed:    seed,
		Content: sim.ContentVersion,
		Bringing: Bringing{
			Adventurer: c.Adventurer, Health: sim.StartingHealth, Satchel: sim.StartingSatchel,
			Belt: c.Adventurer.Kind().Belt, Baggage: slices.Clone(sim.StartingRations),
		},
	}
	for _, g := range sim.Outfit(weapon, offhand) {
		s.Gear = append(s.Gear, GearSetup{g.ID, g.Cards})
	}
	if c.Idol {
		s.Baggage = append(s.Baggage, sim.Idol)
	}
	encounters := sim.Encounters()
	switch {
	case c.Fight == PracticeFight():
		encounters = []sim.Encounter{sim.Practice()}
	case c.Fight > 0:
		encounters = encounters[c.Fight-1 : c.Fight]
	default:
		s.IdolAfter = idolAfter
	}
	for _, encounter := range encounters {
		var enemies []EnemySetup
		for _, e := range encounter.Enemies {
			enemies = append(enemies, EnemySetup{ID: e.ID, At: e.At})
		}
		s.Fights = append(s.Fights, enemies)
	}
	return s, nil
}
