package headless

import (
	"strings"
	"testing"
)

// Keep the CLI and the checked-in suite equally strict about empty groups.
// In contrast, empty collections that describe all members are useful.
func TestEmptyExpectations(t *testing.T) {
	for body, want := range map[string]string{
		`{}`:                                  "empty expect checks nothing",
		`{"health":50,"log":{}}`:              "empty log",
		`{"run":{}}`:                          "empty run",
		`{"run":{"delve":{}}}`:                "empty delve",
		`{"run":{"delve":{"stacks":{}}}}`:     "empty stacks",
		`{"run":{"delve":{"met":[true]}}}`:    `unknown field "met"`,
		`{"run":{"delve":{"price":{}}}}`:      "price needs an offer",
		`{"run":{"hides":[]}}`:                "hides needs a word",
		`{"after":{}}`:                        "after needs a card",
		`{"after":{"debug_hit":{"at":"r1"}}}`: "after debug_hit needs",
		`{"reads":{}}`:                        "reads needs a card",
		`{"costs":{}}`:                        "costs needs a card",
	} {
		_, err := Parse([]byte(`{"expect":` + body + `}`))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", body, err, want)
		}
	}
}

// Log lines and one-command messages are separate. A rejected card
// lookup should be silent even if the preceding play produced events.
func TestScenarioAssertions(t *testing.T) {
	cat := testCatalog(t)
	const start = `{"setup":{"seed":1,"hand":["debug_block"],"enemies":[{"id":"debug_ogre","at":"r1"},{"id":"debug_rat","at":"r2"}]},"expect":{"auras":{},"log":{"to_you":[],"by_you":[]},"ability_left":0}}
{"play":"debug_block","expect":{"block":4,"said":["gain 4 block"]}}
`
	const refused = `{"play":"debug_block","fails":"isn't in your hand","expect":{"quiet":true,"hand":[],"block":4}}`
	if _, err := Run(cat, "ok", strings.NewReader(start+refused)); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		`{"expect":{"said":[]}}`:                           "what it said",
		`{"expect":{"log":{"to_you":[]}}}`:                 "what happened to you",
		`{"expect":{"ability_left":1}}`:                    "ability charges left: got 0, want 1",
		`{"expect":{"enemies":[{"at":"r1"},{"at":"r1"}]}}`: "enemy at r1 listed twice",
		`{"play":"debug_block","fails":"isn't in your hand","expect":{"said":["gain 4 block"]}}`: "what it said: got []",
		`{"reload":true,"fails":"can't be saved","expect":{"said":["gain 4 block"]}}`:            "what it said: got []",
		`{"expect":{"run":{"delve":{"stacks":{}}}}}`:                                             "empty stacks",
	} {
		_, err := Run(cat, "bad", strings.NewReader(start+line))
		if err == nil || !strings.Contains(err.Error(), "bad:3: "+want) {
			t.Errorf("%s: got %v, want %s", line, err, want)
		}
	}
}

// A trailing comment cannot hide an unchecked action. A player can
// still continue an ordinary recording that has no assertions at all.
func TestScenarioEnd(t *testing.T) {
	const start = `{"setup":{"seed":1,"hand":["debug_block"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}
`
	const unfinished = start + `{"expect":{"block":0}}
{"play":"debug_block"}
{"note":"Still missing a check."}
`
	if _, err := Run(testCatalog(t), "recording", strings.NewReader(unfinished)); err != nil {
		t.Fatal(err)
	}
	if n, err := checkScenarioEnd([]byte(unfinished)); n != 3 || err == nil {
		t.Fatalf("unchecked line %d: %v", n, err)
	}
	for _, last := range []string{`{"expect":{"block":4}}`, `{"play":"debug_block","fails":"isn't in your hand"}`} {
		if _, err := checkScenarioEnd([]byte(unfinished + last + "\n" + `{"note":"Done."}`)); err != nil {
			t.Error(err)
		}
	}
}
