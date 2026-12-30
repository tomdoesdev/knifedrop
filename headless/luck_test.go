package headless

import (
	"fmt"
	"knifedrop/engine"
	"knifedrop/internal/check"
	"knifedrop/sim"
	"os"
	"slices"
	"testing"
)

// Compare relative identities, not the value rolled by two different
// generators. The chosen owner contributes twice, then sits out exactly once.
func TestRetainedBorrow(t *testing.T) {
	cat := testCatalog(t)
	p := matchedPack(t, "6", 6)
	for owner := range 4 {
		x := opening(t, p, cat, "debug_six", 7)
		id := x.core.View().Combat.Owned[owner].ID
		err := x.apply(sim.Command{Kind: sim.Borrow, To: owner + 1}, engine.Command{Number: 2, Action: "borrow", Source: id})
		check.NoError(t, err)
		x.compareDebt(owner, id)
		for range 2 {
			check.NoError(t, x.apply(sim.Command{Kind: sim.EndTurn}, engine.Command{Number: x.core.View().Number, Action: "end"}))
			x.compareDebt(owner, id)
		}
	}
}

func (x *pair) compareDebt(owner int, id engine.ID) {
	x.t.Helper()
	b := x.core.View().Combat
	old, n := 0, 0
	for _, d := range x.original.RollIdentities() {
		if d.Owner == x.ids[owner].Owner {
			old++
		}
	}
	for _, r := range b.Rolls {
		if r.Die == id {
			n++
		}
	}
	can := slices.ContainsFunc(x.core.Choices(), func(c engine.Command) bool { return c.Action == "borrow" })
	check.ErrorIf(x.t, can != x.original.CanBorrow(), "different borrowing choices")
	check.ErrorIf(x.t, x.original.NextDice() != b.NextDice, "different repayment")
	if old != n {
		x.t.Fatalf("owner %d before %d after %d availability %v", owner, old, n, can)
	}
}

// Eight physical cards in each engine. A full redraw with only three left
// must see all three. A selective redraw must preserve each unchosen copy.
func TestRetainedRedraw(t *testing.T) {
	cat := testCatalog(t)
	p, err := engine.Load(os.DirFS("../assets/core"))
	check.NoError(t, err)
	for mask := 1; mask < 32; mask++ {
		t.Run(fmt.Sprint(mask), func(t *testing.T) {
			ref := Reference(cat).(*reference)
			check.NoError(t, ref.Start([]byte(`{"setup":{"seed":7,"hand":["debug_hit","debug_hit","debug_hit","debug_hit","debug_hit"],"draw":["debug_hit","debug_hit","debug_hit"],"enemies":[{"id":"debug_ogre","at":"r1"}]}}`)))
			r, err := p.New(p.First(7))
			check.NoError(t, err)
			_, err = r.Play(engine.Command{Number: 1, Action: "enter", Source: r.View().Stacks[1].ID})
			check.NoError(t, err)
			compareRedraw(t, ref.playing.Run.Fight, r, mask)
		})
	}
}

func compareRedraw(t *testing.T, f *sim.Fight, r *engine.Run, mask int) {
	t.Helper()
	old := sim.Command{Kind: sim.Redraw}
	c := engine.Command{Number: 2, Action: "redraw"}
	hand := r.View().Combat.Hand
	initial := slices.Clone(f.Hand)
	for i, x := range hand {
		if mask&(1<<i) != 0 {
			old.Discard = append(old.Discard, initial[i].Num)
			c.Redraw[i] = x.ID
		}
	}
	_, err := f.Apply(old)
	check.NoError(t, err)
	_, err = r.Play(c)
	check.NoError(t, err)
	b := r.View().Combat
	if b.Draw != len(f.Draw) || b.Discard != len(f.Discard) || len(b.Hand) != len(f.Hand) {
		t.Fatal("pile sizes differ")
	}
	compareKept(t, initial, f.Hand, hand, b.Hand, len(old.Discard))
	c.Number++
	if f.Check(old) == nil || slices.Contains(r.Choices(), c) {
		t.Fatal("second redraw accepted")
	}
}

// Only the kept prefix and supply of replacements are shared. The shuffled
// order of returned cards is intentionally local to each engine.
func compareKept(t *testing.T, old, after []sim.Card, hand, next []engine.Card, n int) {
	t.Helper()
	for i, x := range after {
		prev := slices.IndexFunc(old, func(y sim.Card) bool { return y.Num == x.Num })
		now := slices.IndexFunc(hand, func(y engine.Card) bool { return y.ID == next[i].ID })
		if i < 5-n && prev != now {
			t.Fatal("kept a different copy")
		}
		if (prev < 0) != (now < 0) {
			t.Fatal("wrong replacement pool")
		}
	}
}
