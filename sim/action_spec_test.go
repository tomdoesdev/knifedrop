package sim

import (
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
		action := op.bind(L, call)
		check.ErrorIf(t, slices.Contains(direct, name) != (action.say != nil), "%s has inconsistent availability and card wording", name)
		call.args = append(call.args, exampleOptions(L, spec)...)
		op.bind(L, call)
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

// Every priced symbol must map back to its own action deterministically.
func TestActionSymbols(t *testing.T) {
	for name, op := range deeds {
		if op.Sign == "" {
			continue
		}
		if got := (Sign{Means: op.Sign}).ActionName(); got != name {
			t.Errorf("%s uses %q, already assigned to %s", name, op.Sign, got)
		}
	}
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
