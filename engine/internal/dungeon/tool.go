package dungeon

import "knifedrop/engine/internal/model"

// Each copy belongs to this deal. An exhausted item stays in its slot
// for inspection and gets a fresh copy only when the next phase is dealt.
type Tool struct {
	model.Copy
	Remaining int
}

// Peek discloses the next card without committing its threat or changing order.
func (b *Board) Peek() {
	b.Seen[b.Active] = b.Stacks[b.Active][1].ID
}

// Swap keeps the old top known underneath. Exposure preserves the facts
// of either card if it had already been on top before.
func (b *Board) Swap() {
	pile := b.Stacks[b.Active]
	pile[0], pile[1] = pile[1], pile[0]
	b.Peek()
	b.Expose()
}
