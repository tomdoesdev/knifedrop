package headless

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

func TestLiteralNoneReward(t *testing.T) {
	r := &sim.Run{Delve: &sim.Delve{Found: []sim.Found{{Cards: []sim.CardID{"none"}}}}}
	for _, num := range []int{0, 1} {
		cmd := sim.Command{Kind: sim.PickCard, Num: num}
		got, err := Record(r, cmd).Command(r)
		check.FatalIf(t, err != nil || !reflect.DeepEqual(got, cmd), "%v returned %v %v", cmd, got, err)
	}
}

// The lone enemy is in rank five. Inferring that rank during replay of
// an untargeted attack would incorrectly trigger the fragment.
func TestUnaimedReplayKeepsWeakSpotInactive(t *testing.T) {
	cat := testCatalog(t, fstest.MapFS{"rain.lua": {Data: []byte(`
		card{id="debug_rain",name="Rain",cost=1,on_use={damage_all(3)}}
		effect{id="debug_exposed",name="Exposed",text="Marked",marker=true,aura={max_stacks=4}}
		fragment{id="debug_weak_spot",name="Weak Spot",class="debug_first",fits="attack",text="Mark the target",
		  on_attack={apply("debug_exposed",4,"hit")}}
	`)}})
	newRun := func(card sim.CardID) *sim.Run {
		t.Helper()
		grown := []sim.Grown{{Card: card, Growth: sim.Growth{Fragment: "debug_weak_spot"}}}
		f, err := StartFight(cat, Setup{
			Bringing: Bringing{Classes: Classes{Class: "debug_first", Grown: grown}},
			Hand:     []sim.CardID{card}, Enemies: []EnemySetup{{ID: "debug_skeleton", At: 4}},
		})
		check.NoError(t, err)
		return sim.SingleFight(f)
	}
	stacks := func(r *sim.Run) int { return r.Fight.Stacks(r.Fight.Enemies[0].Subject(), "debug_exposed") }
	// The same fragment must mark this enemy on a targeted attack.
	control := newRun("debug_hit")
	_, err := control.Apply(sim.Command{Kind: sim.PlayCard, Num: control.Fight.Hand[0].Num, Target: 4})
	check.NoError(t, err)
	check.FatalIf(t, stacks(control) != 4, "fragment did not mark the chosen target")

	a, b := newRun("debug_rain"), newRun("debug_rain")
	original := sim.Command{Kind: sim.PlayCard, Num: a.Fight.Hand[0].Num}
	line := Record(a, original)
	replay, e := line.Command(b)
	check.NoError(t, e)
	if _, e := a.Apply(original); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Apply(replay); e != nil {
		t.Fatal(e)
	}
	check.FatalIf(t, replay.Target != original.Target || stacks(a) != 0 || stacks(b) != 0 || !reflect.DeepEqual(a.Fight.Enemies, b.Fight.Enemies), "unaimed play changed on replay")
}

// A start-of-fight effect can defeat the original target before the
// setup reader has a chance to give it its scenario-specific auras.
func TestOpeningKillBeforeSetupAdjustments(t *testing.T) {
	cat := testCatalog(t, fstest.MapFS{"opening.lua": {Data: []byte(`
		class{id="debug_blast",name="Blast",text="Opening",deck={"debug_hit"},
		  always={text="Opening",on_turn={damage_all(99)}}}
	`)}})
	f, e := StartFight(cat, Setup{Bringing: Bringing{Classes: Classes{Class: "debug_blast"}},
		Enemies: []EnemySetup{{ID: "debug_skeleton", At: 0, Auras: Auras{"debug_aim_mark": {Stacks: 1}}}}})
	check.FatalIf(t, e != nil || f.Outcome != sim.Won, "opening did not settle: %v", e)
}

// You can use either of two dice that look the same. A recording has to use that one again, because they're different
// dice next turn.
func TestRecordingKeepsTheDieYouUsed(t *testing.T) {
	cat, tried := testCatalog(t), 0
	for seed := range uint64(60) {
		setup := RunSetup{Seed: seed, Bringing: Bringing{Adventurer: "debug_roller", Classes: Classes{Class: "debug_keeper"}, Health: 50, YourDice: []string{"plain_die:debug_jagged", "plain_die:debug_jagged", "plain_die"}},
			Delve: DelveSetup{ID: "debug_dungeon", Shape: &sim.Board{Wide: 1, Floors: 1}, Row: []string{"debug_pack"}}}
		r, _, err := StartRun(cat, setup)
		check.NoError(t, err)
		var file bytes.Buffer
		out := json.NewEncoder(&file)
		check.NoError(t, out.Encode(Line{Run: &setup}))
		do := func(c sim.Command) {
			check.NoError(t, out.Encode(Record(r, c)))
			_, err := r.Apply(c)
			check.NoError(t, err)
		}
		do(sim.Command{Kind: sim.SelectSlot, Place: 1})
		do(sim.Command{Kind: sim.CommitLine})
		dice := r.Fight.Dice
		if dice[0].Shows != dice[1].Shows {
			continue
		}
		tried++
		do(sim.Command{Kind: sim.UseAbility, Dice: []int{dice[1].Num}})
		do(sim.Command{Kind: sim.EndTurn})
		p, err := Play(cat, "recording", bytes.NewReader(file.Bytes()))
		check.NoError(t, err)
		check.ErrorIf(t, !reflect.DeepEqual(r.Fight.Dice, p.Run.Fight.Dice), "seed %d: played back with %v, not %v", seed, p.Run.Fight.Dice, r.Fight.Dice)
	}
	check.ErrorIf(t, tried == 0, "no two dice ever looked the same")
}
