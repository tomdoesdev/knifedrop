package headless

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/sim"
)

// StartSetup is a real run, by name. The same one with the same seed is always the
// same dungeon, with the same things in the same places, until the content changes.
type StartSetup struct {
	Seed       uint64           `json:"seed"`
	Dungeon    string           `json:"dungeon,omitempty"`    // its ID
	Delve      string           `json:"delve,omitempty"`      // or one made of cards
	Fight      int              `json:"fight,omitempty"`      // or one fight, from 1. With neither, it's every fight in a row
	Adventurer sim.AdventurerID `json:"adventurer,omitempty"` // the first of each, if left out
	Weapon     string           `json:"weapon,omitempty"`
	Offhand    string           `json:"offhand,omitempty"`
	Idol       bool             `json:"idol,omitempty"` // carry the golden idol
}

// Choice is the same thing, the way the page asks for it.
func (s StartSetup) Choice() (Choice, error) {
	c := Choice{
		Fight: s.Fight, Idol: s.Idol, Adventurer: cmp.Or(s.Adventurer, sim.Adventurers()[0].ID),
		Weapon: cmp.Or(s.Weapon, sim.Weapons()[0].ID), Offhand: cmp.Or(s.Offhand, sim.Offhands()[0].ID),
	}
	if s.Fight < 0 || s.Fight > PracticeFight() {
		return c, fmt.Errorf("fights go from 1 to %d, not %d", PracticeFight(), s.Fight)
	}
	if s.Dungeon == "" && s.Delve == "" {
		return c, nil
	}
	if s.Fight != 0 || s.Dungeon != "" && s.Delve != "" {
		return c, fmt.Errorf("choose only one of a dungeon, a delve, and a fight")
	}
	if s.Delve != "" {
		var ids []string
		for _, d := range sim.Delves() {
			ids = append(ids, d.ID)
		}
		i := slices.Index(ids, s.Delve)
		if i < 0 {
			return c, fmt.Errorf("there's no delve called %q, only %s", s.Delve, strings.Join(ids, ", "))
		}
		c.Fight = PracticeFight() + len(sim.Dungeons()) + 1 + i
		return c, nil
	}
	var ids []string
	for _, d := range sim.Dungeons() {
		ids = append(ids, d.ID)
	}
	i := slices.Index(ids, s.Dungeon)
	if i < 0 {
		return c, fmt.Errorf("there's no dungeon called %q, only %s", s.Dungeon, strings.Join(ids, ", "))
	}
	c.Fight = PracticeFight() + 1 + i
	return c, nil
}

func (s StartSetup) setup() (RunSetup, error) {
	c, err := s.Choice()
	if err != nil {
		return RunSetup{}, err
	}
	return c.Setup(s.Seed)
}
