package sim

import (
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// Exercise every declared signature, including calls reserved for Lua.
// The builder can omit any optional suffix and combine supported options.
func TestActionSignatures(t *testing.T) {
	L := lua.NewState()
	defer L.Close()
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
