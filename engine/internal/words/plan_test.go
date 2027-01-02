package words

import (
	"slices"
	"testing"

	core "knifedrop/content"
	"knifedrop/internal/check"
)

// Players learn when an enemy changes its plan, and nothing about what comes next.
func TestPlans(t *testing.T) {
	p := &core.Pack{Auras: map[string]core.Aura{"fury": {Name: "Fury"}}}
	e := core.Enemy{Plans: []core.Plan{
		{Only: core.Check{Health: 50}},
		{Only: core.Check{Health: 30}, Stays: true},
		{Only: core.Check{Health: 10}, Text: "Close to death, it does something new."},
	}}
	for _, c := range []struct {
		now, stays int
		want       []string
	}{
		{0, 0, []string{"At 50% health or less, it changes its plan", "At 30% health or less, it changes its plan", "Close to death, it does something new"}},
		{1, 0, []string{"At 50% health or less, it changes its plan (changed)", "At 30% health or less, it changes its plan", "Close to death, it does something new"}},
		{2, 2, []string{"Close to death, it does something new"}},
		{3, 2, []string{"Close to death, it does something new (changed)"}},
	} {
		got := Plans(p, e, c.now, c.stays)
		check.ErrorIf(t, !slices.Equal(got, c.want), "%d, %d: %q", c.now, c.stays, got)
	}
	for want, only := range map[string]core.Check{
		"At rank 1 or 2, it changes its plan":                                   {Ranks: []int{1, 2}},
		"If it’s at rank 1 and it’s at 50% health or less, it changes its plan": {Ranks: []int{1}, Health: 50},
		"If you’re at 50% health or less, it changes its plan":                  {On: "player", Health: 50},
		"If any enemy is at 50% health or less, it changes its plan":            {On: "any", Health: 50},
		"If it has Fury and is at 50% health or less, it changes its plan":      {Aura: "fury", Health: 50},
		"If you have no Fury, it changes its plan":                              {On: "player", Aura: "fury", None: true},
	} {
		got := Plans(p, core.Enemy{Plans: []core.Plan{{Only: only}}}, 0, 0)
		check.ErrorIf(t, !slices.Equal(got, []string{want}), "%q", got)
	}
}
