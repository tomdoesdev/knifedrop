package sim

import (
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

func roller(t *testing.T, seed uint64, class ClassID, deck ...CardID) *Fight {
	t.Helper()
	cat := testCatalog()
	f, _ := cat.NewFight(seed, Setup{Adventurer: "debug_roller", Class: class, Health: 50, MaxHealth: 50, Deck: deck}, []Enemy{cat.NewEnemy("debug_ogre", 0)})
	return f
}

func facesUp(numbers ...int) []DieRef {
	return project(numbers, func(n int) DieRef { return DieRef{Shows: n} })
}

// Nothing you can see before you borrow, or end your turn, can depend on what you'd roll.
func TestPreviewsHideRolls(t *testing.T) {
	a, b := roller(t, 1, "debug_keeper", "debug_high", "debug_charged"), roller(t, 1, "debug_keeper", "debug_high", "debug_charged")
	b.luck = newTray(99, 4).luck
	check.NoError(t, a.SetDice(facesUp(1, 5, 3, 2)))
	check.NoError(t, b.SetDice(facesUp(1, 5, 3, 2)))
	b.Dice = slices.Clone(a.Dice)
	check.ErrorIf(t, !reflect.DeepEqual(a.PreviewTurn(), b.PreviewTurn()), "ending the turn gives away the next roll")
	check.ErrorIf(t, !reflect.DeepEqual(a.Bends(), b.Bends()), "an ability gives away the next roll")
	for _, c := range a.Legal() {
		x, _ := a.Predict(c)
		y, _ := b.Predict(c)
		check.ErrorIf(t, !reflect.DeepEqual(x, y), "command %+v gives away the next roll", c)
	}
	// A prediction carries on into the next turn. It mustn't hold a roll that anyone could read.
	g, _ := a.stop(0)
	check.ErrorIf(t, len(g.Dice) != 0, "a preview rolled %v", g.Dice)
	mustApply(t, a, Command{Kind: Borrow})
	mustApply(t, b, Command{Kind: Borrow})
	check.ErrorIf(t, len(a.Dice) != 5 || len(b.Dice) != 5, "borrowing should add a die")
}

// Borrowing uses luck of its own, so it can't change which cards you draw.
func TestBorrowingNeverChangesYourCards(t *testing.T) {
	deck := []CardID{"debug_high", "debug_odd", "debug_even", "debug_six", "debug_range", "debug_charged", "debug_evens", "debug_odd_even", "debug_costly", "debug_no_cost"}
	for seed := range uint64(20) {
		a, b := roller(t, seed, "debug_keeper", deck...), roller(t, seed, "debug_keeper", deck...)
		mustApply(t, a, Command{Kind: Borrow})
		for range 3 {
			mustApply(t, a, Command{Kind: EndTurn})
			mustApply(t, b, Command{Kind: EndTurn})
			check.ErrorIf(t, !reflect.DeepEqual(a.Hand, b.Hand), "seed %d: borrowing changed the hand", seed)
		}
	}
}

// Two dice that show the same number are one choice, and every choice offered works.
func TestDiceChoicesAreDistinct(t *testing.T) {
	f := roller(t, 1, "debug_matcher", "debug_high", "debug_charged")
	check.NoError(t, f.SetDice(facesUp(3, 3, 6, 6)))
	kinds := map[CommandKind]int{}
	for _, c := range f.Legal() {
		kinds[c.Kind]++
	}
	// High takes a 3 or a 6. So does Charged, but you can't play it yet. A 3 can match a 6, or the other way round.
	want := map[CommandKind]int{PlayCard: 2, UseAbility: 2, Charge: 2, Borrow: 1, EndTurn: 1, Redraw: 2}
	check.ErrorIf(t, !reflect.DeepEqual(kinds, want), "got %v, want %v", kinds, want)
}

// What an ability says it would do is exactly what it does.
func TestBendsAreExact(t *testing.T) {
	for _, class := range []ClassID{"debug_matcher", "debug_flipper", "debug_raiser", "debug_keeper"} {
		start := roller(t, 3, class, "debug_high")
		bends := start.Bends()
		check.ErrorIf(t, len(bends) == 0, "%s has nothing to do", class)
		for _, b := range bends {
			f := start.Copy(1)
			mustApply(t, f, b.Command)
			pile := pick(b.Keeps, f.Kept, f.Dice)
			i := slices.IndexFunc(pile, func(d Die) bool { return d.Num == b.Dice[0] })
			check.FatalIf(t, i < 0, "%s: lost the die", class)
			check.ErrorIf(t, pile[i].Shows != b.After.Shows || start.Health-f.Health != b.Loses, "%s: %+v ended with %v, and %d health", class, b, pile, f.Health)
		}
	}
}

// Charge belongs to a fight, so a card that lasts until the next one starts empty.
func TestChargeEndsWithTheFight(t *testing.T) {
	f := roller(t, 1, "debug_keeper", "debug_charged")
	check.NoError(t, f.SetDice(facesUp(5)))
	mustApply(t, f, Command{Kind: Charge, Num: f.Hand[0].Num, Dice: []int{f.Dice[0].Num}})
	check.ErrorIf(t, f.Hand[0].Charge != 5 || f.Cards[0].Charge != 0, "charge got into your own deck")
	f.Cards = nil // as if a fight had lent it to you
	f.keep(f.Hand[0].Num)
	check.ErrorIf(t, len(f.Added) != 1 || f.Added[0].Charge != 0, "kept %+v", f.Added)
}

func TestOtherAbilitiesTakeNoDice(t *testing.T) {
	f, _ := testCatalog().NewFight(1, Setup{Adventurer: "debug_marta", Health: 50, MaxHealth: 50, Deck: testDeck()}, []Enemy{testCatalog().NewEnemy("debug_target", 0)})
	for _, c := range []Command{{Kind: UseAbility, Dice: []int{1}}, {Kind: UseAbility, To: 1}} {
		check.ErrorIf(t, f.Check(c) != errArguments, "%+v gave %v", c, f.Check(c))
	}
}

func TestDiceContentIsChecked(t *testing.T) {
	for _, text := range []string{
		`card { id = "debug_x", name = "X", cost = 1, sockets = { 7 }, on_use = { block(1) } }`,
		`card { id = "debug_x", name = "X", cost = 1, sockets = {}, on_use = { block(1) } }`,
		`card { id = "debug_x", name = "X", cost = 1, sockets = { "both" }, on_use = { block(1) } }`,
		`card { id = "debug_x", name = "X", cost = 1, sockets = { { 5, 2 } }, on_use = { block(1) } }`,
		`card { id = "debug_x", name = "X", cost = 1, sockets = { 2 }, charge = 3, on_use = { block(1) } }`,
		`card { id = "debug_x", name = "X", cost = 1, on_use = { flip_die() } }`,
		`adventurer { id = "debug_x", name = "X", class = "debug_flipper", slots = 0, passive = "None", recovery = 1, ability = "debug_flip" }`,
		`adventurer { id = "debug_x", name = "X", class = "debug_flipper", slots = 0, passive = "None", dice = 4, ability = "debug_flip" }`,
	} {
		_, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"test.lua": {Data: []byte(text)}})
		check.ErrorIf(t, err == nil, "this should be refused: %s", text)
	}
}

// A cost is text, and has every kind there is.
func TestCostsInDice(t *testing.T) {
	for text, want := range map[string]DiceCost{
		"free":             {},
		"6":                {Sockets: []Socket{{From: 6, To: 6}}},
		"3+":               {Sockets: []Socket{{From: 3}}},
		"1-6":              {Sockets: []Socket{{From: 1, To: 6}}},
		"odd and 4+":       {Sockets: []Socket{{Parity: Odd}, {From: 4}}},
		"even and 2 and 2": {Sockets: []Socket{{Parity: Even}, {From: 2, To: 2}, {From: 2, To: 2}}},
		"charge 12":        {Charge: 12},
	} {
		got, ok := diceCostOf(text)
		check.ErrorIf(t, !ok || !reflect.DeepEqual(got, want), "%q is %+v, want %+v", text, got, want)
	}
	for _, text := range []string{"", "0", "7", "7+", "4-3", "1-7", "-", "+", "charge", "charge 0", "charge x", "odd and", "odd, even", "odd and odd and odd and odd", "Free", "free and odd"} {
		got, ok := diceCostOf(text)
		check.ErrorIf(t, ok, "%q shouldn't mean anything, but it's %+v", text, got)
	}
}

// A star replaces the whole cost, and not only part of it.
func TestStarsReplaceTheCost(t *testing.T) {
	cat := testCatalog()
	for i, want := range []string{"odd and even", "charge 0 of 5", "free"} {
		got := Growth{Upgrades: i}.of(cat, "debug_stars")
		check.ErrorIf(t, got.DiceCost().String() != want, "with %d stars it costs %s, want %s", i+1, got.DiceCost(), want)
	}
}
