package run

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A named script has no operation to inspect until it executes. An author
// can request an enemy selection without adding dummy direct damage.
func TestTargetedScript(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.Replace(s, `name="Guard"`, `name="Guard",aim=true,effects={{when="played",script="thorns",text="Deal 2 damage"},{when="played",op="block",amount=1}}`, 1)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	c := findCommand(t, r, func(c Command) bool { return c.Action == "play" && c.Source == r.View().Deck[1].ID })
	f, err := r.Forecast(c)
	check.NoError(t, err)
	if c.Target == 0 || f.Loss != 2 || f.Incoming != 3 {
		t.Fatal(c, f)
	}
	def := r.View().Deck[1]
	if def.EffectSigns[0] != "" || def.EffectSigns[1] != "block" || !strings.Contains(def.Effects[1], "Gain 1 block") {
		t.Fatal(def)
	}
	play(t, r, c)
	replay(t, r)
}
