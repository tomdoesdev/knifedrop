package words

import (
	"slices"
	"testing"

	core "knifedrop/content"
	"knifedrop/engine/player"
	"knifedrop/internal/check"
)

// Whoever gave an aura gets the health that it takes, and not whoever has it.
func TestWhoRecoversFromADrain(t *testing.T) {
	p := &core.Pack{}
	for _, c := range []struct {
		to    string
		enemy bool
		want  string
	}{
		{"self", false, "At the start of your turn · Lose 4 health, and whoever gave this recovers as much"},
		{"player", false, "At the start of your turn · Lose 4 health, and whoever gave this recovers as much"},
		{"self", true, "At the start of your turn · It loses 4 health, and whoever gave this recovers as much"},
		{"player", true, "At the start of your turn · You lose 4 health, and whoever gave this recovers as much"},
		{"all", true, "At the start of your turn · Everyone except whoever gave this loses 4 health, and whoever gave this recovers as much"},
		{"others", true, "At the start of your turn · Every other enemy except whoever gave this loses 4 health, and whoever gave this recovers as much"},
		{"enemies", false, "At the start of your turn · Every enemy except whoever gave this loses 4 health, and whoever gave this recovers as much"},
	} {
		got := Aura(p, core.Aura{Effects: []core.Effect{{When: "turn", Op: "drain", Amount: 4, To: c.to}}}, 1, c.enemy)
		check.ErrorIf(t, !slices.Equal(got, []string{c.want}), "%s: %q", c.to, got)
	}
	own := Traits(p, []core.Effect{{When: "hit", Op: "drain", Amount: 4, To: "target"}})
	check.ErrorIf(t, own[0] != "After its attack lands · You lose 4 health, and it recovers as much", "%q", own)
}

// Bonuses count for every hit, so they say so.
func TestBonusesOnEveryHit(t *testing.T) {
	c := player.Card{Damage: 2, Hits: 3, Mark: "Ember", Bonus: 5, RankBonus: 2, BonusRanks: []int{1}}
	got := DescribeCard(c).Lines
	want := []string{"+2 to each hit at rank 1", "Deal 2 damage", "Hit 3 times", "+5 to each hit with Ember"}
	check.ErrorIf(t, !slices.Equal(got, want), "%q", got)
}

// A dead enemy has no move, so nothing of it lands.
func TestLands(t *testing.T) {
	for want, e := range map[string]player.Enemy{
		"now":                  {Intent: "Cry"},
		"this turn":            {Intent: "Cry", Due: 1},
		"won’t land this turn": {Intent: "Cry", Due: 1, Stopped: true},
		"in 2 turns":           {Intent: "Cry", Due: 2},
	} {
		if got := Lands(e); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
