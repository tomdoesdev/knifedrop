package player_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/sim"
)

// Check the same public data both clients receive, including hover previews,
// the enemy panel, deck faces and the catalogue used to browse artwork.
func TestMarkerIsInvisibleOnBothSides(t *testing.T) {
	const id = "debug_quiet_token"
	extra := fstest.MapFS{"markers.lua": {Data: []byte(`
		aura { id="debug_quiet_token", name="Quiet token", hidden=true, lasts=1 }
		card { id="debug_signal", name="Signal", cost="free",
			on_use={apply("debug_quiet_token",1), gain("debug_quiet_token",1), block(2)} }
		card { id="debug_respond", name="Respond", cost="1-6", description="Deal {damage}.",
			on_use={damage(2,{check="has:target:debug_quiet_token",op="=",threshold=1,instead=7})} }
	`)}}
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), extra)
	check.NoError(t, err)
	f, err := headless.StartFight(cat, headless.Setup{Seed: 1, Hand: []sim.CardID{"debug_signal", "debug_respond"},
		Enemies: []headless.EnemySetup{{ID: "debug_target"}}})
	check.NoError(t, err)
	r := sim.SingleFight(f)
	before := player.Look(r)
	events, err := r.Apply(sim.Command{Kind: sim.PlayCard, Num: f.Hand[0].Num})
	check.NoError(t, err)
	if f.Stacks(sim.You, id) != 1 || f.Stacks(f.Enemies[0].Subject(), id) != 1 {
		t.Fatal("missing markers in the simulation")
	}
	after := player.Look(r)
	if after.Block != 2 || after.Hand[0].Targets[0].Loses != 7 {
		t.Fatal("hidden state must still change the public outcome and forecast")
	}
	check.FatalIf(t, len(events) == 0 || events[0].Play == nil, "no card play event")
	if len(events[0].Play.Reached) != 0 {
		t.Fatal("a hidden grant alone should not animate on the target")
	}
	assertPrivate(t, before, after, events, player.Everything(cat, 1))
}

func assertPrivate(t *testing.T, values ...any) {
	t.Helper()
	data, err := json.Marshal(values)
	check.NoError(t, err)
	for _, text := range []string{"quiet_token", "quiet token"} {
		if strings.Contains(strings.ToLower(string(data)), text) {
			t.Errorf("player data exposes %q", text)
		}
	}
}
