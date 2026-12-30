package run

import (
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine/internal/words"
	"slices"
)

// The frozen step selects an extra opening move for the named enemy.
// Never look up today's meter to resolve a previously exposed encounter.
func (s *state) danger(p *core.Pack, start Start, id ID) core.Danger {
	n := s.Board.Exposed[id]
	if n == 0 {
		return core.Danger{}
	}
	return p.Chapters[start.Chapter].Danger[n-1]
}
func consequence(p *core.Pack, d core.Danger) string {
	m := p.Moves[d.Move]
	return fmt.Sprintf("%s opens with %s (%s) in %s", p.Enemies[d.Enemy].Name, m.Name, p.MoveEffect(m), words.Count(m.Turns, "turn"))
}
func (s *state) roomView(p *core.Pack, pile []copyID, start Start) Room {
	r := visibleRoom(p, pile, start.Class)
	d := s.danger(p, start, r.ID)
	if slices.Contains(p.Encounters[p.Rooms[pile[0].Key].Encounter].Team, d.Enemy) {
		r.Danger = consequence(p, d)
	}
	return r
}

// At the cap the alternative is mandatory for this purchase. There is
// always a leave command. No threat change advances a phase or starts a boss.
func (t *transaction) bargain() {
	if t.Board.Threat < len(t.pack.Chapters[t.start.Chapter].Danger) {
		t.Board.Threat++
	} else {
		t.Hero.MaxHP -= t.pack.Rooms[t.Board.Top().Key].MaxCost
		t.Hero.HP = min(t.Hero.HP, t.Hero.MaxHP)
	}
	t.claim()
}
