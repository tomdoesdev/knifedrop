package sim

import (
	"regexp"
	"strings"
	"testing"

	lua "github.com/yuin/gopher-lua"

	"knifedrop/internal/check"
)

// docs/writing.md has the rules for what a player reads. These are the ones a test can check.

// mostWords is as many as a sentence can have.
const mostWords = 25

var (
	fullStop = regexp.MustCompile(`[.!?](?:\s|$)`)
	unclear  = regexp.MustCompile(`(?i)\b(pips?|breath|blows?|spots?|positions?|neighbou?rs?|kills?|reeling|turn end|gets? in your way|XP|HP|e\.g|i\.e)\b|[/·•—–]`)
)

// Check evaluated strings, including single quotes, concatenation and nested
// enemy plans. Source matching also used to mistake comments for player text.
func TestContentIsInPlainLanguage(t *testing.T) {
	read := 0
	seen := map[*lua.LTable]bool{}
	for _, d := range shippedDefinitions(t) {
		read += checkWords(t, d.where, d.fields, seen)
	}
	check.ErrorIf(t, read < 100, "it only found %d things to read", read)
}

// Lua permits shared and cyclic tables. Visit each table only once.
func checkWords(t *testing.T, where string, fields *lua.LTable, seen map[*lua.LTable]bool) int {
	t.Helper()
	if seen[fields] {
		return 0
	}
	read := 0
	seen[fields] = true
	fields.ForEach(func(key, value lua.LValue) {
		switch v := value.(type) {
		case *lua.LTable:
			read += checkWords(t, where, v, seen)
		case lua.LString:
			switch key.String() {
			case "text", "description", "critical", "passive", "prepare", "winds_up":
				read++
				checkPlain(t, where+key.String(), string(v))
			}
		}
	})
	return read
}

func checkPlain(t *testing.T, path, text string) {
	t.Helper()
	if word := unclear.FindString(text); word != "" {
		t.Errorf("%s: %q uses %q. docs/writing.md says what to write", path, text, word)
	}
	for _, sentence := range fullStop.Split(text, -1) {
		if n := len(strings.Fields(sentence)); n > mostWords {
			t.Errorf("%s: a sentence has %d words, and the most is %d: %q", path, n, mostWords, sentence)
		}
	}
}
