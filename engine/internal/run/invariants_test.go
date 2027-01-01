package run

import (
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/engine/player"
)

// Compare two legal ways to pay with a one. Only the mark actually
// spent can change Jab, the target's survival and the incoming total.
func TestActualPayment(t *testing.T) {
	r := startFight(t)
	cmd := attack(t, r)
	dice := r.View().Combat.Rolls
	if dice[0].Value != dice[3].Value || dice[0].Mark == dice[3].Mark {
		t.Fatal(dice)
	}
	plain, err := r.Forecast(cmd)
	if err != nil || plain.Loss != 12 || plain.Incoming != 14 {
		t.Fatal(plain, err)
	}
	cmd.Roll = dice[3].ID
	checkPrediction(t, r, cmd, Forecast{Kill: true, Loss: 15, Incoming: 7})
}

// A cancelled Cut must not land. The other warrior still acts.
func TestBreakPrediction(t *testing.T) {
	pack := edited(t, func(s string) string {
		return strings.Replace(s, "damage=7, turns=1", "damage=7, turns=1, threshold=10", 1)
	})
	r := begin(t, pack)
	enter(t, r, "fight")
	checkPrediction(t, r, attack(t, r), Forecast{Break: true, Loss: 12, Incoming: 7})
}

func checkPrediction(t *testing.T, r *Run, c Command, want Forecast) {
	t.Helper()
	got, err := r.Forecast(c)
	got.Foes = [6]player.Outcome{} // TestForecastEveryEnemy has these
	if err != nil || got != want {
		t.Fatal(got, want, err)
	}
	before := r.View()
	steps := play(t, r, c)
	if r.View().Combat.Foes[0].HP != before.Combat.Foes[0].HP-got.Loss {
		t.Fatal("incorrect loss")
	}
	if got.Break {
		events(t, steps, "paid", "hit", "break")
	}
	play(t, r, choice(t, r, "end"))
	if r.View().HP != before.HP-got.Incoming {
		t.Fatal("incorrect incoming total")
	}
	replay(t, r)
}

// A block and the timing of another attack must be visible as they land.
// Dropping or even editing the frames cannot alter the saved decision.
func TestPlaybackIsolation(t *testing.T) {
	r := startFight(t)
	guard := defence(t, r)
	checkPrediction(t, r, guard, Forecast{Incoming: 4})
	r = startFight(t)
	play(t, r, defence(t, r))
	steps := play(t, r, choice(t, r, "end"))
	events(t, steps, "strike", "hurt", "strike", "hurt", "turn")
	if steps[1].Then.Combat.Block != 3 || steps[3].Then.HP != 46 {
		t.Fatal("wrong block consumption")
	}
	steps[4].Then.Combat.Rolls[0].Faces[0] = 99
	steps[4].Then.Deck[0].Upgrades[0].Damage = 999
	rec := r.Recording()
	rec.Commands[0].Source = 0
	twin := restore(t, r)
	if !reflect.DeepEqual(twin.View(), r.View()) {
		t.Fatal("shared playback data")
	}
	replay(t, r)
}

func defence(t *testing.T, r *Run) Command {
	t.Helper()
	for _, c := range r.Choices() {
		if c.Action == "play" && c.Target == 0 {
			return c
		}
	}
	t.Fatal("no defence")
	return Command{}
}

// Changing only the unseen future must be invisible, even through the
// choice list and the public result of every possible forecast.
func TestSecretFuture(t *testing.T) {
	r := revealing(t)
	other := restore(t, r)
	other.live.Draws++
	other.live.Rolls++
	other.live.Offers++
	slices.Reverse(other.live.Combat.Draw)
	a, b := other.live.Board.Stacks[0], other.live.Board.Stacks[1]
	a[1], b[1] = b[1], a[1]
	if !reflect.DeepEqual(r.View(), other.View()) || !slices.Equal(r.Choices(), other.Choices()) {
		t.Fatal("private difference visible")
	}
	for _, c := range r.Choices() {
		left, err := r.Forecast(c)
		right, err2 := other.Forecast(c)
		if err != nil || err2 != nil || left != right {
			t.Fatal(c, left, right, err, err2)
		}
	}
}

// The fifth die exists through a save, including on a turn with fewer
// unspent results. A win releases it before the next encounter.
func TestPoolAcrossEncounters(t *testing.T) {
	pack := edited(t, func(s string) string {
		s = strings.Replace(s, "cost=\"any\", block=10", "cost=\"any\", block=10, extradice=1", 1)
		return strings.Replace(s, "faces={1,2,3,4,5,6}", "faces={2,2,2,2,2,2}", 1)
	})
	r := begin(t, pack)
	owned := slices.Clone(r.live.Hero.Dice)
	enter(t, r, "fight")
	play(t, r, defence(t, r))
	r = restore(t, r)
	if len(r.live.Combat.Pool) != 5 || len(r.View().Combat.Rolls) != 4 {
		t.Fatal("confused pool with unspent rolls")
	}
	win(t, r)
	play(t, r, choice(t, r, "claim"))
	enter(t, r, "portal")
	enter(t, r, "fight")
	if !slices.Equal(owned, r.live.Combat.Pool) || r.View().Combat.Rolls[0].Faces != [6]int{2, 2, 2, 2, 2, 2} {
		t.Fatal("changed owned dice")
	}
	replay(t, r)
}

func TestFailedReactionIsAtomic(t *testing.T) {
	pack := edited(t, func(s string) string { return strings.Replace(s, `op="damage", amount=2`, `op="damage", amount=-1`, 1) })
	r := begin(t, pack)
	enter(t, r, "chest")
	play(t, r, choice(t, r, "claim"))
	enter(t, r, "fight")
	c := attack(t, r)
	if _, err := r.Forecast(c); err == nil {
		t.Fatal("bad request forecast")
	}
	reject(t, r, c)
	replay(t, r)
}

// The same copy is read-only after entering combat. Upgrade it before
// entering instead, then resume and play its free branch without a die.
func TestUpgradeBeforeFight(t *testing.T) {
	r := ready(t)
	enter(t, r, "event")
	play(t, r, choice(t, r, "claim"))
	before := restore(t, r)
	enter(t, r, "fight")
	c := attack(t, r)
	upgrade := Command{Number: c.Number, Action: "upgrade", Branch: 2, Source: c.Source}
	reject(t, r, upgrade)
	win(t, r)
	upgrade.Number = r.live.Number
	play(t, r, upgrade)
	replay(t, r)

	r = before
	upgrade.Number = r.live.Number
	play(t, r, upgrade)
	enter(t, r, "fight")
	r = restore(t, r)
	first := r.View().Combat.Hand[0]
	if first.ID != c.Source || first.Cost != "free" || len(first.Upgrades) != 0 {
		t.Fatal(first)
	}
	c.Number++
	reject(t, r, c) // paying for this now-free card is illegal
	c.Roll = 0
	play(t, r, c)
	if len(r.View().Combat.Rolls) != 4 {
		t.Fatal("free card charged a die")
	}
	replay(t, r)
}

// Flip a die, then borrow one and pay it back. The starting Pugilist
// ability refreshes each turn.
func TestFlipAndLoan(t *testing.T) {
	r := startFight(t)
	roll := r.View().Combat.Rolls[0]
	play(t, r, choice(t, r, "ability"))
	after := r.View().Combat.Rolls[0]
	if roll.Value != 1 || after.Value != 6 || roll.Die != after.Die || roll.ID != after.ID {
		t.Fatal(roll, after)
	}
	checkLoan(t, r)
}
func checkLoan(t *testing.T, r *Run) {
	t.Helper()
	die := r.View().Combat.Owned[3].ID
	play(t, r, Command{Number: r.View().Number, Action: "borrow", Source: die})
	r = restore(t, r)
	if r.View().Combat.Rolls[4].Die != die {
		t.Fatal("wrong loan")
	}
	if r.View().Combat.NextDice != 3 || len(r.View().Combat.Rolls) != 5 {
		t.Fatal("loan forecast")
	}
	play(t, r, choice(t, r, "end"))
	if r.View().Combat.NextDice != 4 || len(r.View().Combat.Rolls) != 3 {
		t.Fatal("debt carried twice")
	}
	r = restore(t, r)
	reject(t, r, Command{Number: r.View().Number, Action: "borrow", Source: die})
	if slices.ContainsFunc(r.View().Combat.Rolls, func(d Roll) bool { return d.Die == die }) {
		t.Fatal("borrowed die rolled during repayment")
	}
	play(t, r, choice(t, r, "end"))
	if len(r.View().Combat.Rolls) != 4 {
		t.Fatal("did not recover roll")
	}
}

func BenchmarkForecast(b *testing.B) {
	c, err := Load(os.DirFS("../../../testdata/core"))
	if err != nil {
		b.Fatal(err)
	}
	r, err := c.New(c.First(7))
	if err != nil {
		b.Fatal(err)
	}
	if _, err = r.Play(Command{Number: 1, Action: "enter", Source: r.View().Stacks[1].ID}); err != nil {
		b.Fatal(err)
	}
	cands := r.Choices()
	at := slices.IndexFunc(cands, func(c Command) bool { return c.Action == "play" && c.Target != 0 })
	b.ReportAllocs()
	for b.Loop() {
		if _, err = r.Forecast(cands[at]); err != nil {
			b.Fatal(err)
		}
	}
}

// A last hit may carry a reveal and an extra die. Neither may outlive
// the encounter, even when the first play ends the fight.
func TestImmediateVictory(t *testing.T) {
	pack := edited(t, func(s string) string {
		s = strings.Replace(s, "damage=12", "damage=50, extradice=1, reveal={'guard'}", 1)
		return strings.Replace(s, "team={\"warrior\",\"warrior\"}", "team={\"warrior\"}", 1)
	})
	r := begin(t, pack)
	enter(t, r, "fight")
	events(t, play(t, r, attack(t, r)), "paid", "hit")
	if r.live.Combat != nil || len(r.live.Hero.Dice) != 4 || r.live.Decision != Reward {
		t.Fatal("left action open")
	}
	replay(t, r)
}

func TestCampIsAChoice(t *testing.T) {
	r := startFight(t)
	play(t, r, choice(t, r, "end"))
	win(t, r)
	play(t, r, choice(t, r, "claim"))
	enter(t, r, "portal")
	before := r.View()
	enter(t, r, "camp")
	other := restore(t, r)
	play(t, r, choice(t, r, "leave"))
	if r.View().HP != before.HP || !reflect.DeepEqual(r.View().Stacks, before.Stacks) {
		t.Fatal("browsing consumed camp")
	}
	enter(t, r, "camp")
	heal := r.View().Heal
	checkServiceForecast(t, r, "rest")
	if heal <= 0 || r.View().HP != before.HP+heal {
		t.Fatal("wrong recovery")
	}
	forget := choice(t, other, "forget")
	play(t, other, forget)
	if len(other.View().Deck) != len(before.Deck)-1 || other.View().HP != before.HP {
		t.Fatal("wrong camp service")
	}
	replay(t, other)
}

func TestRedrawOneCopy(t *testing.T) {
	r := startFight(t)
	before := r.View().Combat.Hand
	c := Command{Number: r.View().Number, Action: "redraw"}
	c.Redraw[4] = before[4].ID
	play(t, r, c)
	after := restore(t, r).View().Combat.Hand
	if !reflect.DeepEqual(before[:4], after[:4]) || after[4].ID == before[4].ID {
		t.Fatal("wrong redraw")
	}
	c.Number++
	reject(t, r, c)
	replay(t, r)
}

// Any selection keeps the other copies in order. Every card you haven't seen
// comes out before one that you just put back.
func TestRedrawAnySelection(t *testing.T) {
	for mask := 1; mask < 32; mask++ {
		r := startFight(t)
		before := r.View().Combat
		c := Command{Number: r.View().Number, Action: "redraw"}
		var kept []ID
		for i, card := range before.Hand {
			if mask&(1<<i) != 0 {
				c.Redraw[i] = card.ID
			} else {
				kept = append(kept, card.ID)
			}
		}
		play(t, r, c)
		checkRedraw(t, before, r.View().Combat, kept)
	}
}

func checkRedraw(t *testing.T, before, after *Combat, kept []ID) {
	t.Helper()
	was, now := idsOf(before.Hand), idsOf(after.Hand)
	if len(now) != len(was) || !slices.Equal(now[:len(kept)], kept) {
		t.Fatalf("kept %v of %v, but the hand is %v", kept, was, now)
	}
	if after.Draw+after.Discard != before.Draw+before.Discard {
		t.Fatal("a card went missing")
	}
	unseen := 0
	for _, id := range now {
		if !slices.Contains(was, id) {
			unseen++
		}
	}
	if want := min(len(was)-len(kept), before.Draw); unseen != want {
		t.Fatalf("drew %d unseen cards, not %d", unseen, want)
	}
}

func idsOf(cards []Card) (ids []ID) {
	for _, c := range cards {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestEditionBoundary(t *testing.T) {
	r := startFight(t)
	pack := edited(t, func(s string) string { return strings.Replace(s, "damage=12", "damage=9", 1) })
	other := begin(t, pack)
	enter(t, other, "fight")
	if other.View().Combat.Hand[0].Damage != 9 || r.View().Combat.Hand[0].Damage != 12 {
		t.Fatal("pack changes leaked")
	}
	data, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pack.Restore(data); err == nil {
		t.Fatal("wrong pack restored")
	}
	if _, err = pack.Replay(r.Recording()); err == nil {
		t.Fatal("wrong pack replayed")
	}
}
