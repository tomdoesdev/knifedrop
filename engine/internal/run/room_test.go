package run

import (
	"maps"
	"slices"
	"strings"
	"testing"

	core "knifedrop/content"
	"knifedrop/internal/check"
)

// Every kind of room opens what its row says, and a game saved there loads
// again. A kind without a room in the test pack fails, so a new one can't be
// forgotten.
func TestEveryRoomSavesAndLoads(t *testing.T) {
	for _, kind := range core.RoomKinds() {
		if kind.Opens == "" || kind.Exit {
			continue // a mystery turns into another kind, and an exit can't come first
		}
		r := begin(t, edited(t, func(s string) string { return opening(t, s, kind.Name) }))
		enter(t, r, kind.Name)
		want := Decision(kind.Opens)
		if kind.Fights {
			want = Fight
		}
		check.ErrorIf(t, r.View().Decision != want, "a %s leads to %s, want %s", kind.Name, r.View().Decision, want)
		identical(t, r, restore(t, r))
	}
}

// Opening makes the first three rooms all the same kind.
func opening(t *testing.T, pack, kind string) string {
	t.Helper()
	p, err := core.Decode([]byte(pack))
	check.NoError(t, err)
	keys := slices.Sorted(maps.Keys(p.Rooms))
	i := slices.IndexFunc(keys, func(key string) bool { return p.Rooms[key].Kind == kind })
	check.ErrorIf(t, i < 0, "the test pack has no %s", kind)
	room := `"` + keys[i] + `",`
	for old, now := range map[string]string{
		`cards={"sentries","hoard","spark","sentries","gate","sentries"}`: `cards={` + strings.Repeat(room, 3) + `"gate"}`,
		`opening={"fight","chest","event"}`:                               `opening={` + strings.Repeat(`"`+kind+`",`, 3) + `}`,
		`hall="crown", phases={`:                                          `hall="crown",danger={{{enemy="bow",move="rush"}}},phases={`,
	} {
		check.ErrorIf(t, !strings.Contains(pack, old), "the test pack has no %q", old)
		pack = strings.Replace(pack, old, now, 1)
	}
	return pack
}
