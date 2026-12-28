package sim

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Grouping and percentages round at different points. Reading a modifier
// again after the bar changes must use the new value on the same fight.
func TestModifierArithmetic(t *testing.T) {
	cat := withContent(t, `
effect { id = "debug_scaling", name = "Scaling", text = "Scale by {n}",
  before_attack = n * (exertion / 4), before_heal = n * size / 100 }
aura { id = "debug_scaling", name = "Scaling", effects = { debug_scaling = 3 } }
`)
	f := cat.workshopFight("debug_scaling")
	for bar, want := range map[int]int{7: 3, 8: 6} {
		f.Exertion = bar
		if got := f.AttackBonus(f.Hand[0]); got != want {
			t.Errorf("bonus at %d = %d, want %d", bar, got, want)
		}
	}
	if got := f.asks(You, beforeHeal, moment{size: 67}).total(); got != 2 {
		t.Fatalf("3%% of 67 = %d", got)
	}
}

// Bad arithmetic and missing actions fail when content loads, before an
// encounter or builder preview can try to use a partial definition.
func TestModifierErrors(t *testing.T) {
	for field, want := range map[string]string{
		"before_attack = size":           "has no size",
		"before_heal = size / 0":         "positive whole number",
		"before_hit = n / attacks":       "positive whole number",
		"before_heal = -2":               "nonnegative whole number",
		`play_as = { missing = "junk" }`: "needs a playable card",
	} {
		_, err := loadDebug(`effect { id = "debug_bad", name = "Bad", text = "broken", ` + field + ` }`)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s: got %v, want %q", field, err, want)
	}
}

// A borrowed action need not be an attack. Original identity, discard and
// future unplayability survive even when the borrowed card grants block.
func TestBorrowCardAction(t *testing.T) {
	cat := withContent(t, `
effect { id = "debug_borrow", name = "Borrow", text = "Play a negative card to gain block",
  play_as = { debug_block = "junk" } }
aura { id = "debug_borrow", name = "Borrow", effects = { debug_borrow = true } }
`)
	f := cat.workshopFight("debug_borrow")
	f.Hand = made("fumble")
	card := f.Hand[0]
	check.FatalIf(t, f.Kind(card).Targeted || f.HasKeyword(card, Unplayable), "unexpected targeting or unplayable")
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	check.ErrorIf(t, f.Block != 4 || f.Exertion != 1, "block %d, exertion %d", f.Block, f.Exertion)
	check.ErrorIf(t, len(f.Discard) != 1 || f.Discard[0].ID != card.ID, "discard = %v", f.Discard)
	check.ErrorIf(t, !cat.workshopFight().HasKeyword(card, Unplayable), "action changed the base card")
}
