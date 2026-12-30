// Command stacks plays a reproducible run using only visible offers and
// combat forecasts. Its output is a normal JSONL scenario for either client.
// This is a smoke test for progression and command parity, not a balance model.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

func main() {
	seed := flag.Uint64("seed", 2, "run seed")
	dungeon := flag.String("delve", "crown", "dungeon to play")
	hero := flag.String("as", "marta", "adventurer")
	flag.Parse()
	cat, err := session.LoadContent()
	if err != nil {
		log.Fatal(err)
	}
	start, err := (headless.Choice{Delve: *dungeon, Adventurer: sim.AdventurerID(*hero)}).Setup(cat, *seed)
	if err != nil {
		log.Fatal(err)
	}
	if err = record(cat, start, json.NewEncoder(os.Stdout)); err != nil {
		log.Fatal(err)
	}
}

// Record before mutation so commands carry the correct physical copy.
// Bound the run to surface a stall instead of leaving a batch hanging.
func record(cat *sim.Catalog, start headless.RunSetup, out *json.Encoder) error {
	r, _, err := headless.StartRun(cat, start)
	if err != nil {
		return err
	}
	if err = out.Encode(headless.Line{Note: "Play through Three Stacks with the starting deck, real dice and the dungeon's own Keeper.", Run: &start}); err != nil {
		return err
	}
	p := traveler{visited: map[int]bool{}}
	return p.play(r, out)
}

// Fail at the first unplayable decision, before emitting a passing result.
func (p traveler) play(r *sim.Run, out *json.Encoder) error {
	for step := 0; step < 2500 && r.Outcome == sim.Ongoing; step++ {
		cmd := p.choose(r)
		if err := out.Encode(headless.Record(r, cmd)); err != nil {
			return err
		}
		if _, err := r.Apply(cmd); err != nil {
			return fmt.Errorf("action %d: %w", step, err)
		}
	}
	if r.Outcome == sim.Ongoing {
		return fmt.Errorf("run stalled at fight %d", r.Number)
	}
	result := headless.ExpectRun{Outcome: r.Outcome, Fight: &r.Number, Health: &r.Health, Threat: &r.Threat}
	return out.Encode(headless.Line{Expect: &headless.Expect{Run: &result}})
}

type traveler struct {
	visited map[int]bool
}

func (p traveler) choose(r *sim.Run) sim.Command {
	if !r.Between() {
		return fight(r.Fight.Visible())
	}
	v := player.Frame(r)
	switch v.Row.Phase {
	case sim.Choosing:
		return reward(v.Row)
	case sim.Visiting:
		return visit(v.Row)
	case sim.Approaching:
		return *v.Row.Stacks.Fight
	}
	for _, c := range r.Legal() {
		if c.Kind == sim.Equip || c.Kind == sim.Imbue || c.Kind == sim.Merge {
			return c
		}
	}
	return p.explore(v)
}

// Exercise both tools where available, then favour progress down the
// first open pile. Hold one shop until we can try a purchase.
func (p traveler) explore(v player.View) sim.Command {
	table := v.Row.Stacks
	for _, tool := range table.Tools {
		if cmd := tool.Targets[0]; cmd != nil {
			return *cmd
		}
	}
	return p.nextRoom(table, v.Memories)
}

func (p traveler) nextRoom(table *player.Stacks, memories int) sim.Command {
	var held *sim.Command
	for _, s := range table.Piles {
		if s.Use == nil {
			continue
		}
		if s.Top.Merchant && memories < 14 && held == nil {
			held = s.Pass
			continue
		}
		return p.room(s)
	}
	return *held
}

// An unaffordable offer may still be there on return. Pass it to avoid
// looping forever between its visitor and table scenes.
func (p traveler) room(s player.Stack) sim.Command {
	if p.visited[s.Top.Num] && s.Pass != nil {
		return *s.Pass
	}
	p.visited[s.Top.Num] = true
	return *s.Use
}

// Prefer straightforward purchases so a lack of a valid upgrade target
// can never strand the player in a shop or event.
func visit(row *player.Row) sim.Command {
	preferred := *row.Stacks.Leave
	for _, o := range row.Visit.Offers {
		if !o.Can || o.Needs != "" {
			continue
		}
		if o.Swap > 0 {
			return sim.Command{Kind: sim.TakeOffer, Offer: o.Index}
		}
		preferred = firstChoice(preferred, o.Index)
	}
	return preferred
}

// Keep the first affordable service as a fallback if no equipment fits.
func firstChoice(preferred sim.Command, index int) sim.Command {
	if preferred.Kind == sim.LeaveStop {
		return sim.Command{Kind: sim.TakeOffer, Offer: index}
	}
	return preferred
}

func reward(row *player.Row) sim.Command {
	n := 1
	if row.Decline > 0 {
		n = 0
	}
	return sim.Command{Kind: sim.PickCard, Num: n}
}

// Compare immediate hits and incoming damage without drawing hidden cards.
func fight(f *sim.Fight) sim.Command {
	best, score := sim.Command{Kind: sim.EndTurn}, -10000
	for _, cmd := range f.Legal() {
		switch cmd.Kind {
		case sim.PlayCard, sim.Activate, sim.UseAbility:
			if n := value(f, cmd); n > score {
				best, score = cmd, n
			}
		}
	}
	return best
}

func value(f *sim.Fight, c sim.Command) int {
	result, err := f.Predict(c)
	if err != nil {
		return -10000
	}
	points := 0
	for _, e := range f.Enemies {
		hit := result.Losses[e.At]
		points += hit
		if hit >= e.Health {
			points += 6
		}
	}
	if result.Then.Turn != nil {
		points -= result.Then.Turn.Loses * 2
	}
	return points
}
