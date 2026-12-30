package sim

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Check all shipped layouts at multiple seeds without coupling the tests to
// which room happens to be on top for a particular first seed.
func TestStackDealsByDungeon(t *testing.T) {
	cat := testCatalog()
	for _, p := range cat.Delves() {
		for i := range p.Levels {
			checkStackDeals(t, cat, p, i+1)
		}
	}
}

func checkStackDeals(t *testing.T, cat *Catalog, p DelvePlan, level int) {
	t.Helper()
	below := map[DelveCardID]bool{}
	for seed := range uint64(64) {
		start := RunSetup{Setup: Setup{Health: 50, Adventurer: "marta", Class: "pugilist"}, Delve: DelveStart{ID: p.ID, Level: level}}
		r, _ := cat.NewRun(seed, start)
		replay, _ := cat.NewRun(seed, start)
		d := r.Delve
		check.FatalIf(t, d.Stacks == nil || !reflect.DeepEqual(d.Stacks, replay.Delve.Stacks), "unstable %s deal on level %d", p.ID, level)
		check.ErrorIf(t, len(d.Shown()) != 3 || len(d.Stacks.Known) != 3, "unexpected opening knowledge")
		check.ErrorIf(t, !slices.Contains(p.Early.Meets, d.StackTop(2).ID), "no introductory encounter")
		seen := map[DelveCardID]int{}
		for _, pile := range d.Stacks.Piles {
			checkStackSequence(t, cat, pile, seen, d.Stacks.Goal)
		}
		check.ErrorIf(t, seen["merchant"] != 1 || seen["vault"] != 1 || seen["elite"] != 2, "wrong service or elite supply: %v", seen)
		below[d.Stacks.Piles[0][1].ID] = true
	}
	check.ErrorIf(t, !below["quiet_corner"] || !below["fight"], "merchant has no uncertainty: %v", below)
}

func checkStackSequence(t *testing.T, cat *Catalog, pile []*DelveCard, seen map[DelveCardID]int, goal int) {
	t.Helper()
	fights, services, streak := 0, 0, 0
	check.ErrorIf(t, slices.ContainsFunc(pile[1:], func(card *DelveCard) bool {
		return len(card.Band) != 0 || card.Was != ""
	}), "covered card was resolved early")
	for _, card := range pile {
		seen[card.ID]++
		k := card.kind(cat)
		check.ErrorIf(t, k.elite() && (fights < 2 || streak == 0), "elite can be hooked before two victories")
		if k.fights() {
			fights++
			streak = 0
			continue
		}
		services++
		streak++
		check.ErrorIf(t, streak > 2, "services too deep")
	}
	check.ErrorIf(t, fights != goal || services != 3, "expected %d fights and 3 services, got %d and %d", goal, fights, services)
}

// Exact, named elite slots and seeded hidden elites must both grant exactly
// one slot and a fragment from the encountered class.
func TestStackDirectAndHiddenEliteRewards(t *testing.T) {
	for _, id := range []DelveCardID{"champion", "stormcaller", "poacher", "butcher", "elite"} {
		r := stacksRun(t, 0, id)
		faced := r.Delve.StackTop(1).Kind(r.Catalog)
		mustDo(t, r, stackMove(r, 1, UseStack))
		r.winFight()
		check.FatalIf(t, len(r.Delve.Found) != 2 || r.ImbueSlots != 1 || r.Threat != 6, "wrong reward for %s", id)
		reward := r.Delve.Found[1]
		check.ErrorIf(t, len(reward.Fragments) == 0 || !slices.Equal(reward.Of, faced.Classes), "wrong fragments for %s: %+v", id, reward)
	}
}

// The reward text uses the same danger as the callback. This catches
// accidentally bringing back the old stair's unreachable danger 5 and 9.
func TestStackPrizeTiers(t *testing.T) {
	for level := 1; level <= TopLevel; level++ {
		checkPrizeTier(t, "chest", level)
		checkPrizeTier(t, "unknown_memory", level)
	}
}

func checkPrizeTier(t *testing.T, id DelveCardID, danger int) {
	t.Helper()
	r := stacksRun(t, 0, id)
	c := r.Delve.StackTop(1)
	r.Delve.Stacks.Known[c.Num] = StackReveal{Danger: danger}
	text := c.StackPrize(r.Catalog, danger)
	check.ErrorIf(t, len(c.StackPrizeSigns(r.Catalog, danger)) == 0 || strings.Contains(text, "danger"), "unclear prize: %s", text)
	mustDo(t, r, stackMove(r, 1, UseStack))
	check.FatalIf(t, r.Threat != 2 || len(r.Delve.Found) == 0, "missing prize")
	if id == "chest" {
		check.ErrorIf(t, len(r.Delve.Found) != danger, "%d danger gave %d items", danger, len(r.Delve.Found))
		return
	}
	offer := r.Delve.Found[0]
	check.ErrorIf(t, len(offer.Cards) != []int{3, 4, 4}[danger-1] || offer.Picks != []int{1, 1, 2}[danger-1], "wrong tier %d for %s", danger, id)
}

// A peek must not roll stock or a class reward in order to preview an event.
func TestStackDisclosureIsLocal(t *testing.T) {
	r := stacksRun(t, 0, "merchant", "event", "fight")
	d, rolls := r.Delve, r.Delve.Rolled
	mustDo(t, r, stackTool(r, 1, "lantern"))
	second := d.Stacks.Piles[0][1]
	check.FatalIf(t, second.Was != "event" || second.ID == "event", "unresolved peek: %+v", second)
	check.ErrorIf(t, d.Rolled != rolls || len(d.Stacks.Shops) != 0 || d.Find(d.Stacks.Piles[0][2].Num) != nil, "peek leaked or advanced stock or RNG")
	mustDo(t, r, stackTool(r, 1, "hook"))
	check.ErrorIf(t, d.StackTop(1) != second || d.Rolled != rolls, "re-rolled on swap")
}
