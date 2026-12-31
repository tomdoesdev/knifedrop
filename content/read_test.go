package content

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

// The one check here on the content that ships. Everything else changes a copy
// of the test pack, so a designer can rename or remove anything.
func TestShippedPack(t *testing.T) {
	p, err := Load(os.DirFS("../assets/core"))
	if err != nil {
		t.Fatal(err)
	}
	for id := range p.Scripts {
		r, err := p.Call(id, 1)
		if err != nil || r.Op == "" {
			t.Fatalf("hook %s: %v %v", id, r, err)
		}
	}
}

func TestRestrictions(t *testing.T) {
	for _, tc := range []struct{ src, part string }{
		{"return os.time()", "globals"},
		{"while true do end", "instruction limit"},
		{"return {cards={a={damag=1}}}", "damag"},
		{"return {classes={a={deck={[2]='gap'}}}}", "list"},
		{"local n=1; return {scripts={f=function() return n end}}", "captures"},
		{"return {scripts={f=function() return 'a'..'b' end}}", "concatenation"},
	} {
		_, err := Load(fstest.MapFS{"core.lua": {Data: []byte(tc.src)}})
		if err == nil || !strings.Contains(err.Error(), tc.part) {
			t.Errorf("%s: %v", tc.src, err)
		}
	}
}

func TestAuthorErrors(t *testing.T) {
	original, err := os.ReadFile("../testdata/core/core.lua")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ old, new, want string }{
		{`belt = {"lantern", "hook"}`, `belt = {"missing"}`, "unknown reference missing"},
		{`belt = {"lantern", "hook"}`, `belt = {"hook","hook","hook","hook","hook","hook","hook"}`, "at most six"},
		{`action="peek", charges=1`, `action="peek", charges=0`, "positive tool charges"},
		{`action="peek"`, `action="play"`, "unknown stack action"},
		{`art="hook"`, `art="../hero"`, "icon under stacks/gear"},
		{`classes = {`, `cards2={},classes = {`, "cards2"},
		{`charges=4`, `charges=0`, "positive ability charges"},
		{`refresh="fight"`, `refresh="day"`, "ability refresh"},
		{`action="rotate"`, `action="unknown"`, "unsupported die ability"},
		{`cost="any",charges=4`, `cost="any and any",charges=4`, "one die socket"},
		{`cost="any",charges=4`, `cost="charge:6",charges=4`, "one die socket"},
		{`cost="any",charges=4`, `cost="mark:ghost",charges=4`, "unknown reference"},
		{`turn={class="pugilist"`, `turn={class="shaman"`, "foreign class ability"},
		{`cards = {`, `cards = { bad={name="Bad",art="guard",cost="free",class="pugilist",reveal={"alien"}},alien={class="other",name="Alien",art="jab",cost="free"},`, "foreign class card"},
		{`rewards = {`, `rewards = { cross={cards={pugilist="other"}},`, "unknown reference"},
		{"cost=\"high\"", "cost=\"unknown\"", "unknown cost"},
		{"ability=\"turn\"", "ability=\"missing\"", "unknown reference"},
		{"opening={\"fight\",\"chest\",\"event\"}", "opening={\"fight\",\"chest\",\"chest\"}", "impossible opening"},
		{"opening={\"camp\"", "opening={\"fight\"", "offer Camp"},
		{"opening={\"fight\"", "opening={\"portal\"", "exit must start hidden"},
	} {
		s := strings.Replace(string(original), tc.old, tc.new, 1)
		_, err := Load(fstest.MapFS{"core.lua": {Data: []byte(s)}})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("expected %s, got %v", tc.want, err)
		}
	}
}

// An editor-visible action must resolve to a handler. Unknown operations
// are rejected even when called independently of the Lua loader.
func TestActionRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range Actions() {
		if seen[a.Name] || a.apply == nil || a.Name == "" {
			t.Fatalf("duplicate or incomplete action %q", a.Name)
		}
		seen[a.Name] = true
	}
	if (Request{Op: "missing"}).Apply(nil) == nil {
		t.Fatal("unknown operation ignored")
	}
}
