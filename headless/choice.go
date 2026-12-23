package headless

import (
	"fmt"
	"slices"

	"knifedrop/sim"
)

const idolAfter = 2 // the fight you find the idol after, in a whole run

// Choice is what you pick before a run.
type Choice struct {
	Fight      int              `json:"fight"` // 0 for the whole run, or one fight counting from 1. After the last is the practice one, then each dungeon, and then each delve
	Adventurer sim.AdventurerID `json:"adventurer"`
	Weapon     string           `json:"weapon"`
	Offhand    string           `json:"offhand"`
	Idol       bool             `json:"idol"` // carry the golden idol
}

// PracticeFight is the choice after all the fights in a run.
func PracticeFight() int { return len(sim.Encounters()) + 1 }

// Setup writes a choice out in full, so old recordings survive changes to the
// gear, fights, and dungeons they used.
func (c Choice) Setup(seed uint64) (RunSetup, error) {
	weapon, armed := sim.FindGear(c.Weapon)
	offhand, held := sim.FindGear(c.Offhand)
	if !armed || !held || weapon.Slot != sim.Weapon || offhand.Slot != sim.Offhand || !c.Adventurer.Known() || c.Fight < 0 || c.Fight > PracticeFight()+len(sim.Dungeons())+len(sim.Delves()) {
		return RunSetup{}, fmt.Errorf("there's no such choice: %+v", c)
	}
	s := RunSetup{
		Seed:    seed,
		Content: sim.ContentVersion,
		Bringing: Bringing{
			Adventurer: c.Adventurer, Health: sim.StartingHealth, Pack: sim.StartingPack,
			Belt: c.Adventurer.Kind().Belt, Baggage: slices.Clone(sim.StartingRations),
		},
	}
	for _, g := range sim.Outfit(weapon, offhand) {
		s.Gear = append(s.Gear, GearSetup{g.ID, g.CardsFor(c.Adventurer.Kind().Class)})
	}
	if c.Idol {
		s.Baggage = append(s.Baggage, sim.Idol)
	}
	if n := c.Fight - PracticeFight() - len(sim.Dungeons()); n > 0 {
		s.Delve = &DelveSetup{ID: sim.Delves()[n-1].ID}
		return s, nil
	}
	if n := c.Fight - PracticeFight(); n > 0 {
		s.Dungeon = writeOut(sim.Dungeons()[n-1].Draw(seed), c.Adventurer.Kind().Class)
		return s, nil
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
		s.Fights = append(s.Fights, writeEnemies(encounter.Enemies))
	}
	return s, nil
}

func writeOut(k sim.DungeonKind, class sim.ClassID) *DungeonSetup {
	s := &DungeonSetup{}
	for _, f := range k.Floors {
		floor := FloorSetup{Name: f.Name, Map: f.Map, Legend: map[string]ThingSetup{}}
		for letter, thing := range f.Legend {
			s := ThingSetup{Items: thing.Items, Enemies: writeEnemies(thing.Enemies), Asleep: thing.Asleep}
			if g := thing.Gear; g != nil {
				s.Gear = &GearSetup{g.ID, g.CardsFor(class)}
			}
			floor.Legend[letter] = s
		}
		s.Floors = append(s.Floors, floor)
	}
	return s
}

func writeEnemies(enemies []sim.Enemy) []EnemySetup {
	var written []EnemySetup
	for _, e := range enemies {
		written = append(written, EnemySetup{ID: e.ID, At: e.At})
	}
	return written
}
