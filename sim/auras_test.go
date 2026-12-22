package sim

import (
	"math/rand/v2"
	"reflect"
	"testing"
)

func ogreFight() (*Fight, Subject) {
	f, _ := NewFight(1, Setup{Deck: StartingDeck, Health: 50, MaxHealth: 50, Enemies: []Enemy{NewEnemy("ogre", Square{0, 0})}})
	return f, f.Enemies[0].num
}

func TestSourcesAreKeptApart(t *testing.T) {
	f, ogre := ogreFight()
	f.put(ogre, "off_balance", source{name: "bash"}, 1)
	f.put(ogre, "off_balance", source{name: "trip"}, 1)
	if n := f.Stacks(ogre, "off_balance"); n != 1 {
		t.Errorf("two sources show %d stacks, want 1", n)
	}
	for hit, want := range []int{9, 9, 6} { // each hit only uses up one of them
		before := f.Enemies[0].Health
		f.damage(Square{0, 0}, 6)
		if got := before - f.Enemies[0].Health; got != want {
			t.Errorf("hit %d did %d damage, want %d", hit+1, got, want)
		}
	}
}

func TestTheSameSourceAgain(t *testing.T) {
	f, ogre := ogreFight()
	bash := source{name: "bash"}
	f.put(ogre, "off_balance", bash, 1)
	f.put(ogre, "off_balance", bash, 1)
	if f.spend(ogre, "off_balance", 1); f.Stacks(ogre, "off_balance") != 0 {
		t.Error("the same source counted twice, past the limit")
	}
}

func TestTheFirstToEndIsSpentFirst(t *testing.T) {
	for _, left := range [][2]int{{3, 1}, {1, 3}, {0, 1}, {1, 0}} {
		f, ogre := ogreFight()
		f.grants = []grant{{ogre, "burning", source{name: "a"}, 1, left[0]}, {ogre, "burning", source{name: "b"}, 1, left[1]}}
		if n := f.spend(ogre, "burning", 1); n != 1 || len(f.grants) != 1 || f.grants[0].left == 1 {
			t.Errorf("%v: spent %d and kept %v, want the one with a turn left spent", left, n, f.grants)
		}
	}
}

func TestCopiesHaveTheirOwnAuras(t *testing.T) {
	f, ogre := ogreFight()
	f.put(ogre, "burning", source{}, 1)
	if _, err := f.Copy(1).Apply(Command{Kind: EndTurn}); err != nil {
		t.Fatal(err)
	}
	if f.grants[0].left != 3 {
		t.Error("planning ahead changed the real fight")
	}
}

// A forecast has to match what really happens, and change nothing.
func TestForecasts(t *testing.T) {
	health := func(f *Fight) (n int) {
		for _, e := range f.Enemies {
			n += e.Health
		}
		return n
	}
	checked, changed := 0, 0
	for seed := range uint64(400) {
		rng := rand.New(rand.NewPCG(seed, 5))
		f, _ := NewFight(seed, Setup{Adventurer: "marta", Health: 50, MaxHealth: 50, Satchel: StartingSatchel, Belt: Adventurers[0].Belt,
			Deck: Deck(Weapons[seed%2], Offhands[seed/2%2]), Enemies: Encounters[seed%5].Enemies})
		for f.Outcome == Ongoing {
			legal := f.Legal()
			c := legal[rng.IntN(len(legal))]
			var id CardID
			switch c.Kind {
			case PlayCard:
				id = f.Hand[c.Index]
			case UseBelt:
				id = f.Belt[c.Index]
			}
			total, round, before := 0, f.Round, health(f)
			if id != "" {
				was := f.Copy(0)
				for _, n := range f.Forecast(id, c.Target) {
					total += n
				}
				if now := f.Copy(0); !reflect.DeepEqual(was, now) {
					t.Fatalf("seed %d: forecasting %s changed the fight", seed, id)
				}
			}
			if _, err := f.Apply(c); err != nil {
				t.Fatal(err)
			}
			if id == "" || f.Round != round {
				continue // or fires and enemies have had their turn too
			}
			checked++
			if total > 0 {
				changed++
			}
			if lost := before - health(f); lost != total {
				t.Fatalf("seed %d: %s took %d health, but the forecast was %d", seed, id, lost, total)
			}
		}
	}
	if checked < 1000 || changed < 500 {
		t.Errorf("only checked %d forecasts, and %d with damage", checked, changed)
	}

	f, _ := ogreFight()
	f.Exertion = 9
	if got := f.Forecast("bash", Square{0, 0})[Square{0, 0}]; got != 9 {
		t.Errorf("overexerting with Bash forecasts %d, want 3, then 3 and 3 more for being off balance", got)
	}
}

func TestCardsGiveAurasInTheirOwnName(t *testing.T) {
	f, ogre := ogreFight()
	f.Hand = []CardID{"bash"}
	if _, err := f.Apply(Command{Kind: PlayCard, Target: Square{0, 0}}); err != nil {
		t.Fatal(err)
	}
	f.put(ogre, "off_balance", source{name: "trip"}, 1)
	if len(f.grants) != 2 || f.grants[0].from.name != "bash" {
		t.Errorf("got %v, want one from Bash and one from the trip", f.grants)
	}
}

func TestInspiringYou(t *testing.T) {
	f, _ := ogreFight()
	f.SetAura(You, "inspired", 1)
	at := Square{0, 0}
	if slash, knife := f.Forecast("slash", at)[at], f.Forecast("knife", at)[at]; slash != 8 || knife != 6 {
		t.Errorf("slash does %d and a knife %d, want 8 and 6, because items aren't your attacks", slash, knife)
	}
}
