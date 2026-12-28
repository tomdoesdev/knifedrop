package sim

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Changing an effect in Lua is enough to change the displayed value too.
func TestLuaDescriptions(t *testing.T) {
	lib, err := loadDebug(`card { cost=1,id = "x", name = "X", description = "Hit for {damage} and heal {heal}.", on_use = { damage(11), heal(2) } }`)
	check.NoError(t, err)
	words := lib.cards["x"].Description
	if words.String() != "Hit for 11 damage and heal 2 health." || words[1].Icon != SignDamaging || words[3].Icon != SignHealing {
		t.Fatalf("unexpected words: %+v", []Span(words))
	}
}

// Repeating a Lua action must not overwrite the amount from the first match.
func TestFirstDescriptionQuantity(t *testing.T) {
	lib, err := loadDebug(`card { cost=1, id="x", name="X", description="Heal {heal}.", on_use={heal(2), heal(5)} }`)
	check.NoError(t, err)
	got := lib.cards["x"].Description.String()
	check.ErrorIf(t, got != "Heal 2 health.", "first heal: %s", got)
}

// A typo should fail while loading content, before anyone draws the card.
func TestInvalidDescriptions(t *testing.T) {
	for _, text := range []string{"{damage}", "{dodge}", "{dodge_cost}", "{healing}", "{range}", "{heal", "heal}", "{}", " "} {
		_, err := loadDebug(`card { cost=1,id = "x", name = "X", description = "` + text + `", on_use = { heal(7) } }`)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "description"), "%q: got %v", text, err)
	}
}

// Only the first hit gets what lasts until your next attack. Vulnerability belongs to one particular
// target and should disappear from the description as soon as we aim away.
func TestFlurryDescription(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0), cat.NewEnemy("debug_ogre", 1))
	f.giveAura(You, "fierce", 3, Term{Until: untilAttack})
	f.giveAura(You, "fierce", 2, Term{})
	f.giveAura(f.Enemies[0].num, "vulnerability", 3, Term{Until: untilHit})
	card := made("debug_three_hits")[0]
	f.Hand = []Card{card}
	if got := f.Describe(card).String(); got != "Deal 6+2×3 damage." {
		t.Fatal(got)
	}
	for at, want := range []string{"Deal 9+2×3 damage.", "Deal 6+2×3 damage."} {
		p := mustPredict(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: Rank(at)})
		lost, words := p.Losses, p.Words
		if words.String() != want || lost[Rank(at)] != 15-at*3 {
			t.Errorf("at %d: %s, lost %v", at, words.String(), lost)
		}
	}
	if got := card.Kind(cat).Description.String(); got != "Deal 3×1 damage." {
		t.Fatal("preview changed the deck: " + got)
	}
}

// A condition can grant a bonus even when neither the card nor the player
// has a damage buff. Only highlight the part earned by meeting the condition.
func TestBonusQuantities(t *testing.T) {
	for _, test := range []struct {
		card  CardID
		icon  string
		bonus bool
	}{
		{"debug_hit", SignDamaging, false},
		{"debug_hit", SignBlocking, true},
		{"debug_block", SignBlocking, false},
		{"debug_chain_hit", SignBonusCard, true},
		{"debug_set_up", SignBonusCard, true},
		{"debug_set_up", SignExerting, false},
		{"debug_draw", SignDrawing, false},
		{"debug_recover_and_end", SignExerting, false},
	} {
		k := test.card.Kind(testCatalog())
		span, ok := find(slices.Concat(k.Description, k.Critical), func(s Span) bool { return s.Icon == test.icon })
		check.ErrorIf(t, !ok || span.Boosted != test.bonus, "%s: expected %s with bonus=%t, got %+v", test.card, test.icon, test.bonus, span)
	}
}

// The top and bottom templates can use the same placeholder independently.
func TestCriticalTemplate(t *testing.T) {
	lib, err := loadDebug(`card { cost=1,id="x", name="X", description="Deal {damage}. Gain {block}.", critical="Gain {block}.", on_use={damage(3), block(1)}, range={3,4}, in_range={block(5)} }`)
	check.NoError(t, err)
	c := lib.cards["x"]
	if c.Description.String() != "Deal 3 damage. Gain 1 block." || c.Critical.String() != "Gain 5 block." {
		t.Fatal(c.Description, c.Critical)
	}
}
