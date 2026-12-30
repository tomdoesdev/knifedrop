package sim

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// enchanted is some dice of your own, written the way a scenario writes them.
func enchanted(t *testing.T, dice ...string) []OwnDie {
	t.Helper()
	return project(dice, func(text string) OwnDie {
		o, err := ReadOwnDie(text)
		check.NoError(t, err)
		check.NoError(t, o.Check(testCatalog()))
		return o
	})
}

func withDice(t *testing.T, seed uint64, class ClassID, dice []OwnDie, deck ...CardID) *Fight {
	t.Helper()
	cat := testCatalog()
	f, _ := cat.NewFight(seed, Setup{Adventurer: "debug_roller", Class: class, Health: 50, MaxHealth: 50, Deck: deck, Dice: dice}, []Enemy{cat.NewEnemy("debug_ogre", 0)})
	return f
}

// An enchantment can react to a roll, so a preview can't act as if it knows what you rolled.
func TestPreviewsHideEnchantedRolls(t *testing.T) {
	dice := enchanted(t, "plain_die:debug_lively", "debug_spirit_die:debug_jagged@6", "debug_low_die")
	a, b := withDice(t, 1, "debug_keeper", dice, "debug_roll", "debug_shows"), withDice(t, 1, "debug_keeper", dice, "debug_roll", "debug_shows")
	b.luck = newTray(99, len(dice)).luck
	b.Dice = slices.Clone(a.Dice)
	for _, c := range a.Legal() {
		x, _ := a.Predict(c)
		y, _ := b.Predict(c)
		check.ErrorIf(t, !reflect.DeepEqual(x, y), "command %+v gives away the next roll", c)
	}
	block := a.Block
	_, _ = a.Predict(Command{Kind: Borrow, To: 1})
	check.ErrorIf(t, a.Block != block, "a preview changed the fight")
}

// You can name every die you have, however alike they are, and find that exact one again. Another like it could be a
// different die next turn. You're only offered one of any that are alike, but you can click on either.
func TestDiceNamesFindTheSameDice(t *testing.T) {
	dice := enchanted(t, "plain_die", "plain_die", "plain_die:debug_jagged", "plain_die:debug_jagged:debug_jagged", "debug_spirit_die", "plain_die:debug_spirit", "plain_die:debug_weighted@1", "debug_same_die:debug_wolf@1")
	for seed := range uint64(40) {
		f := withDice(t, seed, "debug_matcher", dice, "debug_odd_even", "debug_charged")
		for _, c := range f.Legal() {
			checkNamed(t, f, c.Dice)
		}
		for i := range f.Dice {
			nums := project(f.Dice, func(d Die) int { return d.Num })
			checkNamed(t, f, []int{nums[i], nums[(i+1)%len(nums)]})
			checkNamed(t, f, []int{nums[(i+1)%len(nums)], nums[i]})
		}
	}
}

func checkNamed(t *testing.T, f *Fight, nums []int) {
	t.Helper()
	found, err := f.FindDice(f.NameDice(nums))
	check.NoError(t, err)
	check.ErrorIf(t, !slices.Equal(found, nums), "%v found %v, not %v", f.NameDice(nums), found, nums)
}

// You're offered each different die once, and dice that only look the same are different.
func TestEnchantedChoicesAreDistinct(t *testing.T) {
	f := withDice(t, 1, "debug_keeper", enchanted(t, "plain_die", "plain_die", "plain_die:debug_jagged"), "debug_any")
	check.NoError(t, f.SetDice(facesUp(3, 3, 3)))
	kinds := map[CommandKind]int{}
	for _, c := range f.Legal() {
		check.NoError(t, f.Check(c))
		kinds[c.Kind]++
	}
	check.ErrorIf(t, kinds[PlayCard] != 2 || kinds[UseAbility] != 2 || kinds[Borrow] != 2, "you're offered %v", kinds)
}

// A preview charges a copy of the card, so it can't leave its dice on yours.
func TestPreviewsLeaveNoDiceOnCards(t *testing.T) {
	f := withDice(t, 1, "debug_keeper", enchanted(t, "plain_die:debug_jagged"), "debug_charged")
	check.NoError(t, f.SetDice(facesUp(5, 6)))
	card := f.Hand[0].Num
	mustApply(t, f, Command{Kind: Charge, Num: card, Dice: []int{f.Dice[0].Num}})
	_, err := f.Predict(Command{Kind: Charge, Num: card, Dice: []int{f.Dice[0].Num}})
	check.NoError(t, err)
	check.ErrorIf(t, len(f.onCards[card]) != 1, "the card has %v", f.onCards[card])
}

func TestSavesKeepYourDice(t *testing.T) {
	cat := testCatalog()
	dice := enchanted(t, "debug_spirit_die:debug_jagged@6", "plain_die:debug_lively:debug_lively")
	r := cat.twoFights(1, Setup{Adventurer: "debug_roller", Class: "debug_keeper", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_charged", "debug_any"}, Dice: dice})
	f := r.Fight
	at := slices.IndexFunc(f.Hand, func(c Card) bool { return c.ID == "debug_charged" })
	mustDo(t, r, Command{Kind: Charge, Num: f.Hand[at].Num, Dice: []int{f.Dice[0].Num}})
	mustDo(t, r, Command{Kind: Borrow, To: 2})
	saved := throughJSON(t, mustSave(t, r))
	again, _, err := saved.Continue(cat)
	check.NoError(t, err)
	check.ErrorIf(t, stateOf(again) != stateOf(r), "got  %s\nwant %s", stateOf(again), stateOf(r))
	for _, wrong := range []OwnDie{{Kind: "debug_missing"}, {Kind: PlainDie, Enchantments: []Enchanted{{ID: "debug_missing"}}}, {Kind: PlainDie, Enchantments: []Enchanted{{ID: "debug_hawk"}}}, {Kind: PlainDie, Enchantments: []Enchanted{{ID: "debug_padded", Side: 1}}}, {Kind: PlainDie, Enchantments: []Enchanted{{ID: "debug_hawk", Side: 7}}}} {
		bad := throughJSON(t, mustSave(t, r))
		bad.You.OwnDice = []OwnDie{wrong}
		_, _, err := bad.Continue(cat)
		check.ErrorIf(t, err == nil, "you could carry on with %+v", wrong)
	}
}

// A save from before you had dice of your own gets the ones your adventurer starts with.
func TestOldSavesGetDice(t *testing.T) {
	cat := testCatalog()
	r := cat.twoFights(1, Setup{Adventurer: "debug_roller", Class: "debug_keeper", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_any"}})
	saved := throughJSON(t, mustSave(t, r))
	saved.You.OwnDice = nil
	again, _, err := saved.Continue(cat)
	check.NoError(t, err)
	check.ErrorIf(t, stateOf(again) != stateOf(r), "got  %s\nwant %s", stateOf(again), stateOf(r))
}

func TestEnchantmentContentIsChecked(t *testing.T) {
	const numbers = `numbers = { 1, 2, 3, 4, 5, 6 }`
	for text, want := range map[string]string{
		`die { id = "debug_x", name = "X", numbers = { 1, 2 } }`:                                                    "one for each side",
		`die { id = "debug_x", name = "X", numbers = { 1, 2, 3, 4, 5, 7 } }`:                                        "from 1 to 6",
		`die { id = "debug_x", name = "X", ` + numbers + `, enchantments = { "debug_missing" } }`:                   "no enchantment",
		`die { id = "debug_x", name = "X", ` + numbers + `, enchantments = { "debug_hawk" } }`:                      "only goes on one side",
		`enchantment { id = "debug_x", name = "X", goes_on = "top" }`:                                               "goes_on should be",
		`enchantment { id = "debug_x", name = "X", shows = 6 }`:                                                     `needs goes_on = "side"`,
		`enchantment { id = "debug_x", name = "X", goes_on = "side", shows = 7 }`:                                   "from 1 to 6",
		`enchantment { id = "odd", name = "Odd" }`:                                                                  "already means something",
		`enchantment { id = "debug_x", name = "X", sides = { "debug_hawk" } }`:                                      "one for each side",
		`enchantment { id = "debug_x", name = "X", sides = { "debug_none", false, false, false, false, false } }`:   "no enchantment",
		`enchantment { id = "debug_x", name = "X", sides = { "debug_padded", false, false, false, false, false } }`: "only goes on the whole die",
		`enchantment { id = "debug_x", name = "X", text = "?", before_cost = 1 }`:                                   "can't change what a card costs",
		`enchantment { id = "debug_x", name = "X", text = "?", on_turn = { block(1) } }`:                            "can't happen while you use a card",
		`card { id = "debug_x", name = "X", cost = "debug_missing", on_use = { block(1) } }`:                        "no enchantment",
		`card { id = "debug_x", name = "X", cost = "debug_wolf 9", on_use = { block(1) } }`:                         "cost",
	} {
		_, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"test.lua": {Data: []byte(text)}})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want), "%s\ngave %v, and should say %q", text, err, want)
	}
}

// Spending a die can hurt enemies before the card does anything, so the one you aimed at could be gone already.
func TestSpentDiceCanDefeatYourTarget(t *testing.T) {
	cat := withContent(t, `enchantment { id = "debug_blast", name = "Blast", text = "?", on_die_spent = { damage_all(5) } }`)
	for enemies, want := range map[int]Outcome{1: Won, 2: Ongoing} {
		foes := make([]Enemy, 0, enemies)
		for i := range enemies {
			foes = append(foes, cat.NewEnemy("debug_ogre", Rank(i+1)))
		}
		foes[0].Health = 5
		f, _ := cat.NewFight(1, Setup{Adventurer: "debug_roller", Class: "debug_keeper", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_high"}, Dice: []OwnDie{{Kind: PlainDie, Enchantments: []Enchanted{{ID: "debug_blast"}}}}}, foes)
		check.NoError(t, f.SetDice(facesUp(5)))
		c := Command{Kind: PlayCard, Num: f.Hand[0].Num, Target: 1, Dice: []int{f.Dice[0].Num}}
		_, err := f.Predict(c)
		check.NoError(t, err)
		mustApply(t, f, c)
		check.ErrorIf(t, f.Outcome != want, "against %d, it ended as %v", enemies, f.Outcome)
		check.ErrorIf(t, len(f.Enemies) != enemies-1 || len(f.Discard) != 1, "against %d, there are %d left, and %d in the discard pile", enemies, len(f.Enemies), len(f.Discard))
	}
}

// An editor offers what AuraHooks says a die can use, so that has to be what the loader takes.
func TestAnEditorKnowsWhatADieCanUse(t *testing.T) {
	for when, hook := range AuraHooks() {
		does := "1"
		switch {
		case hook.Stop:
			does = "{ stop() }"
		case !hook.Modifier:
			does = "{ block(1) }"
			if !slices.Contains(hook.Actions, "block") {
				continue // the next check would only be about the action
			}
		}
		_, err := Compile(os.DirFS("../assets/content"), fstest.MapFS{"test.lua": {Data: fmt.Appendf(nil, `enchantment { id = "test", name = "Test", text = "tests", %s = %s }`, when, does)}})
		check.ErrorIf(t, hook.Die != (err == nil), "%s: Die is %t, but the loader says %v", when, hook.Die, err)
	}
}

// Two sides can show the same number and still be different, so you choose the side.
func TestRollTheseToASide(t *testing.T) {
	f := withDice(t, 1, "debug_flipper", enchanted(t, "plain_die"), "debug_any")
	own := enchanted(t, "debug_spirit_die", "plain_die:debug_weighted@2:debug_jagged@6")
	_, err := f.RollThese(own, []int{4, 2})
	check.NoError(t, err)
	check.ErrorIf(t, len(f.Dice) != 2 || f.Dice[0].Shows != 4 || f.Dice[1].Shows != 6, "you have %+v", f.Dice)
	check.ErrorIf(t, len(f.Dice[1].Working()) != 1, "jagged is on the other 6, but %v works", f.Dice[1].Working())
	_, err = f.RollThese(own, []int{4, 7})
	check.ErrorIf(t, err == nil, "there's no side 7")
	events, err := f.RollThese(enchanted(t, "plain_die:debug_lively"), []int{1})
	check.NoError(t, err)
	check.ErrorIf(t, !slices.ContainsFunc(events, func(e Event) bool { return e.Kind == BlockGained }), "rolling it did nothing: %v", events)
}

// You're told what your next roll will do, but only if it's the same whichever sides come up.
func TestPreviewsOfRolling(t *testing.T) {
	cat := withContent(t, `enchantment { id = "debug_prickly", name = "Prickly", text = "lose 3 health", goes_on = "side", on_die_rolled = { hurt(3) } }`)
	for name, each := range map[string]struct {
		die    string
		loses  int
		unsure bool
	}{
		"nothing happens":  {"plain_die:debug_jagged", 0, false},
		"every side hurts": {"plain_die:debug_thorny", 2, false},
		"one side hurts":   {"plain_die:debug_prickly@2", 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			own, err := ReadOwnDie(each.die)
			check.NoError(t, err)
			f, _ := cat.NewFight(3, Setup{Adventurer: "debug_roller", Class: "debug_keeper", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_high"}, Dice: []OwnDie{own, {Kind: PlainDie}}}, []Enemy{cat.NewEnemy("debug_tough_ogre", 1)})
			turn, health := f.PreviewTurn(), f.Health
			check.ErrorIf(t, turn.Loses != each.loses || turn.Uncertain != each.unsure, "you're told %+v", turn)
			_, err = f.Apply(Command{Kind: EndTurn})
			check.NoError(t, err)
			check.ErrorIf(t, !each.unsure && health-f.Health != each.loses, "you lost %d, want %d", health-f.Health, each.loses)
		})
	}
}

// Anyone can keep or change what they're given without changing the fight it came from.
func TestDiceYouAreGivenAreCopies(t *testing.T) {
	for from, dice := range map[string]func(*Fight) []Die{
		"a copy":           func(f *Fight) []Die { return f.Copy(1).Dice },
		"what you can see": func(f *Fight) []Die { return f.Visible().Dice },
		"an ability":       func(f *Fight) []Die { return []Die{f.Bends()[0].Before} },
		"an event": func(f *Fight) []Die {
			f.emit(Event{Kind: DiceRolled, Dice: f.Dice})
			return f.takeEvents()[0].Dice
		},
	} {
		f := withDice(t, 1, "debug_flipper", enchanted(t, "plain_die:debug_jagged"), "debug_high")
		dice(f)[0].On[0].ID = "debug_padded"
		check.ErrorIf(t, f.Dice[0].On[0].ID != "debug_jagged", "changing %s changed the fight", from)
	}
	cat, who := testCatalog(), AdventurerID("debug_roller")
	who.Kind(cat).OwnDice[0] = "debug_low_die"
	check.ErrorIf(t, who.Kind(cat).OwnDice[0] != PlainDie, "changing someone's details changed the catalog")
}
