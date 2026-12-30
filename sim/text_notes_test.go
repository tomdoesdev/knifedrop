package sim

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// longest is how many letters a card's words can take, if it doesn't have a description. The game's
// own tests check that descriptions fit. What the words mean goes in its notes.
const longest = 90

func TestCardsAreShort(t *testing.T) {
	for id, c := range testCatalog().cards {
		check.ErrorIf(t, len(c.Text) > longest && len(c.Description) == 0 && !c.debug, "%s takes %d letters to say what it does: %q", id, len(c.Text), c.Text)
	}
}

// An aura a card gives out is only named on the card, so its note has to say what it does.
func TestNotesExplainAuras(t *testing.T) {
	cat := testCatalog()
	c := CardID("debug_weaken").Kind(cat)
	check.ErrorIf(t, strings.Contains(c.Text, "3 more"), "Debug Weaken explains itself in %q", c.Text)
	names := []string{}
	for _, n := range cat.Notes(c.Signs) {
		check.ErrorIf(t, n.Text == "", "nothing says what %s means", n.Name)
		names = append(names, n.Name)
	}
	if got := strings.Join(names, ", "); got != "Vulnerability" {
		t.Errorf("Debug Weaken explains %s", got)
	}
	if text := c.Explained(cat); !strings.HasSuffix(text, "Vulnerability: takes 3 more damage from hits, until the next hit") {
		t.Errorf("Debug Weaken is explained as %q", text)
	}
}
