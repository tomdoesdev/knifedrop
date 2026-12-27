package sim

import (
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"
)

// shippedDefinitions runs the real registration functions. Rules about the
// shipped game should not restrict tiny test libraries or user-supplied paths.
func shippedDefinitions(t *testing.T) []*definition {
	t.Helper()
	lib := &library{}
	if err := lib.compile(os.DirFS("../assets/content")); err != nil {
		t.Fatal(err)
	}
	lib.shipped = len(lib.files)
	in, err := lib.declarations()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(in.L.Close)
	all := in.written
	if err := in.readAll(); err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("no definitions found")
	}
	return all
}

// A new field in the Go reader must not silently turn a one-off effect into
// a rule. Only these facts belong directly on the corresponding definitions.
var contentFacts = map[string][]string{
	"adventurer": {"slots", "recovery"},
	"aura":       {"bad", "lasts", "max_stacks"},
	"card":       {"cost", "ground", "targeted"},
	"chain":      {"consecutive"},
	"delve_stop": {"quiet", "picks"}, // where it is, and how many of its offers you can take
	"effect":     {"bad", "once_a_turn", "marker"},
	"enemy":      {"fixed_start", "health"},
	"item":       {"cost", "charges", "targeted"},
}

func TestContentUsesHooks(t *testing.T) {
	for _, d := range shippedDefinitions(t) {
		checkFacts(t, d)
		checkMarker(t, d)
	}
}

// Inspect the reader's requested types as well as the authored data. Even
// an unused optional field is a new way for Go to encode special behavior.
func checkFacts(t *testing.T, d *definition) {
	t.Helper()
	for field, kind := range d.read {
		if kind != lua.LTBool && kind != lua.LTNumber {
			continue
		}
		if !slices.Contains(contentFacts[d.kind], field) {
			t.Errorf("%s %s.%s: use an aura or general hook for behavior", d.where, d.kind, field)
		}
	}
}

// Wet is queried by other effects. It's a label, so it doesn't need a deed.
func checkMarker(t *testing.T, d *definition) {
	t.Helper()
	if d.kind != "effect" || !d.flag("marker") {
		return
	}
	if d.id != "wet" {
		t.Errorf("%s %s: describe the behavior with hooks instead of another marker", d.where, d.id)
	}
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
