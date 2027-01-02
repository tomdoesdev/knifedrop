package session

import (
	"knifedrop/engine"
	"knifedrop/internal/check"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// Closing the game after paying for a pick must
// restore exactly the displayed choices, not generate replacement copies.
func TestResumeRecordedPick(t *testing.T) {
	src, err := os.ReadFile("../testdata/core/core.lua")
	check.NoError(t, err)
	data := strings.Replace(string(src), "damage=12", "damage=1,reveal={'guard'},thenblock=3", 1)
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(data)}})
	check.NoError(t, err)
	s := openTest(t, t.TempDir(), p)
	check.NoError(t, s.Start(p.First(7)))
	step(t, s, s.Run.Choices()[4])
	step(t, s, next(t, s.Run))
	check.FatalIf(t, s.Run.View().Decision != engine.Pick, "expected paid pick")
	v := s.Run.View()
	saved := reopen(t, s)
	check.ErrorIf(t, !reflect.DeepEqual(v, saved.Run.View()), "rerolled pick")
	second := saved.Run.Choices()[1]
	f, err := saved.Run.Forecast(second)
	check.NoError(t, err)
	step(t, saved, second)
	_, err = saved.Decide(second)
	after := saved.Run.View()
	check.ErrorIf(t, err == nil || after.Combat.Block != 3 || f.Incoming != 11, "double charge or wrong forecast")
	other, err := p.Replay(saved.Run.Recording())
	check.NoError(t, err)
	check.ErrorIf(t, !reflect.DeepEqual(after, other.View()), "replay differs")
}
