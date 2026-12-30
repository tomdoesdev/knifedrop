package sim

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// reference is what assets/content/README.md says about a fight, and about the board.
func reference(t *testing.T) (fight, board string) {
	t.Helper()
	text, err := os.ReadFile("../assets/content/README.md")
	check.NoError(t, err)
	fight, board, found := strings.Cut(string(text), "\n## The board\n")
	check.FatalIf(t, !found, "it says nothing about the board")
	return fight, board
}

// named is everything in a list, with what goes before and after it in Lua.
func named[V any](before string, all map[string]V, after string) []string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(all)) {
		names = append(names, before+name+after)
	}
	return names
}

func wantAll(t *testing.T, text string, names []string) {
	t.Helper()
	for _, name := range names {
		check.ErrorIf(t, !strings.Contains(text, "`"+name) && !strings.Contains(text, name+"`"), "assets/content/README.md doesn't have %s", name)
	}
}

func TestReferenceHasEverything(t *testing.T) {
	fight, board := reference(t)
	wantAll(t, fight, slices.Concat(
		named("", deeds, "("),
		named("game.", gameFields, ""), named("game:", actions, "("), named("math.", mathFunctions, "("),
		named("me.", enemyFields, ""), named("aura.", momentFields, ""),
	))
	wantAll(t, board, slices.Concat(
		named("", rowDeeds, "("),
		named("row.", rowFields, ""), named("row:", rowActions, "("), named("fight.", victoryFields, ""),
		named("offer.", askingFields, ""), named("you.", youFields, ""), named("you:", youQuestions, "("),
	))
}

func TestReferenceHasEveryMoment(t *testing.T) {
	fight, _ := reference(t)
	var names []string
	for _, m := range moments {
		names = append(names, string(m.when))
	}
	for _, when := range slices.Concat(stoppable, asked) {
		names = append(names, string(when))
	}
	for _, s := range stats {
		names = append(names, string(s))
	}
	wantAll(t, fight, names)
}

// Everything it says to write has to exist.
func TestReferenceMakesNothingUp(t *testing.T) {
	fight, board := reference(t)
	for _, call := range regexp.MustCompile("`([a-z_]+)\\(").FindAllStringSubmatch(fight+board, -1) {
		name := call[1]
		check.ErrorIf(t, deeds[name] == nil && rowDeeds[name] == nil && name != "function", "assets/content/README.md has %s, which doesn't exist", name)
	}
}

// quotedRows is the first column of every table that lists names in quotes.
func quotedRows(text string) []string {
	var names []string
	for _, row := range regexp.MustCompile("(?m)^\\| `\"([a-z_]+)\"` \\| [A-Z]").FindAllStringSubmatch(text, -1) {
		names = append(names, row[1])
	}
	return names
}

// keywordsIn splits a reference into its section on keywords, and everything else.
func keywordsIn(t *testing.T, fight string) (section, others string) {
	t.Helper()
	before, after, found := strings.Cut(fight, "\n## Keywords\n")
	section, after, ends := strings.Cut(after, "\n## ")
	check.FatalIf(t, !found || !ends, "assets/content/README.md has no section on keywords")
	return section, before + after
}

func TestReferenceConditionsExist(t *testing.T) {
	fight, _ := reference(t)
	_, others := keywordsIn(t, fight)
	for _, name := range quotedRows(others) {
		if id := AuraID(name); !id.Known(testCatalog()) && !Until(name).Known() {
			t.Errorf("assets/content/README.md has the condition %s, which doesn't exist", id)
		}
	}
}

func TestReferenceHasEveryKeyword(t *testing.T) {
	fight, _ := reference(t)
	section, _ := keywordsIn(t, fight)
	var want []string
	for _, w := range EveryKeyword() {
		want = append(want, string(w))
	}
	if got := quotedRows(section); !slices.Equal(got, want) {
		t.Errorf("assets/content/README.md has the keywords %v, want %v", got, want)
	}
}
