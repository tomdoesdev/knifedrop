package content

import "testing"

// A single play can reach the count on several strikes or several ranks.
// A rank bonus alone can only hit ranks where the bonus applies.
func TestCountsOnASingleUseCard(t *testing.T) {
	twice := Card{Once: true, Damage: 1, Hits: 2}
	sweep := Card{Once: true, Damage: 1, Hits: 2, To: "enemies", Ranks: []int{1, 3}}
	bonus := Card{Once: true, RankBonus: 1, BonusRanks: []int{1}, To: "enemies"}
	for _, tc := range []struct {
		card    Card
		when    string
		every   int
		ranks   []int
		allowed bool
	}{
		{twice, "played", 2, nil, false},
		{twice, "hit", 2, nil, true},
		{twice, "power", 3, nil, false},
		{sweep, "power", 4, nil, true},
		{sweep, "hit", 5, nil, false},
		{sweep, "hit", 3, []int{3}, false},
		{bonus, "hit", 2, nil, false},
	} {
		var v checks
		tc.card.allows(&v, "test", Effect{When: tc.when, Every: tc.every, Only: Check{Ranks: tc.ranks}})
		if (v.err() == nil) != tc.allowed {
			t.Errorf("%+v gave %v", tc, v.err())
		}
	}
}
