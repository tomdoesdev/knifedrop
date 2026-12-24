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
}

// StartSetup is a real run, by name. The same one with the same seed is always the
// same dungeon, until the content changes.
type StartSetup struct {
	Seed uint64 `json:"seed"`
	Choice
}

// Full fills in whatever was left out.
func (c Choice) Full() Choice {
	return Choice{
		Delve: cmp.Or(c.Delve, sim.Delves()[0].ID), Adventurer: cmp.Or(c.Adventurer, sim.Adventurers()[0].ID),
	}
}

// Setup writes a choice out in full, so old recordings survive changes to how you start.
func (c Choice) Setup(seed uint64) (RunSetup, error) {
	c = c.Full()
	if _, ok := sim.FindDelve(c.Delve); !ok {
		return RunSetup{}, noDelve(c.Delve)
	}
	if !c.Adventurer.Known() {
		return RunSetup{}, fmt.Errorf("there's no adventurer called %q", c.Adventurer)
	}
	return RunSetup{
		Seed:    seed,
		Content: sim.ContentVersion,
		Bringing: Bringing{
			Adventurer: c.Adventurer, Health: sim.StartingHealth, Baggage: slices.Clone(sim.StartingRations),
			Trees: []sim.TreeID{c.Adventurer.Kind().Tree}, Talents: []sim.TalentID{sim.BareHands}, Memories: sim.StartingMemories,
		},
		Delve: DelveSetup{ID: c.Delve},
	}, nil
}

func noDelve(id string) error {
	var ids []string
	for _, d := range sim.Delves() {
		ids = append(ids, d.ID)
	}
	return fmt.Errorf("there's no delve called %q, only %s", id, strings.Join(ids, ", "))
}
