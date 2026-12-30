package dungeon

import (
	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"knifedrop/internal/check"
	"os"
	"strings"
	"testing"
)

func TestMysteryCountsAsShop(t *testing.T) {
	p, err := core.Load(os.DirFS("../../../assets/core"))
	check.NoError(t, err)
	ph := p.Chapters["vault"].Phases[1]
	s := luck.Stream(7)
	_, rows, err := Compare(p, ph, luck.Source{Stream: &s})
	check.NoError(t, err)
	rejected, selected, best := 0, -1, -1
	for _, r := range rows {
		if r.Selected {
			selected = r.Score
		}
		if r.Rejection != "" {
			rejected++
			continue
		}
		best = max(best, r.Score)
	}
	check.ErrorIf(t, selected != best || selected < 0 || rejected == 0, "wrong deal %+v", rows)
	p.Rooms["unknown"] = core.Room{Kind: "mystery", Outcomes: []string{"wares"}}
	_, _, err = Compare(p, ph, luck.Source{Stream: &s})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "2 shop"), "missing diagnostic %v", err)
}
