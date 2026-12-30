package sim

import (
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"

	"knifedrop/internal/check"
)

// shippedDefinitions runs the real registration functions. Rules about the
// shipped game should not restrict tiny test libraries or user-supplied paths.
func shippedDefinitions(t *testing.T) []*definition {
	t.Helper()
	lib := &Catalog{}
	if _, err := lib.compile(os.DirFS("../assets/content")); err != nil {
		t.Fatal(err)
	}
	lib.shipped = len(lib.files)
	in, err := lib.declarations()
	check.NoError(t, err)
	t.Cleanup(in.L.Close)
	all := in.written
	check.NoError(t, in.readAll())
	check.FatalIf(t, len(all) == 0, "no definitions found")
	return all
}

// A new field in the Go reader must not silently turn a one-off effect into
// a rule. Only these facts belong directly on the corresponding definitions.
var contentFacts = map[string][]string{
	"placeholder":  {"times", "divide", "add", "minimum", "cap", "round_up", "reveal"},
	"adventurer":   {"slots", "recovery", "dice"},
	"ability":      {"charges", "targeted"},
	"aura":         {"bad", "hidden", "lasts", "max_stacks"},
	"card":         {"cost", "charge", "targeted", "suits"},
	"chain":        {"consecutive"},
	"delve_card":   {"hidden", "elite", "from_row"},   // what you're told about it, and where it's dealt
	"delve_stop":   {"picks", "from_row", "merchant"}, // how many offers, where it's dealt, and whether stock persists
	"die":          {"holds"},                         // how many enchantments you can add
	"enchantment":  {"bad", "shows"},                  // what its side shows is a fact about the die
	"effect":       {"bad", "once_a_turn", "marker", "consumes_own_stacks"},
	"enemy":        {"fixed_start", "health", "worth"},
	"item":         {"cost", "charges", "targeted"},
	"overexertion": {"locks", "leaves"}, // what the rules cost you
}

func TestContentUsesHooks(t *testing.T) {
	all := shippedDefinitions(t)
	collected := map[string]bool{}
	for _, d := range all {
		// Something you can see, collect and spend, such as a spirit, may do nothing until a card uses it.
		if d.kind == "aura" && !d.flag("hidden") && d.number("max_stacks", 1) > 1 {
			collected[d.id] = true
		}
	}
	for _, d := range all {
		checkFacts(t, d)
		checkScriptRoles(t, d.where, d.fields, map[*lua.LTable]bool{})
		check.ErrorIf(t, d.kind == "effect" && d.flag("marker") && !collected[d.id], "%s: describe shipping effects with hooks instead of markers", d.where)
	}
}

// New shipped scripts must choose their role, including starred item
// activations. Keep sign inference available to older external libraries.
func checkScriptRoles(t *testing.T, where string, fields *lua.LTable, seen map[*lua.LTable]bool) {
	t.Helper()
	if seen[fields] {
		return
	}
	seen[fields] = true
	if fields.RawGetString(onUse).Type() == lua.LTFunction {
		check.ErrorIf(t, fields.RawGetString("role").String() == "" || fields.RawGetString("role") == lua.LNil, "%s: give scripted on_use an explicit role", where)
	}
	fields.ForEach(func(_, v lua.LValue) {
		if child, ok := v.(*lua.LTable); ok {
			checkScriptRoles(t, where, child, seen)
		}
	})
}

// Inspect the reader's requested types as well as the authored data. Even
// an unused optional field is a new way for Go to encode special behavior.
func checkFacts(t *testing.T, d *definition) {
	t.Helper()
	for field, kind := range d.read {
		if kind != lua.LTBool && kind != lua.LTNumber {
			continue
		}
		// A numeric answer to a registered hook is still an aura modifier.
		if kind == lua.LTNumber && When(field).modifier() {
			continue
		}
		check.ErrorIf(t, !slices.Contains(contentFacts[d.kind], field), "%s %s.%s: use an aura or general hook for behavior", d.where, d.kind, field)
	}
}

// Unplayed cards, maintained auras and combat modifiers share the same arithmetic.
func (w When) modifier() bool {
	return w == beforeBreath || w == "how_much" || slices.Contains(asked, w)
}

// Bundle the defining item and class with their supporting content. The game
// also loads arbitrary file systems, so the layout belongs in a repo test.
func TestContentLocations(t *testing.T) {
	for _, d := range shippedDefinitions(t) {
		file, _, _ := strings.Cut(d.where, ":")
		id := d.id
		want := map[string]string{
			"adventurer": "adventurers.lua", "delve": "dungeons.lua",
			"class": path.Join("classes", id, "class.lua"), "item": path.Join("items", id+".lua"),
		}
		if name := want[d.kind]; name != "" && name != file {
			t.Errorf("%s move %s %q to %s", d.where, d.kind, id, name)
		}
	}
}

// TestContentFields is also a live field reference (mise run fields). A
// hook can take either a list or a function, so keep both observed types.
// Individual readers still decide which combinations work together.
func TestContentFields(t *testing.T) {
	fields := map[string]map[string]bool{}
	for _, d := range shippedDefinitions(t) {
		if fields[d.kind] == nil {
			fields[d.kind] = map[string]bool{}
		}
		for field, kind := range d.read {
			fields[d.kind][field+" ("+kind.String()+")"] = true
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(fields)) {
		t.Run(kind, func(t *testing.T) {
			t.Log(strings.Join(slices.Sorted(maps.Keys(fields[kind])), ", "))
		})
	}
}
