package sim

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// uneven is a dungeon with one kind of fight, for trying mistakes in it.
func uneven(fight string) string {
	return `delve { id = "d", name = "D", text = "?", keeper = "debug_boss", on_win = function() end, on_notice = function() end,
		equipment = { finds = { "debug_sword" }, choices = 1, owned = 0, copies = 2, salvage = 1 },
		fights = { { ` + fight + ` } }, levels = { { meets = { "debug_pack" } } },
		stacks = { goal = 1, padding = "debug_fight", camp = "debug_camp", threat = { fight = 1, elite = 1, service = 1 },
			piles = { { name = "A", orders = { { "debug_pack" } } }, { name = "B", orders = { { "debug_pack" } } }, { name = "C", orders = { { "debug_pack" } } } } } }`
}

// Turning every setting off leaves an empty list, which is fine.
func TestNoKindsOfFight(t *testing.T) {
	cat := withContent(t, strings.Replace(uneven(""), "fights = { {  } }", "fights = {}", 1))
	plan, ok := cat.FindDelve("d")
	check.ErrorIf(t, !ok || len(plan.Fights) > 0, "it should have no kinds of fight: %v", plan.Fights)
}

// An aura can come and go in the middle of a fight. An enemy keeps the damage it's taken.
func TestEnemyHealthFollowsItsAuras(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0)) // 46 health
	e := &f.Enemies[0]
	e.Health -= 10
	step := func(what string, health, most int) {
		t.Helper()
		check.ErrorIf(t, e.Health != health || e.MaxHealth() != most, "%s: %d of %d health, want %d of %d", what, e.Health, e.MaxHealth(), health, most)
	}
	f.SetAura(e.num, AuraStack{Aura: "debug_small", Stacks: 1})
	step("with half as much again", 59, 69)
	f.takeGrants(func(g grant) bool { return g.aura == "debug_small" })
	step("without it", 46, 46)
	f.SetAura(e.num, AuraStack{Aura: "debug_big", Stacks: 1})
	step("with half as much", 23, 23)
	f.takeGrants(func(g grant) bool { return g.aura == "debug_big" })
	step("with all of it back", 46, 46)
}

// The percentage counts Fierce, and the player is told what it comes from.
func TestEnemyDamageScales(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0)) // 3 damage
	e := f.Enemies[0]
	f.SetAura(e.num, AuraStack{Aura: "fierce", Stacks: 1})
	f.SetAura(e.num, AuraStack{Aura: "debug_boss", Stacks: 1})
	hit := f.outgoing(e, e.move())
	check.ErrorIf(t, hit.total() != 6, "it hits for %d, want 6: %v", hit.total(), hit)
	check.ErrorIf(t, hit[len(hit)-1].What != "Debug Boss", "the last part should name the aura: %v", hit)
}
