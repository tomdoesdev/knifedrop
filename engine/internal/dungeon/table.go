package dungeon

import (
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/luck"
	"knifedrop/engine/internal/model"
)

type ID = model.ID
type copyID = model.Copy
type Board struct {
	Threat        int
	Exposed       map[ID]int
	Belt          [core.BeltSize]Tool
	Seen          [3]ID
	Phase, Active int
	Stacks        [3][]copyID
}

// deal materialises the entire winning order once. Only player commands can
// change it afterwards. The validated final opening guarantees access to Camp.
func Deal(p *core.Pack, chapter string, phase, threat int, rng luck.Source, allocate func(string) model.Copy) (Board, error) {
	winner, _, err := Compare(p, p.Chapters[chapter].Phases[phase], rng)
	if err != nil {
		return Board{}, err
	}
	table := Board{Phase: phase, Threat: threat, Exposed: map[ID]int{}}
	for i, key := range p.Belt {
		table.Belt[i] = Tool{Copy: allocate(key), Remaining: p.Tools[key].Charges}
	}
	for i, pile := range winner {
		table.Stacks[i] = nil
		for _, key := range pile {
			table.Stacks[i] = append(table.Stacks[i], allocate(key))
		}
	}
	table.Expose()
	return table, nil
}

// Expose freezes facts on first arrival, including a top later covered by a Hook.
// Scouting shows the underlying room but does not commit its danger early.
func (b *Board) Expose() {
	for _, pile := range b.Stacks {
		if len(pile) == 0 {
			continue
		}
		id := pile[0].ID
		if _, seen := b.Exposed[id]; !seen {
			b.Exposed[id] = b.Threat
		}
	}
}

// candidate places the required opening kinds in random order, then deals
// the remaining cards. Taking a card moves that pile alone.
func candidate(p *core.Pack, ph core.Phase, rng luck.Source, attempt int) [3][]string {
	deck := slices.Clone(ph.Cards)
	luck.Shuffle(rng, deck)
	first := slices.Clone(ph.Opening)
	luck.Shuffle(rng, first)
	var piles [3][]string
	for i, kind := range first {
		at := slices.IndexFunc(deck, func(key string) bool { return p.Rooms[key].Kind == kind })
		piles[i] = []string{deck[at]}
		deck = slices.Delete(deck, at, at+1)
	}
	for i, key := range deck {
		piles[i%3] = append(piles[i%3], key)
	}
	return resolveMysteries(p, piles, rng, attempt)
}
func resolveMysteries(p *core.Pack, piles [3][]string, rng luck.Source, attempt int) [3][]string {
	for _, pile := range piles {
		for i, key := range pile {
			if options := p.Rooms[key].Outcomes; len(options) > 0 {
				pile[i] = options[outcome(rng, len(options), attempt)]
			}
		}
	}
	return piles
}

// Alternate a random sample with a bounded sweep of the outcomes.
func outcome(rng luck.Source, n, attempt int) int {
	if attempt%2 == 1 {
		return (attempt / 2) % n
	}
	return rng.Index(n)
}

// Compare short sequences of choices, assuming fights can be won. Reward
// variety along a path. Reachability follows separately from construction:
// one exit, every room clearable, no command that can discard an exit.
func variety(p *core.Pack, piles [3][]string, last string, left int) int {
	if left == 0 {
		return 0
	}
	score := 0
	for i, pile := range piles {
		if len(pile) == 0 {
			continue
		}
		kind := p.Rooms[pile[0]].Kind
		score += changeOfKind(kind, last)
		if Terminal(kind) {
			continue
		}
		next := piles
		next[i] = pile[1:]
		score += variety(p, next, kind, left-1)
	}
	return score
}

func (b Board) Position(id ID) int {
	for i, pile := range b.Stacks {
		if len(pile) > 0 && pile[0].ID == id {
			return i
		}
	}
	return -1
}

func changeOfKind(kind, last string) int {
	if kind == last {
		return 0
	}
	return 1
}

func Terminal(kind string) bool { return kind == "portal" || kind == "boss" }

func (b *Board) Top() model.Copy { return b.Stacks[b.Active][0] }
