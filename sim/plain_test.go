package sim

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// docs/writing.md has the rules for what a player reads. These are the ones a test can check.

// mostWords is as many as a sentence can have.
const mostWords = 25

var (
	worded   = regexp.MustCompile(`\b(?:text|description|critical|passive|prepare|winds_up)\s*=\s*"((?:[^"\\]|\\.)*)"`)
	fullStop = regexp.MustCompile(`[.!?](?: |\\n|$)`)
	unclear  = regexp.MustCompile(`(?i)\b(pips?|breath|blows?|spots?|positions?|neighbou?rs?|kills?|turn end|gets? in your way|XP|HP|e\.g|i\.e)\b|[/·•—–]`)
)

func TestContentIsInPlainLanguage(t *testing.T) {
	read := 0
	for path, text := range contentText(t) {
		for _, found := range worded.FindAllStringSubmatch(text, -1) {
			read++
			checkPlain(t, path, found[1])
		}
	}
	if read < 100 {
		t.Errorf("it only found %d things to read", read)
	}
}

// contentText is what's in each Lua file, by its path.
func contentText(t *testing.T) map[string]string {
	t.Helper()
	content, all := os.DirFS("../assets/content"), map[string]string{}
	paths, err := luaFiles(content)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		text, err := fs.ReadFile(content, path)
		if err != nil {
			t.Fatal(err)
		}
		all[path] = string(text)
	}
	return all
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
