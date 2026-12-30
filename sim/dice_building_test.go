package sim

import (
	"testing"

	"knifedrop/internal/check"
)

// What you build is what you roll from then on, and it's still there after you save.
func TestABuiltDieLastsForTheRun(t *testing.T) {
	cat := testCatalog()
	own, err := diePart{puts: "debug_weighted", oneSide: true}.changed(cat, OwnDie{Kind: PlainDie}, 1)
	check.NoError(t, err)
	r := cat.twoFights(1, Setup{Adventurer: "debug_roller", Class: "debug_flipper", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_any"}, Dice: []OwnDie{own}})
	net := r.Fight.Net(r.Fight.Dice[0])
	check.ErrorIf(t, net.Sides[0].Shows != 6, "side 1 shows %d", net.Sides[0].Shows)
	again, _, err := throughJSON(t, mustSave(t, r)).Continue(cat)
	check.NoError(t, err)
	check.ErrorIf(t, !again.OwnDice[0].same(own), "you have %s, not %s", again.OwnDice[0], own)
}

// Two with the same effect add up. One that's only there for cards to ask for does nothing the second time.
func TestAddingWouldDoSomething(t *testing.T) {
	cat := testCatalog()
	for _, tc := range []struct {
		die  string
		adds diePart
		side int
		want error
	}{
		{"plain_die:debug_jagged", diePart{puts: "debug_jagged"}, 0, nil},
		{"plain_die:debug_wolf", diePart{puts: "debug_wolf", oneSide: true}, 3, ErrNoChange}, // it's on that side already
		{"plain_die:debug_wolf@3", diePart{puts: "debug_wolf"}, 0, nil},
		{"debug_spirit_die", diePart{puts: "debug_spirit"}, 0, ErrNoChange},
		{"plain_die:debug_weighted@2", diePart{puts: "debug_shaved", oneSide: true}, 2, nil},
		{"debug_loaded_die:debug_jagged", diePart{puts: "debug_jagged"}, 0, ErrDieFull},
	} {
		_, err := tc.adds.changed(cat, enchanted(t, tc.die)[0], tc.side)
		check.ErrorIf(t, err != tc.want, "%s with %s: %v, not %v", tc.die, tc.adds.puts, err, tc.want)
	}
}

// Every way to take one works, and nothing you're offered is missing.
func TestEveryWayToBuildIsLegal(t *testing.T) {
	p := &Person{Catalog: testCatalog(), OwnDice: enchanted(t, "plain_die", "plain_die", "debug_loaded_die")}
	offers := StopID("debug_carver").kind(p.Catalog).Offers
	for i, want := range []int{2, 2 * dieSides, 2 * dieSides, 2 * dieSides, 2} {
		ways := p.waysToTake(i, offers[i])
		check.ErrorIf(t, len(ways) != want, "%s: %d ways, not %d", offers[i].Name, len(ways), want)
	}
}

func TestWritingYourDice(t *testing.T) {
	for _, text := range []string{"plain_die", "debug_loaded_die:debug_jagged", "plain_die:debug_wolf@6:debug_jagged"} {
		o, err := ReadOwnDie(text)
		check.NoError(t, err)
		check.ErrorIf(t, o.String() != text, "%s came back as %s", text, o)
	}
}
