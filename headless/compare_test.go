package headless

import (
	"fmt"
	"knifedrop/internal/check"
	"strings"
	"testing"
)

// The second driver deliberately substitutes another eligible four.
type otherFour struct {
	Driver
	num int
}

func (d otherFour) Do(_ []byte) error {
	return d.Driver.Do([]byte(fmt.Sprintf(`{"ability":true,"dice":["4#%d"]}`, d.num)))
}

func TestComparisonTracksPhysicalDice(t *testing.T) {
	cat := testCatalog(t)
	setup := []byte(`{"setup":{"seed":1,"adventurer":"debug_roller","class":"debug_flipper","dice":[4,4,3,2],"hand":["debug_six"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}`)
	probe := Reference(cat).(*reference)
	check.NoError(t, probe.Start(setup))
	ids := probe.playing.Run.Fight.RollIdentities()
	input := []byte(fmt.Sprintf(`{"ability":true,"dice":["4#%d"]}`, ids[0].Roll))
	lines := [][]byte{setup, input}
	check.NoError(t, Compare(Reference(cat), Reference(cat), lines))
	err := Compare(Reference(cat), otherFour{Reference(cat), ids[1].Roll}, lines)
	if err == nil || !strings.Contains(err.Error(), "step 2") || !strings.Contains(err.Error(), "differs") {
		t.Fatalf("misidentified a changed payment: %v", err)
	}
}
