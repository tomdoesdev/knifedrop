package sim

import (
	"slices"
	"testing"
)

// coffinAmong is a coffin in the middle of the board, touching this many cards.
func coffinAmong(t *testing.T, seed uint64, cards int) *Run {
	t.Helper()
	row := make([]*DelveCard, board.Places())
	row[4] = placed("coffin")
	for _, i := range board.touches(4)[:cards] {
		row[i] = placed("quiet_corner")
	}
	r, _ := NewRun(seed, RunSetup{Setup: Setup{Health: 30, Deck: StartingDeck()}, Delve: DelveStart{ID: Delves()[0].ID, Exact: true, Row: row}})
	for r.Delve.At < 4 {
		mustDo(t, r, Command{Kind: WalkOn})
	}
	return r
}

// The odds you're told are the odds you get.
func TestGamblesAreFair(t *testing.T) {
	for cards := range 5 {
		good := coffinAmong(t, 1, cards).Odds()[0].Good
		if want := min(gambleMarks, 5-cards); good != want {
			t.Errorf("beside %d cards, %d marks are good, want %d", cards, good, want)
		}
		if share := goesWell(t, cards); share < good*25-8 || share > good*25+8 {
			t.Errorf("%d of %d marks are good, but it went well %d%% of the time", good, gambleMarks, share)
		}
	}
}

// goesWell is how often it does, out of 100.
func goesWell(t *testing.T, cards int) int {
	t.Helper()
	const tries = 400
	well := 0
	for seed := range uint64(tries) {
		r := coffinAmong(t, seed, cards)
		mustDo(t, r, Command{Kind: OpenUp})
		well += oneIf(len(r.Delve.Following) == 0)
	}
	return well * 100 / tries
}

// Whatever you give away comes back a level higher, unless it's already as high as it goes.
func TestEverythingGivenComesBack(t *testing.T) {
	for _, k := range DelveCards() {
		if k.ID == "prisoner" || k.Kind == KeeperCard {
			continue
		}
		for level := 1; level <= TopLevel; level++ {
			checkComesBack(t, k.ID, level)
		}
	}
}

func checkComesBack(t *testing.T, id DelveCardID, level int) {
	t.Helper()
	r, _ := NewRun(1, RunSetup{Setup: Setup{Health: 30, Deck: StartingDeck()}, Delve: DelveStart{ID: Delves()[0].ID, Exact: true,
		Row: []*DelveCard{placed("prisoner")}, Hand: []*DelveCard{{ID: id, Level: level}}}})
	num := r.Delve.Hand[0].Num
	mustDo(t, r, Command{Kind: PlaceCard, Num: num, Place: 1})
	mustDo(t, r, Command{Kind: WalkOn})
	mustDo(t, r, Command{Kind: WalkOn})
	r.delve((*delver).beginRound)
	i := slices.IndexFunc(r.Delve.Hand, func(c *DelveCard) bool { return c.Num == num })
	if i < 0 || r.Delve.Hand[i].Level != min(TopLevel, level+1) || r.Threat != 0 {
		t.Errorf("%s at level %d came back as %+v, with %d threat", id, level, r.Delve.Hand, r.Threat)
	}
}
