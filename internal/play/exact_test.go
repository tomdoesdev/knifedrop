package play

import (
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Edited is the test pack with some of its text changed.
func edited(t *testing.T, swaps ...string) *engine.Content {
	t.Helper()
	data, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	text := string(data)
	for i := 0; i < len(swaps); i += 2 {
		check.FatalIf(t, !strings.Contains(text, swaps[i]), "the test pack has no %q", swaps[i])
		text = strings.Replace(text, swaps[i], swaps[i+1], 1)
	}
	c, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(text)}})
	check.NoError(t, err)
	return c
}

// Contents reach every kind of move between them.
func contents(t *testing.T) map[string]*engine.Content {
	return map[string]*engine.Content{
		"plain": edited(t),
		"dice": edited(t, `rewards = {`, `enchants={keen={name="Keen",holds=true,effects={{when="held",op="grow",amount=2,die="chip"}}}}, bindings={warm={name="Warm",effects={{when="rolled",op="block",amount=1}}}}, rewards = {`,
			`bone={faces={1,2,3,4,5,6},name="Bone die"}`, `chip={faces={1,2,3,4,5,6},name="Chip"},bone={faces={1,2,3,4,5,6},enchants={"keen","","keen","","keen",""},name="Bone die"}`,
			`upgrades=1}`, `upgrades=1, mark="ember"}`, `gear="ring",coins=1,upgrades=1}`, `gear="ring",coins=1,upgrades=1,binding="warm"}`, `gear="glove"}`, `gear="glove", enchant="keen"}`),
		"cards": edited(t, `spark={name="A spark", upgrades=1}`, `spark={name="A spark", upgrades=1, cards={pugilist={"guard","jab","haymaker"},shaman={"hide","wolf"}}}`,
			`damage=12, bonus=5`, `damage=3, cover="wolf", bonus=5`, `name="Haymaker", art="haymaker", cost="high"`, `name="Haymaker", art="haymaker", cost="charge:8"`,
			`cost="any and any",damage=42`, `cost="any and any and any",damage=42`, `art="thick_hide",block=12`, `art="thick_hide",reveal={"wolf","cry"},thenblock=2`, `bone={faces={1,2,3,4,5,6},name="Bone die"}`, `bone={faces={2,2,3,3,5,6},marks={"wolf","","","","",""},name="Bone die"}`),
		"grid": edited(t, `ability="turn"}`, `ability="turn",gear={"glove","ring","ring"},containers={"hand","sack"},inventory="bag"}`,
			`gear = {`, `containers={hand={name="Hand",slot=true,accepts={"hook"}},sack={name="Sack",rows={"##","##","#."}}}, gear = {`,
			`ring={name="Iron ring",art="guard"`, `ring={name="Iron ring",art="guard",kind="hook",shape={"#","#"}`),
	}
}

// Every choice has one line, and reading that line gives back every part of
// the choice. Nothing else can be trusted until this holds.
func TestEveryChoiceReadsBack(t *testing.T) {
	var all sync.Map
	t.Run("all", func(t *testing.T) { wanderAll(t, &all) }) // this ends when everything in it has
	for word := range verbs {
		_, seen := all.Load(word)
		l := line{verb: word}
		check.ErrorIf(t, l.moves() && !seen, "no run ever offered %q", word)
	}
}

func wanderAll(t *testing.T, all *sync.Map) {
	for name, p := range contents(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for action := range runs(t, name, p) {
				all.Store(action, true)
			}
		})
	}
}

func runs(t *testing.T, name string, p *engine.Content) map[string]int {
	t.Helper()
	seen := map[string]int{}
	for i := range uint64(24) {
		r, err := p.New(engine.Start{Seed: i / 2, Class: []string{"pugilist", "shaman"}[i%2], Chapter: []string{"gaol", "vault"}[(i/2+i%2)%2]})
		check.NoError(t, err)
		wander(t, name, r, rand.New(rand.NewPCG(i/2, 1)), seen)
	}
	return seen
}

func wander(t *testing.T, name string, r *engine.Run, luck *rand.Rand, seen map[string]int) {
	t.Helper()
	for range 70 {
		if r.Finished() {
			return
		}
		a := New(r).question(r.View(), line{})
		lines := map[string]bool{}
		for _, c := range a.all {
			lines[Exact(c)] = true
			a.readsBack(t, name, c)
			seen[c.Action]++
		}
		check.FatalIf(t, len(lines) != len(a.all), "%s: two choices are written the same", name)
		_, err := r.Play(a.all[luck.IntN(len(a.all))])
		check.NoError(t, err)
	}
}

func (a ask) readsBack(t *testing.T, name string, c engine.Command) {
	t.Helper()
	var err error
	a.line, err = read([]byte(Exact(c)))
	check.NoError(t, err)
	got, err := a.choice()
	check.FatalIf(t, err != nil || got != c, "%s: %s became %+v, not %+v: %v", name, Exact(c), got, c, err)
}
