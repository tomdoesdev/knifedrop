package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// The game shows a break over whoever it happened to.
func TestBreakingSaysWhere(t *testing.T) {
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_rat", 0), cat.NewEnemy("debug_ogre", 1))
	f.damage(1, 30, Physical)
	events := f.takeEvents()
	i := slices.IndexFunc(events, func(e Event) bool { return e.Kind == EnemyBroken })
	check.ErrorIf(t, i < 0 || events[i].Target != 1 || events[i].Name != "Debug Ogre", "got %+v, want to be told the Ogre at r2 was broken", events)
}

// Every forecast of a break has to come true, and no break can come as a surprise.
func TestBreaksAreForecast(t *testing.T) {
	broken := 0
	for _, taken := range []int{0, 18, 19, 23, 24, 29} {
		for _, id := range []CardID{"debug_hit", "debug_loud_hit", "debug_delay_hit", "debug_delay"} {
			broken += checkBreak(t, id, taken)
		}
	}
	check.ErrorIf(t, broken < 5, "only %d broke, so this checks very little", broken)
}

// checkBreak plays a card at an Ogre that has already taken some damage, and
// counts what it broke.
func checkBreak(t *testing.T, id CardID, taken int) int {
	t.Helper()
	cat := testCatalog()
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0))
	f.Enemies[0].taken = taken
	f.Hand = made(id)
	want := mustPredict(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num}).Breaks
	check.FatalIf(t, f.Enemies[0].taken != taken, "looking changed the fight")
	events := mustApply(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	got := countWhere(events, func(e Event) bool { return e.Kind == EnemyBroken })
	check.ErrorIf(t, got > 0 != want, "%s after %d damage broke %d, but the forecast was %v", id, taken, got, want)
	return got
}
