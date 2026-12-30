package sim

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	lua "github.com/yuin/gopher-lua"

	"knifedrop/internal/check"
)

// Exercise every declared signature, including calls reserved for Lua.
// The builder can omit any optional suffix and combine supported options.
func TestActionSignatures(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
	direct := CombatOptions().Use.Actions
	for name, op := range deeds {
		spec, _ := DescribeAction(name)
		call := written{name: name}
		for i, arg := range spec.Args {
			if arg.Optional {
				op.bind(L, call)
			}
			call.args = append(call.args, exampleArgument(i, arg.Kind))
		}
		op.bind(L, call)
		check.ErrorIf(t, slices.Contains(direct, name) != (op.say != nil && op.bend == nil), "%s has inconsistent availability and card wording", name)
		call.args = append(call.args, exampleOptions(L, spec)...)
		checkSurvivesJSON(t, op.bind(L, call))
	}
}

// Everything a deed knows has to survive being written down, or something about it isn't data.
func checkSurvivesJSON(t *testing.T, d Deed) {
	t.Helper()
	b, err := json.Marshal(d)
	check.NoError(t, err)
	var again Deed
	check.NoError(t, json.Unmarshal(b, &again))
	check.ErrorIf(t, !reflect.DeepEqual(d, again), "%s came back as %+v, want %+v", b, again, d)
}

// Only these two do nothing by themselves. Something else looks for them.
func TestEveryDeedDoesSomething(t *testing.T) {
	for name, k := range deeds {
		passive := k.stops || name == "shuffle_in"
		check.ErrorIf(t, (k.do == nil) != passive, "%s: does something = %t", name, k.do != nil)
		check.ErrorIf(t, k.vague && k.hits == nil && k.lands == nil, "%s can't be in a plan, so it can't be vague there", name)
	}
}

// Asking about the target mustn't turn a swap of two ranks into a swap with the target.
func TestSwapOfTwoRanksWithACheck(t *testing.T) {
	cat := withContent(t, `card { id = "debug_shuffle", name = "Shuffle", cost = "free", on_use = { swap(2, 3, { check = "target_health", op = ">", threshold = 0 }) } }`)
	f := cat.fightWith(cat.NewEnemy("debug_skeleton", 0), cat.NewEnemy("debug_archer", 1), cat.NewEnemy("debug_ogre", 2))
	k := CardID("debug_shuffle").kind(cat)
	check.ErrorIf(t, !k.Targeted, "it needs an enemy to ask about")
	k.Play(f, 0)
	for i, at := range []Rank{0, 2, 1} {
		check.ErrorIf(t, f.Enemies[i].At != at, "%s is at %s, want %s", f.Enemies[i].ID, f.Enemies[i].At, at)
	}
}

// Vary the ranks so the same inputs also work for a fixed swap.
func exampleArgument(i int, kind string) lua.LValue {
	switch kind {
	case "number", "rank", "term":
		return lua.LNumber(i + 1)
	case "damage_type":
		return lua.LString("fire")
	}
	return lua.LString("example")
}

func exampleOptions(L *lua.LState, spec ActionSpec) []lua.LValue {
	if spec.Movement {
		return []lua.LValue{lua.LString("allow_immobilized")}
	}
	options := L.NewTable()
	if spec.Target == "selected" {
		options.RawSetString("target", lua.LString("all"))
	}
	if spec.canScale() {
		options.RawSetString("value", lua.LString("one"))
	}
	if spec.Discount {
		options.RawSetString("discount", lua.LNumber(1))
	}
	return []lua.LValue{options}
}

// Trigger metadata must reject the same combinations as loading a draft.
// In particular, the facts available on hit differ from those at turn start.
func TestActionContexts(t *testing.T) {
	hooks := AuraHooks()
	for _, tc := range []struct {
		when         When
		action, call string
		ok           bool
	}{
		{onDeath, "get_up", "get_up()", true},
		{onHit, "get_up", "get_up()", false},
		{onBlow, "leech", "leech(n)", true},
		{onTurn, "leech", "leech(n)", false},
		{onKill, "spill", "spill(n)", true},
		{onAttack, "spill", "spill(n)", false},
		{beforeFight, "block", "block(2)", false},
		{onPlay, "damage_beside", "damage_beside(50)", false},
		{onHit, "damage_beside", "damage_beside(50)", true},
	} {
		if slices.Contains(hooks[tc.when].Actions, tc.action) != tc.ok {
			t.Errorf("wrong availability for %s on %s", tc.action, tc.when)
		}
		checkActionContext(t, tc.when, tc.call, tc.ok)
	}
}

func checkActionContext(t *testing.T, when When, call string, valid bool) {
	t.Helper()
	_, err := loadDebug(`effect { id = "debug_example", name = "Example", text = "Example", ` + string(when) + ` = { ` + call + ` } }`)
	if (err == nil) != valid {
		t.Errorf("%s = %s: valid = %v, error = %v", when, call, valid, err)
	}
}

func TestActionMeasures(t *testing.T) {
	hooks := AuraHooks()
	for _, w := range []When{onTurn, onHealthLoss, onEnemyLoss, onAttack} {
		allowed := w == onHealthLoss || w == onEnemyLoss
		if slices.Contains(hooks[w].Values, "health_before") != allowed {
			t.Errorf("unexpected health_before support at %s", w)
		}
		checkActionContext(t, w, `heal(1,{value="health_before"})`, allowed)
		checkActionContext(t, w, `heal(1,{check="fire",op="=",threshold=1})`, allowed)
	}
}

// A tool may reorder or filter any options without changing the next load.
func TestIndependentActionOptions(t *testing.T) {
	opts := CombatOptions()
	opts.Metrics["has"].Subjects[0] = "bad"
	opts.Targets[0].ID = "bad"
	opts.Endings[untilHit] = "bad"
	fresh := CombatOptions()
	if fresh.Metrics["has"].Subjects[0] == "bad" || fresh.Targets[0].ID == "bad" || fresh.Endings[untilHit] == "bad" {
		t.Fatal("editor mutated shared action options")
	}
}
