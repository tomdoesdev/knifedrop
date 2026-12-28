package headless

import (
	"cmp"
	"fmt"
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

// Setup writes a choice out in full, so old recordings survive changes to how you start.
func (c Choice) Setup(cat *sim.Catalog, seed uint64) (RunSetup, error) {
	c.Delve = cmp.Or(c.Delve, cat.Delves()[0].ID)
	c.Adventurer = cmp.Or(c.Adventurer, cat.Adventurers()[0].ID)
	if _, ok := cat.FindDelve(c.Delve); !ok {
		return RunSetup{}, noDelve(cat, c.Delve)
	}
	if !c.Adventurer.Known(cat) {
		return RunSetup{}, fmt.Errorf("there's no adventurer called %q", c.Adventurer)
	}
	shape := sim.TheBoard()
	return RunSetup{
		Seed:    seed,
		Content: cat.Version(), Version: sim.RulesVersion,
		Bringing: Bringing{
			Adventurer: c.Adventurer, Health: sim.StartingHealth,
			Classes: Classes{Class: c.Adventurer.Kind(cat).Class},
		},
		Delve: DelveSetup{ID: c.Delve, Shape: &shape},
	}, nil
}

func noDelve(cat *sim.Catalog, id string) error {
	var ids []string
	for _, d := range cat.Delves() {
		ids = append(ids, d.ID)
	}
	return fmt.Errorf("there's no delve called %q, only %s", id, strings.Join(ids, ", "))
}
