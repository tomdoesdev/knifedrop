package headless

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Choice is what you pick before a run. Anything left out is the first of its kind.
type Choice struct {
	Delve      string           `json:"delve,omitempty"` // which dungeon, by its ID
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"`
	Weapon     string           `json:"weapon,omitempty"`
	Offhand    string           `json:"offhand,omitempty"`
}

// StartSetup is a real run, by name. The same one with the same seed is always the
// same dungeon, until the content changes.
type StartSetup struct {
	Seed uint64 `json:"seed"`
	Choice
}

// full fills in whatever was left out.
func (c Choice) full() Choice {
	return Choice{
		Delve: cmp.Or(c.Delve, sim.Delves()[0].ID), Adventurer: cmp.Or(c.Adventurer, sim.Adventurers()[0].ID),
		Weapon: cmp.Or(c.Weapon, sim.Weapons()[0].ID), Offhand: cmp.Or(c.Offhand, sim.Offhands()[0].ID),
	}
}

// Setup writes a choice out in full, so old recordings survive changes to the
// gear they used.
func (c Choice) Setup(seed uint64) (RunSetup, error) {
	c = c.full()
	if _, ok := sim.FindDelve(c.Delve); !ok {
		return RunSetup{}, noDelve(c.Delve)
	}
	weapon, armed := sim.FindGear(c.Weapon)
	offhand, held := sim.FindGear(c.Offhand)
	if !armed || !held || weapon.Slot != sim.Weapon || offhand.Slot != sim.Offhand || !c.Adventurer.Known() {
		return RunSetup{}, fmt.Errorf("there's no such choice: %+v", c)
	}
	s := RunSetup{
		Seed:    seed,
		Content: sim.ContentVersion,
		Bringing: Bringing{
			Adventurer: c.Adventurer, Health: sim.StartingHealth, Pack: sim.StartingPack,
			Belt: c.Adventurer.Kind().Belt, Baggage: slices.Clone(sim.StartingRations),
		},
		Delve: DelveSetup{ID: c.Delve},
	}
	for _, g := range sim.Outfit(weapon, offhand) {
		s.Gear = append(s.Gear, GearSetup{g.ID, g.CardsFor(c.Adventurer.Kind().Class)})
	}
	return s, nil
}

func noDelve(id string) error {
	var ids []string
	for _, d := range sim.Delves() {
		ids = append(ids, d.ID)
	}
	return fmt.Errorf("there's no delve called %q, only %s", id, strings.Join(ids, ", "))
}
