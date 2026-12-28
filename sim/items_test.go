package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// Each preview uses real combat logic. Repeated previews must neither spend
// the first-hit bonus nor move the actual target or charge the boots.
func TestEquipmentPreviews(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: []CardID{"debug_hit"}, Equipped: []CardID{"debug_boots", "debug_hook"}}, lineUp(cat, []EnemyID{"debug_ogre"}))
	checkPreview(t, f, f.Equipped[0], 0, 3)
	check.FatalIf(t, f.Enemies[0].At != 0 || f.Equipped[0].Spent != 0 || f.UsedItem, "preview changed the fight")
	mustApply(t, f, Command{Kind: Activate, Num: f.Equipped[0].Num})
	checkPreview(t, f, f.Hand[0], 1, 9)
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 1})
	check.FatalIf(t, f.Enemies[0].Health != 34, "the hit disagreed with preview")
}

// A second hover must produce the same forecast as the first.
func checkPreview(t *testing.T, f *Fight, c Card, at Rank, want int) {
	t.Helper()
	for range 2 {
		if got := f.forecastLosses(c, at)[at]; got != want {
			t.Fatalf("%s preview dealt %d, want %d", c.ID, got, want)
		}
	}
}

// Playing more equipment leaves what you're wearing alone, and the card it already gave you. The
// temporary card never joins the permanent deck.
func TestPlayingEquipmentKeepsTheRest(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: []CardID{"debug_hook", "debug_hit"}, Equipped: []CardID{"debug_sword"}}, lineUp(cat, []EnemyID{"debug_ogre"}))
	mustApply(t, f, Command{Kind: Activate, Num: f.Equipped[0].Num})
	blade := slices.Index(idsOf(f.Hand), CardID("debug_hook"))
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[blade].Num})
	if !f.Hand[1].Bonus(cat) || f.Hand[1].Spare(cat) || len(f.Equipped) != 2 || f.Equipped[0].Spent != 1 {
		t.Fatal("playing equipment lost the grant or restored the spent charge")
	}
	mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[1].Num})
	check.FatalIf(t, f.Graveyard[0].ID != "debug_sword_swing" || len(SingleFight(f).Deck()) != 3, "wrong destination for the grant")
}

// Buckler block expires at the start of the next turn. Count the gains inside
// the enemy phase so a second miss cannot inadvertently grant another three.
func TestBucklerTriggersOnce(t *testing.T) {
	cat := testCatalog()
	f, _ := cat.NewFight(1, Setup{Health: 50, MaxHealth: 50, Equipped: []CardID{"debug_shield"}}, lineUp(cat, []EnemyID{"debug_skeleton", "debug_skeleton"}))
	for range 2 {
		for _, e := range f.Enemies {
			f.SetAura(e.num, AuraStack{Aura: "blinded", Stacks: 1})
			f.miss(e.num)
		}
		check.FatalIf(t, f.Block != 3, "two misses granted %d block", f.Block)
		f.startTurn(nil)
	}
}
