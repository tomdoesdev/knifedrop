package run

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Add items with existing effects in Lua only. Slot six uses the same
// definition as slot one, and the middle copy has its own charge budget.
func TestLuaBeltCopies(t *testing.T) {
	p := edited(t, func(src string) string {
		return strings.Replace(src, "return pack", `
pack.tools.glass = {name="Glass", art="lantern", action="peek", text="Inspect the next card.", charges=2}
pack.tools.rope = {name="Rope", art="hook", action="swap", text="Pull the second card forward.", charges=1}
pack.belt = {"glass", "glass", "rope", "rope", "rope", "glass"}
return pack`, 1)
	})
	r := begin(t, p)
	v := r.View()
	first, second, rope, last := v.Belt[0], v.Belt[1], v.Belt[2], v.Belt[5]
	top := v.Stacks[0].ID
	check.ErrorIf(t, first.Name != "Glass" || first.Charges != 2 || last.ID == first.ID, "wrong item copies")
	reject(t, r, Command{Number: v.Number, Action: "swap", Source: last.ID, Target: top})
	play(t, r, Command{Number: v.Number, Action: "peek", Source: last.ID, Target: top})
	r = restore(t, r)
	seen := r.View()
	check.ErrorIf(t, seen.Belt[5].Remaining != 1 || seen.Belt[0] != first || seen.Belt[1] != second, "wrong copy charged")
	reject(t, r, Command{Number: seen.Number, Action: "peek", Source: first.ID, Target: top})
	play(t, r, Command{Number: seen.Number, Action: "swap", Source: rope.ID, Target: top})
	swapped := r.View()
	check.ErrorIf(t, swapped.Stacks[0].ID != seen.Below[0].ID || swapped.Below[0].ID != top, "wrong pair")
	check.ErrorIf(t, swapped.Belt[2].Remaining != 0 || swapped.Belt[3].Remaining != 1, "shared charges")
	reject(t, r, Command{Number: swapped.Number, Action: "swap", Source: rope.ID, Target: swapped.Stacks[0].ID})
	play(t, r, Command{Number: swapped.Number, Action: "peek", Source: last.ID, Target: v.Stacks[1].ID})
	check.ErrorIf(t, r.View().Belt[5].Remaining != 0, "second charge was lost")
	replay(t, r)
}

// Taking the hidden portal after swapping it forward should refresh the
// new phase exactly once. A stale tool can never target the new deal.
func TestToolPhaseBoundary(t *testing.T) {
	r := ready(t)
	top := r.View().Stacks[1].ID
	swap := findCommand(t, r, func(c Command) bool { return c.Action == "swap" && c.Target == top })
	play(t, r, swap)
	r = restore(t, r)
	check.ErrorIf(t, r.View().Belt[1].Remaining != 0, "reload refilled item")
	enter(t, r, "portal")
	next := r.View()
	check.ErrorIf(t, next.Belt[1].ID == swap.Source || next.Belt[1].Remaining != 1, "missing phase refresh")
	reject(t, r, Command{Number: next.Number, Action: "swap", Source: swap.Source, Target: next.Stacks[0].ID})
	replay(t, r)
}

// An empty belt never grants an implicit tool action.
func TestEmptyBelt(t *testing.T) {
	r := begin(t, edited(t, func(s string) string {
		return strings.Replace(s, "return pack", "pack.belt = {}\nreturn pack", 1)
	}))
	check.ErrorIf(t, len(r.View().Belt) != 6, "expected six empty slots")
	for _, c := range r.Choices() {
		check.ErrorIf(t, c.Action == "peek" || c.Action == "swap", "unowned tool")
	}
	complete(t, r)
}

// Reload must reject a forged item even when the checksum is valid.
func TestDamagedBelt(t *testing.T) {
	for name, damage := range map[string]func(*Run){
		"identity":   func(r *Run) { r.live.Board.Belt[1].ID = r.live.Hero.Dice[0].ID },
		"charges":    func(r *Run) { r.live.Board.Belt[0].Remaining = -1 },
		"definition": func(r *Run) { r.live.Board.Belt[0].Key = r.live.Board.Belt[1].Key },
		"unexpected": func(r *Run) { r.live.Board.Belt[5] = r.live.Board.Belt[0] },
	} {
		t.Run(name, func(t *testing.T) {
			r := ready(t)
			damage(r)
			data, err := r.Save()
			check.NoError(t, err)
			_, err = r.content.Restore(data)
			check.ErrorIf(t, err == nil, "accepted damaged belt")
		})
	}
}
