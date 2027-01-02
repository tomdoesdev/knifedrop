package main

import (
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/engine/design"
	"knifedrop/internal/check"
)

// Strong has a card that wins any fight, so that a run gets all the way.
const strong = `add={cards={nuke={name="Nuke",class="pugilist",art="haymaker",cost="any",damage=999}}}`

// SceneGame shows a scene, without a save.
func sceneGame(t *testing.T, seed uint64, lua string) *app {
	t.Helper()
	a := sandboxGame(t)
	a.pixelWidth = wide
	r, _, err := design.Open(os.DirFS("../../testdata/core"), engine.Start{Seed: seed}, lua)
	check.NoError(t, err)
	a.run = r
	a.refresh()
	if a.view.Combat != nil {
		a.actors()
	}
	a.still(t)
	return a
}

// Moved makes a move and shows it, as either kind of game does.
func (a *app) moved(t *testing.T, c engine.Command) {
	t.Helper()
	steps, err := a.run.Play(c)
	check.NoError(t, err)
	a.show(c, steps)
}

func (a *app) picked(t *testing.T, action string) engine.Command {
	t.Helper()
	i := slices.IndexFunc(a.choices, func(c engine.Command) bool { return c.Action == action })
	check.FatalIf(t, i < 0, "nobody can %s", action)
	return a.choices[i]
}

// Settle touches nothing, and lists what ended on the way.
func (a *app) settle(t *testing.T) (ended []animation) {
	t.Helper()
	for n := 0; ; n++ {
		check.FatalIf(t, n > 3000, "still moving: %v", a.running)
		a.ticks(t, 1)
		ended = append(ended, a.ended...)
		check.ErrorIf(t, a.settled, "settled before anyone drew it")
		if a.drawn(); a.settled {
			return ended
		}
	}
}

// Whatever happens in a run, everything that it puts on the screen ends, even
// if nobody touches the mouse. It plays at random, and it has to see each kind.
func TestEverythingEnds(t *testing.T) {
	kinds := map[string]bool{}
	for seed := range uint64(12) {
		a := sceneGame(t, seed, `{deck={"nuke","guard","jab","haymaker"},`+strong+`}`)
		for _, m := range a.wander(t, rand.New(rand.NewPCG(seed, 1))) {
			kinds[m.kind] = true
		}
	}
	for _, kind := range slices.Concat(departures, []string{"card up", "fade", "lunge", "flash", "fall", "appear", "clip hurt", "clip die", "step hit", "step turn"}) {
		check.ErrorIf(t, !kinds[kind], "never saw %q", kind)
	}
}

func (a *app) wander(t *testing.T, luck *rand.Rand) (ended []animation) {
	t.Helper()
	for n := 0; n < 80 && !a.run.Finished(); n++ {
		a.settled = false
		a.moved(t, a.choices[luck.IntN(len(a.choices))])
		ended = append(ended, a.settle(t)...)
	}
	return ended
}

// A card that you hold up doesn't count, however long you look at it.
func TestHeldUpCardSettles(t *testing.T) {
	a := tableGame(t)
	a.still(t)
	a.commit(a.picked(t, "peek"))
	top := a.view.Stacks[a.peek.stack].ID
	ended := a.settle(t)
	check.ErrorIf(t, a.panel != "below" || a.peek.returning, "it went back")
	check.ErrorIf(t, len(ended) != 1 || ended[0].kind != "card up" || ended[0].who != top, "%v", ended)
	a.settled = false
	a.ticks(t, 1, input{keys: []ebiten.Key{ebiten.KeyEnter}})
	ended = a.settle(t)
	check.ErrorIf(t, a.panel != "" || len(ended) != 1 || ended[0].kind != "card back", "%v", ended)
}

func TestVictorySettles(t *testing.T) {
	a := sceneGame(t, 7, `{room="throne",phase=2,hand={"nuke"},deck={"nuke","guard","jab"},`+strong+`}`)
	a.moved(t, a.picked(t, "play"))
	ended := a.settle(t)
	check.ErrorIf(t, a.view.Decision != engine.Victory, "at %s", a.view.Decision)
	check.ErrorIf(t, ended[len(ended)-1].kind != "walk out", "%v", ended)
}

// Skipping ends the same things, only sooner. Each belongs to the copy that it
// happened to, and not to a place in the line.
func TestSkippedAnimationsEnd(t *testing.T) {
	a, foe := struck(t)
	a.ticks(t, 1)
	check.ErrorIf(t, len(a.running) == 0 || foe == 0, "nothing moves")
	was := slices.Clone(a.running)
	a.ticks(t, 1, input{keys: []ebiten.Key{ebiten.KeySpace}})
	for _, m := range was {
		check.ErrorIf(t, !slices.Contains(a.ended, m), "%v never ended", m)
	}
	a.settle(t)

	a, foe = struck(t)
	fell := slices.DeleteFunc(a.settle(t), func(m animation) bool { return m.kind != "fall" })
	check.ErrorIf(t, len(fell) != 1 || fell[0].who != foe, "%v, and it was %d", fell, foe)
}

// Struck is the second of two enemies, as it's beaten.
func struck(t *testing.T) (*app, engine.ID) {
	t.Helper()
	a := sceneGame(t, 7, `{enemies={{id="warrior"},{id="bow"}},hand={"nuke"},deck={"nuke","guard","jab"},`+strong+`}`)
	foe := a.view.Combat.Foes[1].ID
	i := slices.IndexFunc(a.choices, func(c engine.Command) bool { return c.Action == "play" && c.Target == foe })
	check.FatalIf(t, i < 0, "can’t reach it")
	a.moved(t, a.choices[i])
	return a, foe
}

// More updates without a picture don't count.
func TestSettledNeedsAPicture(t *testing.T) {
	a := sceneGame(t, 7, `{enemies={{id="warrior"}},hand={"jab"}}`)
	check.ErrorIf(t, a.settled, "nobody has drawn it")
	a.drawn()
	a.ticks(t, 5)
	check.ErrorIf(t, !a.settled, "nothing has changed")
	a.moved(t, a.picked(t, "end"))
	a.ticks(t, 1)
	check.ErrorIf(t, a.settled, "a move has begun")
	a.still(t)
	a.ticks(t, 50)
	check.ErrorIf(t, a.settled, "nobody has drawn it")
}
