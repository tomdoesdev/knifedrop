package session

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// BenchmarkDecision includes the engine, serialization and durable disk commit.
// Replay the same turn from a fork so the history length stays fixed per sample.
func BenchmarkDecision(b *testing.B) {
	for _, turns := range []int{0, 500} {
		b.Run(fmt.Sprint(turns), func(b *testing.B) {
			s := longFight(b, turns)
			original := *s.Run
			c := original.Choices()[0]
			check.FatalIf(b, c.Action != "end", "expected a fight")
			b.ReportAllocs()
			for b.Loop() {
				*s.Run = original
				_, err := s.Decide(c)
				check.NoError(b, err)
			}
			data, err := s.Run.Save()
			check.NoError(b, err)
			b.ReportMetric(float64(len(data)), "save-B")
		})
	}
}

// Give the player enough health to accumulate a long valid command history.
func longFight(b *testing.B, turns int) *Slot {
	t, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(b, err)
	src := strings.Replace(string(t), "health=50", "health=50000", 1)
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(src)}})
	check.NoError(b, err)
	s := openTest(b, b.TempDir(), p)
	check.NoError(b, s.Start(p.First(7)))
	v := s.Run.View()
	_, err = s.Run.Play(engine.Command{Number: v.Number, Action: "enter", Source: v.Stacks[1].ID})
	check.NoError(b, err)
	for range turns {
		_, err = s.Run.Play(s.Run.Choices()[0])
		check.NoError(b, err)
	}
	return s
}
