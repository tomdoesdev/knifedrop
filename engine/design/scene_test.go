package design

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

var start = engine.Start{Seed: 7, Class: "pugilist", Chapter: "gaol"}

func opened(t *testing.T, lua string) engine.View {
	t.Helper()
	r, _, err := Open(os.DirFS("../../testdata/core"), start, lua)
	check.NoError(t, err)
	return r.View()
}

func TestSceneSetsTheFight(t *testing.T) {
	v := opened(t, `{enemies={{id="warrior"},{id="bow",dead=true},{id="bow",hp=5}}, hand={"jab","haymaker","guard"}, draw={"guard","guard"}, faces={6,5,1,6}, hp=20, coins=3}`)
	b := v.Combat
	check.ErrorIf(t, v.Number != 1 || v.HP != 20 || v.Coins != 3, "started with %+v", v)
	check.ErrorIf(t, len(b.Hand) != 3 || b.Hand[0].Name != "Jab" || b.Hand[1].Name != "Haymaker" || b.Hand[2].Name != "Guard" || b.Draw != 5, "hand %+v", b.Hand)
	check.ErrorIf(t, b.Rolls[0].Value != 6 || b.Rolls[1].Value != 5 || b.Rolls[2].Value != 1 || b.Rolls[3].Value != 6, "rolled %+v", b.Rolls)
	check.ErrorIf(t, b.Foes[0].HP != 15 || b.Foes[1].HP != 0 || b.Foes[2].HP != 5, "line %+v", b.Foes)
}

// Opening effects see the hand and dice you chose, and happen once.
func TestSceneOpensLikeAnyFight(t *testing.T) {
	v := opened(t, `{enemies={{id="warrior"}}, gear={"ring","ring"}, hand={"jab"}}`)
	check.ErrorIf(t, v.Combat.Block != 4, "block %d, not 2 for each ring", v.Combat.Block)
}

// Naming one thing leaves the rest of the luck alone.
func TestSceneKeepsOtherLuck(t *testing.T) {
	plain := opened(t, `{enemies={{id="warrior"}}}`).Combat
	same := opened(t, `{enemies={{id="warrior"}}, hand={"jab"}}`).Combat
	for i, r := range plain.Rolls {
		check.ErrorIf(t, same.Rolls[i].Value != r.Value, "die %d changed", i+1)
	}
}

func TestSceneAddsContent(t *testing.T) {
	v := opened(t, `{enemies={{id="rat"}}, deck={"bite","jab"}, hand={"bite"}, add={
		cards={bite={name="Bite",art="jab",cost="free",damage=3}},
		enemies={rat={name="Rat",art="archer",hp=4,moves={"cut"}}}}}`)
	check.ErrorIf(t, v.Combat.Hand[0].Name != "Bite" || v.Combat.Foes[0].Name != "Rat", "%+v", v.Combat)
}

// What you carved is on your own dice, by their place, whatever room it is.
func TestSceneWithCarvedDice(t *testing.T) {
	for _, place := range []string{``, `enemies={{id="warrior"}}, `, `room="wares", phase=2, `} {
		v := opened(t, `{`+place+`carved={{die=2,face=3,mark="ember",enchant="keen"},{die=4,binding="warm"},{die=2,face=3,mark="wolf"}},
			add={enchants={keen={name="Keen",effects={{when="played",op="block",amount=1}}}}, bindings={warm={name="Warm",effects={{when="rolled",op="block",amount=1}}}}}}`)
		side := v.Dice[1].Faces[2]
		check.ErrorIf(t, side.Mark != "Wolf" || side.Enchant != "Keen" || v.Dice[3].Binding != "Warm", "%q: %+v", place, v.Dice)
		check.ErrorIf(t, v.Dice[0].Binding != "" || v.Dice[0].Faces[2].Enchant != "", "%q: another die changed: %+v", place, v.Dice[0])
	}
}

func TestSceneInOtherPlaces(t *testing.T) {
	v := opened(t, `{room="wares", coins=5, phase=2}`)
	check.ErrorIf(t, v.Decision != engine.Visit || v.Phase != 2 || v.Coins != 5, "%+v", v)
	v = opened(t, `return {upgrades=2, hp=1}`)
	check.ErrorIf(t, v.Decision != engine.Table || v.Upgrades != 2 || v.HP != 1, "%+v", v)
	r, _, err := Open(os.DirFS("../../testdata/core"), engine.Start{Seed: 7, Chapter: "vault"}, `{threat=1, room="line"}`)
	check.NoError(t, err)
	check.ErrorIf(t, r.View().Combat.Foes[2].Intent != "Rush", "threat changed nothing: %+v", r.View().Combat.Foes[2])
}

// A binding can check the mark on a roll that caused a break. Only a mix
// of marked and unmarked faces leaves the answer open before borrowing.
func TestBorrowedMarkOnBreak(t *testing.T) {
	for _, tc := range []struct {
		die, carve string
		open       bool
		incoming   int
	}{
		{"bone", "", false, 7},
		{"cinder", "", false, 1},
		{"bone", `,{die=4,face=1,mark="ember"}`, true, 7},
	} {
		r, _, err := Open(os.DirFS("../../testdata/core"), start, `{enemies={{id="shield"},{id="warrior"}},
			dice={"bone","bone","bone","`+tc.die+`"},carved={{die=4,binding="breaker"}`+tc.carve+`},
			add={bindings={breaker={name="Breaker",effects={{when="rolled",op="damage",amount=5,rank=1},
				{when="broken",op="block",amount=6,only={mark="ember"}}}}}}}`)
		check.NoError(t, err)
		before, err := r.Fingerprint()
		check.NoError(t, err)
		v := r.View()
		f, err := r.Forecast(engine.Command{Action: "borrow", Number: v.Number, Source: v.Dice[3].ID})
		check.NoError(t, err)
		check.ErrorIf(t, f.Uncertain || f.Open != tc.open || f.Incoming != tc.incoming, "%+v gave incoming=%d open=%t uncertain=%t", tc, f.Incoming, f.Open, f.Uncertain)
		after, err := r.Fingerprint()
		check.NoError(t, err)
		check.ErrorIf(t, before != after, "forecast changed the run")
	}
}

// After the room, the chapter goes on with all the rooms it had.
func TestSceneGoesOn(t *testing.T) {
	r, _, err := Open(os.DirFS("../../testdata/core"), start, `{room="hoard"}`)
	check.NoError(t, err)
	_, err = r.Play(r.Choices()[0]) // take what's in the chest
	check.NoError(t, err)
	v, usual := r.View(), opened(t, "")
	for i := range v.Stacks {
		check.ErrorIf(t, v.Stacks[i].Name != usual.Stacks[i].Name, "stack %d is %s, not %s", i+1, v.Stacks[i].Name, usual.Stacks[i].Name)
	}
}

func TestSceneRefusesMistakes(t *testing.T) {
	for lua, why := range map[string]string{
		`{enemies={{id="warrior"}}, room="line"}`: "not both",
		`{hand={"jab"}}`:                                    "need a fight",
		`{room="wares", hand={"jab"}}`:                      "isn’t a fight",
		`{room="sentries", draw={"jab"}}`:                   "set hand too",
		`{room="sentries", hand={"wolf"}}`:                  `no "wolf"`,
		`{room="sentries", hand={"jab","jab","jab","jab"}}`: `no "jab" left`,
		`{room="sentries", faces={1}}`:                      "each of your 4 dice",
		`{room="sentries", faces={1,2,3,7}}`:                "sides 1 to 6",
		`{room="nowhere"}`:                                  "unknown room",
		`{room="unknown"}`:                                  "turns into another",
		`{room="gate", phase=2}`:                            "last one",
		`{hp=51}`:                                           "hp goes from 1 to 50",
		`{phase=3}`:                                         "phase goes from 1 to 2",
		`{threat=1}`:                                        "threat goes from 0 to 0",
		`{enemies={{id="warrior",hp=16}}}`:                  "from 1 to 15",
		`{enemies={{id="warrior",dead=true}}}`:              "alive",
		`{enemies={{id="warrior",hp=0}}}`:                   "dead=true",
		`{hp=0}`:                                            "hp goes from 1",
		`{phase=0}`:                                         "phase goes from 1",
		`{room="sentries", hand={}}`:                        "hand is empty",
		`{enemies={}}`:                                      "enemies is empty",
		`{enemies={{id="warrior"}}, add={rewards={scene={name="Gold",coins=9}}}}`: "another name",
		`{enemies={{id="dragon"}}}`:                                          "dragon",
		`{enemies={{id="warrior"}}, add={cards={jab={name="Mine"}}}}`:        "already in the pack",
		`{add={belt={"hook"}}}`:                                              "can’t change",
		`{carved={}}`:                                                        "carved is empty",
		`{carved={{die=1,face=1}}}`:                                          "carved 1: say which",
		`{carved={{die=5,face=1,mark="ember"}}}`:                             "die goes from 1 to 4",
		`{carved={{die=1,mark="ember"}}}`:                                    "face goes from 1 to 6",
		`{carved={{die=1,face=7,mark="ember"}}}`:                             "face goes from 1 to 6",
		`{carved={{die=1,face=1,mark="ember"},{die=2,face=1,mark="frost"}}}`: "carved 2: there’s no such mark",
		`{carved={{die=1,face=1,binding="warm"}}}`:                           "leave out face",
		`{carved={{die=1,binding="warm"}}}`:                                  "no such mark, enchant or binding",
		`{carved={{die=1,face=1,carving={mark="ember"}}}}`:                   "carving: unknown field",
		`{enemys={}}`: "enemys",
		`{enemies={{id="warrior"}}, deck={"jab","prep"}, hand={"jab"}, add={cards={prep={name="Prep",art="jab",cost="free",block=1,starts=true}}}}`: "always starts",
	} {
		_, _, err := Open(os.DirFS("../../testdata/core"), start, lua)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v, want %q", lua, err, why)
	}
}

// Nobody can go on with a scene as if it were their own run, and it never
// changes the pack that other runs use.
func TestSceneIsNotASave(t *testing.T) {
	files := os.DirFS("../../testdata/core")
	c, err := engine.Load(files)
	check.NoError(t, err)
	r, _, err := Open(files, start, `{enemies={{id="warrior"}}}`)
	check.NoError(t, err)
	data, err := r.Save()
	check.NoError(t, err)
	_, err = c.Restore(data)
	check.ErrorIf(t, err != engine.ErrOther, "restored: %v", err)
	_, err = c.Replay(r.Recording())
	check.ErrorIf(t, err != engine.ErrOther, "replayed: %v", err)
}

// A scene can start with a comment, and say that someone owns nothing.
func TestSceneWithoutGear(t *testing.T) {
	v := opened(t, "-- Nothing on.\n{gear={}, hp=4}")
	check.ErrorIf(t, len(v.Gear) != 0 || v.HP != 4, "%+v", v)
}

// Whatever happens as the fight begins isn't lost.
func TestSceneTellsItsOpening(t *testing.T) {
	lua := `{room="sentries", gear={"bomb"}, hp=9, add={gear={bomb={name="Bomb",art="guard",effects={{when="turn",op="lose",amount=8,to="player"}}}}}}`
	r, steps, err := Open(os.DirFS("../../testdata/core"), start, lua)
	check.NoError(t, err)
	lost := 0
	for _, s := range steps {
		if s.Kind == "lose" {
			lost += s.Amount
		}
	}
	check.ErrorIf(t, r.View().HP != 1 || lost != 8, "at %d health, and %d was told", r.View().HP, lost)
}

// An empty place never had anyone in it, so nothing is left there to end.
func TestSceneLeavesNothingOnTheDead(t *testing.T) {
	data, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	text := strings.NewReplacer(`{enemy="bow",move="rush"}`, `{enemy="warrior",aura="burn",stacks=1}`,
		`classes = {`, `auras={burn={name="Burn",turns=2,effects={{when="turn",op="block",amount=1,to="self"}}}}, classes = {`).Replace(string(data))
	files := fstest.MapFS{"core.lua": {Data: []byte(text)}}
	r, _, err := Open(files, engine.Start{Seed: 7, Chapter: "vault"}, `{threat=1, enemies={{id="warrior",dead=true},{id="warrior"}}}`)
	check.NoError(t, err)
	foes := r.View().Combat.Foes
	check.ErrorIf(t, len(foes[0].Auras) != 0 || len(foes[1].Auras) != 1, "%+v", foes)
}

// Enemies choose once everyone is in place, so one that starts out hurt is already
// in the plan that fits.
func TestSceneWithAWoundedEnemy(t *testing.T) {
	foes := opened(t, `{enemies={{id="wolf"},{id="wolf",hp=3}}, add={enemies={wolf={name="Wolf",art="warrior",hp=30,moves={"cut"},plans={{only={health=30},moves={"cleave"}}}}}}}`).Combat.Foes
	check.ErrorIf(t, foes[0].Intent != "Cut" || foes[1].Intent != "Cleave", "%s, %s", foes[0].Intent, foes[1].Intent)
}
