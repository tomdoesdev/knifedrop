package sim

import (
	"slices"
	"testing"
)

// Each preview uses real combat logic. Repeated previews must neither spend
// the first-hit bonus nor move the actual target or charge the boots.
func TestEquipmentPreviews(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: []CardID{"punch"}, Equipped: []CardID{"iron_boots", "hookblade"}}, lineUp([]EnemyID{"ogre"}))
	checkPreview(t, f, f.Equipped[0], 0, 3)
	if f.Enemies[0].At != 0 || f.Equipped[0].Spent != 0 || f.QuickUsed {
		t.Fatal("preview changed the fight")
	}
	mustApply(t, f, Command{Kind: Activate})
	checkPreview(t, f, f.Hand[0], 1, 9)
	mustApply(t, f, Command{Kind: PlayCard, Target: 1})
	if f.Enemies[0].Health != 34 {
		t.Fatal("actual punch disagreed with preview")
	}
}

// A second hover must produce the same forecast as the first.
func checkPreview(t *testing.T, f *Fight, c Card, at Rank, want int) {
	t.Helper()
	for range 2 {
		if got := f.Forecast(c, at)[at]; got != want {
			t.Fatalf("%s preview dealt %d, want %d", c.ID, got, want)
		}
	}
}

// Swapping ends the passive immediately. It never recalls the card that was
// already granted and never puts the temporary card in the permanent deck.
func TestGrantedCardOutlivesEquipment(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Deck: []CardID{"greatsword", "punch"}, Equipped: []CardID{"burning_gauntlet"}}, lineUp([]EnemyID{"ogre"}))
	mustApply(t, f, Command{Kind: Activate})
	blade := slices.Index(idsOf(f.Hand), CardID("greatsword"))
	mustApply(t, f, Command{Kind: PlayCard, Index: blade, Remove: []int{f.Equipped[0].Num}})
	if !f.Hand[1].Bonus() || f.Hand[1].Spare() || f.Graveyard[0].Spent != 1 {
		t.Fatal("swap lost the grant or restored the spent charge")
	}
	if n := f.Forecast(f.Hand[0], 0)[0]; n != 6 {
		t.Fatalf("punch after removal dealt %d", n)
	}
	mustApply(t, f, Command{Kind: PlayCard, Index: 1})
	if f.Exertion != 4 || f.Graveyard[1].ID != "flamethrower" || len(SingleFight(f).Deck()) != 3 {
		t.Fatal("grant cost or destination changed")
	}
}

// Buckler block expires at the start of the next turn. Count the gains inside
// the enemy phase so a second miss cannot inadvertently grant another three.
func TestBucklerTriggersOnce(t *testing.T) {
	f, _ := NewFight(1, Setup{Health: 50, MaxHealth: 50, Equipped: []CardID{"buckler"}}, lineUp([]EnemyID{"skeleton", "skeleton"}))
	for range 2 {
		for _, e := range f.Enemies {
			f.miss(e.num)
		}
		if f.Block != 3 {
			t.Fatalf("two misses granted %d block", f.Block)
		}
		f.startTurn(nil)
	}
}
