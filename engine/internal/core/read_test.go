package core

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCore(t *testing.T) {
	p, err := Load(os.DirFS("../../../assets/core"))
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
