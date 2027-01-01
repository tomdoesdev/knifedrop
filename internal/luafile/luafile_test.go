package luafile

import (
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// A list with a name in it would lose one or the other, so whoever wrote it should hear about it.
func TestListsCannotHaveNames(t *testing.T) {
	for text, want := range map[string]string{
		`fight { { id = "rat" }, { id = "bat" } }`:                `[{"id":"rat"},{"id":"bat"}]`,
		`fight { foe = { id = "rat" } }`:                          `{"foe":{"id":"rat"}}`,
		`fight {}`:                                                `null`,
		`fight { { id = "rat" }, second = { id = "bat" } }`:       `such as "second"`,
		`fight { foes = { { id = "rat" }, second = "whatever" }}`: `such as "second"`,
	} {
		got := ""
		err := Run(fstest.MapFS{"x.lua": {Data: []byte(text)}}, "x.lua", Words{"fight": func(b []byte) error {
			got = string(b)
			return nil
		}})
		if err != nil {
			got = err.Error()
		}
		check.ErrorIf(t, !strings.Contains(got, want), "%s: got %s, want %s", text, got, want)
	}
}

// An entry is worked out once, when a script first asks. Nothing else is
// there, and a script only changes its own copy.
func TestLazyTable(t *testing.T) {
	asked := map[string]int{}
	entry := func(name string, v any) func() any { return func() any { asked[name]++; return v } }
	see := Lazy{"hand": entry("hand", []any{"jab", "guard"}), "self": entry("self", map[string]any{"health": 7}), "draw": entry("draw", 4)}
	for body, want := range map[string]int{
		`return {n=#see.hand+#see.hand}`:                         4,
		`see.self.health=100 return {n=see.self.health}`:         100,
		`return {n=see.self.health}`:                             7,
		`if see.seed==nil and see[1]==nil then return {n=1} end`: 1,
		`see.hand=nil return {n=#see.hand}`:                      2,
	} {
		var pack struct{ F Script }
		check.NoError(t, Decode("x", []byte(`return {f=function(see) `+body+` end}`), &pack))
		var got struct{ N int }
		check.NoError(t, pack.F.Call(&got, see))
		check.ErrorIf(t, got.N != want, "%s: %d, want %d", body, got.N, want)
	}
	check.ErrorIf(t, asked["draw"] != 0 || asked["self"] != 2 || asked["hand"] > 3, "asked for %v", asked)
}

// Lua keeps the last of two entries with the same name, and a pasted one would
// replace the first. Names in different tables have nothing to do with each other.
func TestRepeatedNames(t *testing.T) {
	type pack struct{ Cards, Moves map[string]struct{ Cost int } }
	for text, want := range map[string]string{
		"return {\ncards={jab={cost=1},\njab={cost=2}}}":        "x line 3: this table already has jab on line 2",
		"return {cards={},cards={}}":                            "already has cards",
		"local a={cost=1,cost=2} return {cards={jab=a}}":        "already has cost",
		"return {cards={jab={cost=1}},moves={jab={cost=1}}}":    "",
		"local p={cards={jab={}}} p.cards.jab.cost=2; return p": "",
	} {
		err := Decode("x", []byte(text), &pack{})
		check.ErrorIf(t, (err == nil) != (want == "") || err != nil && !strings.Contains(err.Error(), want), "%s: got %v", text, err)
	}
	means := Words{"fight": func([]byte) error { return nil }}
	err := Run(fstest.MapFS{"x.lua": {Data: []byte(`fight { foe = 1, foe = 2 }`)}}, "x.lua", means)
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "already has foe"), "got %v", err)
}

// Every file has the same limit, and a mistake never comes with what Lua was
// doing at the time.
func TestProblemsAreShort(t *testing.T) {
	for text, want := range map[string]string{
		`while true do end`:                 "instruction limit",
		`local a return a.b`:                "attempt to index",
		`fight { attack = function() end }`: "a function can’t describe anything",
	} {
		means := Words{"fight": func([]byte) error { return nil }}
		err := Run(fstest.MapFS{"x.lua": {Data: []byte(text)}}, "x.lua", means)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "traceback"), "%s: got %v", text, err)
	}
	err := Decode("x", []byte(`local a return a.b`), new(struct{}))
	check.ErrorIf(t, err == nil || strings.Contains(err.Error(), "traceback"), "got %v", err)
}
