package trial

import (
	"math/rand/v2"
	"os"
	"testing"
	"testing/fstest"

	"knifedrop/budget"
	"knifedrop/internal/check"
	"knifedrop/sim"
)

func TestImplicitClassMatchesExplicit(t *testing.T) {
	p, fights := ready(t)
	for _, k := range []sim.ClassID{"", "pugilist"} {
		d := budget.Deck{Name: "Marta", Adventurer: "marta", Class: k, Cards: []sim.CardID{"punch", "punch", "punch", "punch", "punch"}}
		f := start(p.Catalog, 1, d, fights[0])
		_, err := f.Apply(sim.Command{Kind: sim.PlayCard, Num: f.Hand[0].Num})
		check.NoError(t, err)
		check.FatalIf(t, f.Class != "pugilist" || f.Stacks(sim.You, "protection") != 1, "wrong starting passive for %q", k)
	}
}

func TestHealthScaledStrikeUsesRealStartingPool(t *testing.T) {
	cat, e := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"trial.lua": {Data: []byte(`card{id="debug_life",name="Life",cost=1,keywords={"expend"},on_use={damage(1,{value="health"})}}`)}})
	check.NoError(t, e)
	p, e := budget.Read(cat, os.DirFS(".."), budget.File)
	check.NoError(t, e)
	d := budget.Deck{Name: "Health", Adventurer: "pip", Class: "shaman", Cards: []sim.CardID{"debug_life"}}
	group := budget.Fight{Name: "Target", Enemies: []budget.Foe{{ID: "debug_target", Rank: 1}}}
	r, e := Play(d, []budget.Fight{group}, p)
	check.NoError(t, e)
	wins := 0
	for seed := range uint64(each) {
		f, _ := cat.NewFight(seed, sim.Setup{Adventurer: d.Adventurer, Class: d.Class, Deck: d.Cards, Health: 50, MaxHealth: 50}, []sim.Enemy{cat.NewEnemy("debug_target", 0)})
		if (player{p, rand.New(rand.NewPCG(seed, 1))}).play(f).won {
			wins++
		}
	}
	check.FatalIf(t, wins != 0 || r.Wins != 0, "real runs won %d, trial reported %g%%", wins, r.Wins)
}
