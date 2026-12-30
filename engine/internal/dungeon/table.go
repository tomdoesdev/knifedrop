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
	Lantern, Hook bool
	Seen          [3]ID
	Phase, Active int
	Stacks        [3][]copyID
}

// deal materialises the entire winning order once. Only player commands can
// change it afterwards. The validated final opening guarantees access to Camp.
func Deal(p *core.Pack, chapter string, phase int, rng *luck.Stream, allocate func(string) model.Copy) Board {
	ph := p.Chapters[chapter].Phases[phase]
	table := Board{Phase: phase, Lantern: true, Hook: true}
	best := -1
	var winner [3][]string
	for range 12 {
		piles := candidate(p, ph, rng)
		score := variety(p, piles, "", 3)
		if score > best {
			best, winner = score, piles
		}
	}
	for i, pile := range winner {
		table.Stacks[i] = nil
		for _, key := range pile {
			table.Stacks[i] = append(table.Stacks[i], allocate(key))
		}
	}
	return table
}

// candidate places the required opening kinds in random order, then deals
// the remaining cards. Taking a card moves that pile alone.
func candidate(p *core.Pack, ph core.Phase, rng *luck.Stream) [3][]string {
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
	return piles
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
