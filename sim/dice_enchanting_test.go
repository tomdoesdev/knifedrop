package sim

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// You're offered every different die to enchant, and every side if it only goes on one.
func TestEveryDieYouCouldEnchantIsLegal(t *testing.T) {
	for _, tc := range []struct {
		class ClassID
		card  CardID
		kind  CommandKind
		want  int
	}{
		{"debug_keeper", "debug_free_sharpen", PlayCard, 2}, // 2 of the 3 are the same
		{"debug_keeper", "debug_sharpen", PlayCard, 3},      // paying with a 3 leaves both kinds, and paying with the 5 leaves the 3s
		{"debug_etcher", "debug_any", UseAbility, 2 * dieSides},
	} {
		f := withDice(t, 1, tc.class, enchanted(t, "plain_die", "plain_die", "plain_die"), tc.card)
		check.NoError(t, f.SetDice(facesUp(3, 3, 5)))
		ways := slices.DeleteFunc(f.Legal(), func(c Command) bool { return c.Kind != tc.kind })
		for _, c := range ways {
			check.NoError(t, f.Check(c))
			_, err := f.Predict(c)
			check.NoError(t, err)
		}
		check.ErrorIf(t, len(ways) != tc.want, "%s: %d ways, want %d: %+v", tc.card, len(ways), tc.want, ways)
		check.ErrorIf(t, len(f.passing) != 0, "%s: a preview left %v", tc.card, f.passing)
	}
}

// What a fight does to your dice never reaches the ones you have for the run.
func TestTheRunKeepsItsDiceAsTheyWere(t *testing.T) {
	cat := testCatalog()
	r := cat.twoFights(1, Setup{Adventurer: "debug_roller", Class: "debug_etcher", Health: 50, MaxHealth: 50, Deck: []CardID{"debug_pay_wolf"}, Dice: enchanted(t, "plain_die", "plain_die:debug_lively")})
	f := r.Fight
	mustDo(t, r, Command{Kind: UseAbility, Die: f.Dice[1].Num, Side: 4})
	mustDo(t, r, f.Suggest(Command{Kind: PlayCard, Num: f.Hand[0].Num}))
	check.ErrorIf(t, len(f.passing) != 2, "the fight has %v", f.passing)
	check.ErrorIf(t, !slices.EqualFunc(r.OwnDice, enchanted(t, "plain_die", "plain_die:debug_lively"), OwnDie.same), "you have %+v", r.OwnDice)

	again, _, err := throughJSON(t, mustSave(t, r)).Continue(cat)
	check.NoError(t, err)
	check.ErrorIf(t, stateOf(again) != stateOf(r), "got  %s\nwant %s", stateOf(again), stateOf(r))
}

// Someone without dice has none to choose, so it does nothing.
func TestEnchantingWithoutDice(t *testing.T) {
	f := testCatalog().fightWith(testCatalog().NewEnemy("debug_ogre", 0))
	f.Hand = []Card{{ID: "debug_free_sharpen", Num: 900}}
	mustApply(t, f, Command{Kind: PlayCard, Num: 900})
	check.ErrorIf(t, len(f.passing) != 0, "you have %v", f.passing)
}

func TestEnchantingIsChecked(t *testing.T) {
	const card = `card { id = "debug_x", name = "X", cost = "1-6", on_use = { %s } }`
	const effect = `effect { id = "debug_x", name = "X", text = "?", on_turn = { %s } }`
	const enemy = `enemy { id = "debug_x", name = "X", health = 5, plan = { { prepare = "waits", on_land = { %s } } } }`
	for _, tc := range []struct{ in, does, want string }{
		{card, `enchant("debug_missing")`, "no enchantment"},
		{card, `enchant("debug_jagged", { dice = "middle" })`, "can't pick dice by"},
		{card, `enchant("debug_jagged", { turns = 100 })`, "at most 99 turns"},
		{card, `enchant("debug_jagged", { target = "all" })`, "target"},
		{card, `enchant("debug_padded", { side = true })`, "only goes on the whole die"},
		{card, `flip_die(), enchant("debug_jagged")`, "flip_die"},
		{effect, `enchant("debug_jagged")`, "has to say which dice"},
		{enemy, `enchant("debug_cracked")`, "has to say which dice"},
		{enemy, `enchant("debug_cracked", { dice = "paid" })`, "you aren't paying"},
	} {
		text := strings.Replace(tc.in, "%s", tc.does, 1)
		_, err := Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"test.lua": {Data: []byte(text)}})
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), tc.want), "%s\ngave %v, and should say %q", text, err, tc.want)
	}
}

func TestEnchantmentsSayWhatTheyChange(t *testing.T) {
	cat := testCatalog()
	for id, want := range map[EnchantmentID]string{
		"debug_weighted": "this side shows 6",
		"debug_spirit":   "Debug Wolf goes on sides 1 and 2, and Debug Hawk goes on sides 5 and 6",
		"debug_jagged":   "each hit does 2 more damage",
	} {
		got := id.kind(cat).Words(cat)
		check.ErrorIf(t, got != want, "%s: %q, want %q", id, got, want)
	}
}
