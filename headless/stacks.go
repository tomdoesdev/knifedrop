package headless

import (
	"errors"
	"fmt"

	"knifedrop/player"
	"knifedrop/sim"
)

// The same validation runs for in-memory commands and JSON recordings. A tool
// can modify a stack action, but never turn a pass into a swap or peek.
func (l Line) checkStack() error {
	switch {
	case l.Tool != "" && l.Stack == 0:
		return errors.New("a tool needs a stack")
	case l.Source != 0 && l.Stack == 0 && l.Pass == 0:
		return errors.New("source only goes with stack or pass")
	case l.Source < 0 || l.Stack < 0 || l.Pass < 0:
		return errors.New("stacks and copy numbers start at 1")
	}
	return nil
}

// stackMove fills in the visible top only for handwritten input. A recorded
// copy must still match, even when its replacement has the same name.
func (l Line) stackMove(r *sim.Run) (sim.Command, error) {
	if r == nil || r.Delve == nil {
		return sim.Command{}, errNoDelve
	}
	c := sim.Command{Kind: sim.UseStack, Stack: l.Stack, Source: l.Source, Tool: l.Tool}
	switch {
	case l.Keeper:
		return sim.Command{Kind: sim.FaceKeeper}, nil
	case l.Leave:
		return sim.Command{Kind: sim.LeaveStop}, nil
	case l.Pass != 0:
		c.Kind, c.Stack = sim.PassStack, l.Pass
	case l.Tool != "":
		c.Kind = sim.UseTool
	}
	// Resolution can run even when a command is illegal. A future copy
	// waiting behind a reward must stay private until the next deal.
	if c.Source == 0 && r.Between() && r.Delve.Phase == sim.Browsing {
		if top := r.Delve.StackTop(c.Stack); top != nil {
			c.Source = top.Num
		}
	}
	return c, nil
}

// DelveSetup with only an ID deals the dungeon as usual. Stacks says what's on top of each pile, from
// the top down, and the dungeon adds fights below that until you could finish the level. A pile that
// you leave out is only those fights.
//
// A card can say its team and level, for example "rats[debug_rat+debug_rat]:2".
type DelveSetup struct {
	ID     string     `json:"id"`
	Level  int        `json:"level,omitempty"`
	Stacks [][]string `json:"stacks,omitempty"`
}

func (s DelveSetup) build(cat *sim.Catalog) (sim.DelveStart, error) {
	start := sim.DelveStart{ID: s.ID, Level: s.Level}
	if _, ok := cat.FindDelve(s.ID); !ok {
		return start, noDelve(cat, s.ID)
	}
	if len(s.Stacks) > len(start.Piles) {
		return start, fmt.Errorf("there are only %d stacks", len(start.Piles))
	}
	for i, pile := range s.Stacks {
		cards, err := readDelveCards(cat, pile)
		if err != nil {
			return start, err
		}
		start.Piles[i] = cards
	}
	return start, cat.CheckStackDeal(start)
}

// ExpectStacks checks the public view. An empty string below a top means a
// concealed back, even if a scenario author supplied its exact identity.
type ExpectStacks struct {
	Tops    []sim.DelveCardID `json:"tops,omitempty"`
	Below   []sim.DelveCardID `json:"below,omitempty"`
	Costs   []int             `json:"costs,omitempty"`
	Charges map[string]int    `json:"charges,omitempty"`
	Wins    *int              `json:"wins,omitempty"`
	Goal    *int              `json:"goal,omitempty"`
}

func (want ExpectStacks) check(m *mismatches, r *sim.Run) {
	v := player.Frame(r).Row.Stacks
	same(m, "victories", v.Wins, want.Wins)
	same(m, "camp target", v.Goal, want.Goal)
	var tops, below []sim.DelveCardID
	var costs []int
	for _, p := range v.Piles {
		id, cost := visible(p.Top)
		next, _ := visible(p.Below)
		tops, below, costs = append(tops, id), append(below, next), append(costs, cost)
	}
	sameList(m, "stack tops", tops, want.Tops)
	sameList(m, "remembered cards", below, want.Below)
	sameList(m, "threat costs", costs, want.Costs)
	left := map[string]int{}
	for _, tool := range v.Tools {
		left[tool.ID] = tool.Left
	}
	sameMap(m, "remaining charges", left, want.Charges)
}

func visible(card *player.StackCard) (sim.DelveCardID, int) {
	if card == nil {
		return "", 0
	}
	return card.ID, card.Threat
}
