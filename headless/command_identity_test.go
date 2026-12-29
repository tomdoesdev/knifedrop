package headless

import (
	"os"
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
func TestUnaimedReplayKeepsWeakSpotInactive(t *testing.T) {
	cat, e := sim.Compile(os.DirFS("../assets/content"), fstest.MapFS{"sample.lua": {Data: []byte(`card{id="debug_rain",name="Rain",cost=1,on_use={damage_all(3)}}`)}})
	check.NoError(t, e)
	newRun := func() *sim.Run {
		f, e := StartFight(cat, Setup{Bringing: Bringing{Classes: Classes{Class: "pugilist", Grown: []sim.Grown{{Card: "debug_rain", Growth: sim.Growth{Fragment: "weak_spot"}}}}}, Hand: []sim.CardID{"debug_rain"}, Enemies: []EnemySetup{{ID: "skeleton", At: 4}}})
		check.NoError(t, e)
		return sim.SingleFight(f)
	}
	a, b := newRun(), newRun()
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
	stacks := func(r *sim.Run) int { return r.Fight.Stacks(r.Fight.Enemies[0].Subject(), "vulnerability") }
	check.FatalIf(t, replay.Target != original.Target || stacks(a) != 0 || stacks(b) != 0 || !reflect.DeepEqual(a.Fight.Enemies, b.Fight.Enemies), "unaimed play changed on replay")
}

func TestOpeningKillBeforeSetupAdjustments(t *testing.T) {
	cat, e := sim.Compile(os.DirFS("../assets/content"), fstest.MapFS{"sample.lua": {Data: []byte(`class { id="debug_blast",name="Blast",text="Opening",deck={"punch"},always={text="Opening",on_turn={damage_all(99)}} }`)}})
	check.NoError(t, e)
	f, e := StartFight(cat, Setup{Bringing: Bringing{Classes: Classes{Class: "debug_blast"}}, Enemies: []EnemySetup{{ID: "skeleton", At: 0}}})
	check.FatalIf(t, e != nil || f.Outcome != sim.Won, "opening did not settle: %v", e)
}
