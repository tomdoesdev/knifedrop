package play

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

const project = "../.."

const first = `{"kdh":1,"kind":"test","pack":"test","seed":7,"class":"pugilist","chapter":"gaol","lua":"{enemies={{id='warrior'},{id='bow',hp=5}},hand={'jab','haymaker','guard'},faces={6,5,1,2}}"}`

func tested(lines ...string) (int, error) {
	return Test(os.DirFS(project), "it", []byte(first+"\n"+strings.Join(lines, "\n")))
}

// These are the project's own tests by text. Each has to check something.
func TestFiles(t *testing.T) {
	names, err := filepath.Glob(project + "/testdata/kdh/*.jsonl")
	check.NoError(t, err)
	check.FatalIf(t, len(names) == 0, "there are no tests by text")
	for _, name := range names {
		text, err := os.ReadFile(name)
		check.NoError(t, err)
		_, err = Test(os.DirFS(project), filepath.Base(name), text)
		check.NoError(t, err)
	}
}

func TestChecksThatHold(t *testing.T) {
	for _, l := range []string{
		`{"expect":{"foes.count":2,"foes.2.health":5,"foes.2.name":"Archer","hand.1.name":"Jab","dice.1.value":6,"decision":"fight"}}`,
		`{"play":"jab","on":1,"dice":[6],"expect":{"foes.1.health":3,"did.2.kind":"hit","did.2.to":"1 Skeleton Warrior","hand.count":2}}`,
		`{"try":{"play":"haymaker","on":2,"dice":[6]},"expect":{"forecast.foes.2.dies":true,"forecast.certain":true}}`,
		`{"play":"haymaker","on":1,"dice":[1],"fails":"dice"}`,
		`{"play":"haymaker","on":1,"dice":[6,5],"fails":"dice"}`,
		`{"expect":{"can.redraw":true,"can.charge":false,"hand.2.playable":true}}`,
	} {
		n, err := tested(l)
		check.ErrorIf(t, err != nil || n == 0, "%s: %v", l, err)
	}
	n, err := tested(`{"redraw":["guard"]}`, `{"expect":{"can.redraw":false}}`, `{"ability":1,"expect":{"ability":0}}`, `{"ability":5,"fails":"now"}`)
	check.ErrorIf(t, err != nil || n != 3, "%d checks: %v", n, err)
}

// A test that proves nothing, or not what it says, has to fail.
func TestChecksThatProveNothing(t *testing.T) {
	for l, why := range map[string]string{
		`{"end":true}`:                                                      "checks nothing",
		`{"expect":{}}`:                                                     "needs something",
		`{"expect":{"foes.1.health":14}}`:                                   "foes.1.health is 15, not 14",
		`{"expect":{"foes.1.health":"15"}}`:                                 `is 15, not "15"`,
		`{"expect":{"foes.1.hp":15}}`:                                       "no \"foes.1.hp\" now. There is: auras",
		`{"expect":{"foes.3.health":0}}`:                                    "no \"foes.3.health\"",
		`{"expect":{"health":null}}`:                                        "not <nil>",
		`{"expect":{"forecast.incoming":7}}`:                                "no \"forecast.incoming\"",
		`{"play":"jab","on":1,"dice":[6],"fails":"on"}`:                     "allows this move",
		`{"play":"haymaker","on":1,"dice":[1],"fails":"on"}`:                "not only because of \"on\"",
		`{"play":"haymaker","on":1,"fails":"dice"}`:                         "say which dice",
		`{"play":"haymaker","on":9,"dice":[1],"fails":"dice"}`:              "nothing at 9",
		`{"play":"haymakr","on":1,"dice":[1],"fails":"dice"}`:               "no \"haymakr\"",
		`{"play":"haymaker","on":1,"dice":[4],"fails":"dice"}`:              "no roll shows 4",
		`{"play":"haymaker","on":1,"dice":[1],"fails":"because"}`:           "can’t fail because",
		`{"end":true,"fails":"now"}`:                                        "allows this move",
		`{"play":"haymakr","fails":"now"}`:                                  "no \"haymakr\"",
		`{"rest":true,"fails":"now"}`:                                       "nobody would expect",
		`{"play":"jab","on":1,"dice":[6],"fails":"dice","expect":{"hp":1}}`: "no result",
		`{"play":"jab","dice":[6],"fails":"on"}`:                            "say who",
		`{"try":{"end":true,"expect":{"health":1}}}`:                        "next to try",
		`{"play":"jab","on":2,"dice":[6],"expect":{"foes.2.turns":2}}`:      "no \"foes.2.turns\"",
		`{"look":"hand","expect":{"health":50}}`:                            "nothing to check",
	} {
		_, err := tested(l)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v, want %q", l, err, why)
	}
}

func TestFirstLineOfATest(t *testing.T) {
	line := "\n" + `{"expect":{"health":50}}`
	for swap, why := range map[string]string{
		`"kind":"test">"kind":"log"`:      "use -replay",
		`"pack":"test">"pack":"core"`:     "own content changes",
		`"class":"pugilist",>`:            "a class and a chapter",
		`"kdh":1>"kdh":2`:                 "the version",
		`"seed":7>"sed":7`:                "line 1",
		`"seed":7>"seed":7,"luafile":"x"`: "not both",
		`"seed":7>"seed":7,"rules":12`:    "only a log",
		`'bow'>'baw'`:                     "baw",
	} {
		from, to, _ := strings.Cut(swap, ">")
		_, err := Test(os.DirFS(project), "it", []byte(strings.Replace(first, from, to, 1)+line))
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), why), "%s: %v, want %q", swap, err, why)
	}
}

// An effect that breaks has to be expected, whenever it happens. Anything
// else in the test still counts.
func TestBrokenEffectsFailATest(t *testing.T) {
	const scripts = `scripts={half=function() return {op='block',amount=0.5} end},enemies={brute={name='Brute',art='archer',hp=30,moves={'cut'},effects={{when='WHEN',script='half',text='x'}}}}`
	broken := strings.NewReplacer(`{id='warrior'}`, `{id='brute'}`, `faces={6,5,1,2}}`, `faces={6,5,1,2},add={`+scripts+`}}`).Replace(first)
	for _, c := range []struct{ when, line, why string }{
		{"turn", `{"expect":{"foes.count":2}}`, "Left out by mistake: enemies.brute effect 1 on turn"},
		{"turn", `{"expect":{"skipped.count":1}}`, ""},
		{"turn", `{"play":"jab","on":1,"dice":[6],"expect":{"foes.1.health":18}}`, "effect 1 on turn"},
		{"turn", `{"play":"jab","on":1,"dice":[6],"expect":{"skipped.count":0}}`, "effect 1 on turn"},
		{"turn", `{"charge":"jab","fails":"now"}`, "effect 1 on turn"},
		{"struck", `{"expect":{"foes.count":2}}`, ""},
		{"struck", `{"play":"jab","on":1,"dice":[6]}`, "Left out by mistake: enemies.brute effect 1 on struck"},
		{"struck", `{"play":"jab","on":1,"dice":[6],"expect":{"foes.1.health":30}}`, "foes.1.health is 18, not 30\nthe test doesn’t expect this"},
		{"struck", `{"play":"jab","on":1,"dice":[6],"expect":{"skipped.1.when":"struck"}}`, ""},
		{"struck", `{"play":"jab","on":1,"dice":[6],"expect":{"skipped.count":0}}`, "skipped.count is 1, not 0"},
	} {
		_, err := Test(os.DirFS(project), "it", []byte(strings.Replace(broken, "WHEN", c.when, 1)+"\n"+c.line))
		check.ErrorIf(t, (err == nil) != (c.why == "") || err != nil && !strings.Contains(err.Error(), c.why), "%s %s: %v, want %q", c.when, c.line, err, c.why)
	}
}
