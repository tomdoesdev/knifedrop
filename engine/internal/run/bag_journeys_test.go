package run

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Choices leaves item moves out, so mix some in. Real finds, merges and
// fights must survive a reload before every decision, then a full replay.
func TestBaggedJourneys(t *testing.T) {
	c := edited(t, func(s string) string {
		s = strings.ReplaceAll(s, `ability="turn"}`, `ability="turn",gear={"ring"},containers={"hand","sack"},inventory="bag"}`)
		s = strings.ReplaceAll(s, `ability="rotate"}`, `ability="rotate",containers={"sack"},inventory="bag"}`)
		s = strings.Replace(s, `ring={name="Iron ring"`, `ring={shape={"##"},name="Iron ring"`, 1)
		return strings.Replace(s, "gear = {", `containers={hand={name="Hand",slot=true},sack={name="Sack",rows={"##","#."}}}, gear = {`, 1)
	})
	moved, packed := 0, 0
	for _, start := range c.Starts(0, []string{"vault"}) {
		for seed := range uint64(25) {
			start.Seed = seed
			r, err := c.New(start)
			check.NoError(t, err)
			m, l := wander(t, r, rand.New(rand.NewPCG(seed, 3)))
			moved, packed = moved+m, packed+l
			replay(t, r)
		}
	}
	check.ErrorIf(t, moved == 0 || packed == 0, "%d moves and %d decisions with a full backpack", moved, packed)
}

func wander(t *testing.T, r *Run, p *rand.Rand) (moved, packed int) {
	t.Helper()
	for i := 0; i < 90 && !r.Finished(); i++ {
		c := anything(r, p)
		other := restore(t, r)
		if !reflect.DeepEqual(play(t, r, c), play(t, other, c)) {
			t.Fatal("reload changed", c)
		}
		if c.Action == "stow" || c.Action == "unequip" {
			moved++
		}
		packed += len(r.live.Hero.Gear) - len(r.live.Hero.Places)
	}
	return moved, packed
}

func anything(r *Run, p *rand.Rand) Command {
	choices := r.Choices()
	if gear := r.live.Hero.Gear; len(gear) > 0 && p.IntN(3) == 0 {
		if moves := r.Moves(gear[p.IntN(len(gear))].ID); len(moves) > 0 {
			choices = moves
		}
	}
	return choices[p.IntN(len(choices))]
}
