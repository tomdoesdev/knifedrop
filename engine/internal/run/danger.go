package run

import (
	"cmp"
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine/internal/words"
	"slices"
	"strings"
)

// The frozen step decides what changes for each kind of enemy.
// Never look up today's meter to resolve a previously exposed encounter.
// A room that's still covered has no step yet, so show what it would get now.
func (s *state) danger(p *core.Pack, start Start, id ID) []core.Change {
	n, frozen := s.Board.Exposed[id]
	if !frozen {
		n = s.Board.Threat
	}
	if n == 0 {
		return nil
	}
	return p.Chapters[start.Chapter].Danger[n-1]
}

// Consequence says what a step changes, in the words the player decides by.
func consequence(p *core.Pack, step []core.Change) string {
	var all []string
	for _, c := range step {
		var parts []string
		if c.Move != "" {
			m := p.Moves[c.Move]
			parts = append(parts, fmt.Sprintf("opens with %s (%s) in %s", m.Name, words.Plain(p, m), words.Count(m.Turns, "turn")))
		}
		if c.Aura != "" {
			parts = append(parts, cmp.Or(c.Text, "starts with "+words.Stacks(p.Auras[c.Aura].Name, p.Auras[c.Aura].Fit(c.Stacks))))
		}
		all = append(all, p.Enemies[c.Enemy].Name+" "+strings.Join(parts, " and "))
	}
	return words.List(all)
}

// Affects keeps the changes to enemies that a fight can have, with everyone
// they could summon.
func affects(p *core.Pack, team []string, step []core.Change) []core.Change {
	var all []string
	for left := slices.Clone(team); len(left) > 0; left = left[1:] {
		if !slices.Contains(all, left[0]) {
			all = append(all, left[0])
			left = append(left, summons(p, left[0], step)...)
		}
	}
	return slices.DeleteFunc(slices.Clone(step), func(c core.Change) bool { return !slices.Contains(all, c.Enemy) })
}

// Summons are the enemies that one could call, also with a first move that
// threat gives it.
func summons(p *core.Pack, key string, step []core.Change) (who []string) {
	moves := p.Enemies[key].Every()
	for _, c := range step {
		if c.Enemy == key {
			moves = append(moves, c.Move)
		}
	}
	for _, move := range moves {
		who = append(who, p.Moves[move].Calls()...)
	}
	return who
}

func (s *state) roomView(p *core.Pack, pile []copyID, start Start) Room {
	r := s.visibleRoom(p, pile, start.Class)
	r.Danger = consequence(p, affects(p, p.Encounters[p.Rooms[pile[0].Key].Encounter].Team, s.danger(p, start, r.ID)))
	if _, frozen := s.Board.Exposed[r.ID]; !frozen && r.Danger != "" {
		r.Danger = fmt.Sprintf("At threat %d, %s", s.Board.Threat, r.Danger)
	}
	all := s.prize(p, pile[0])
	r.NoRoom = s.bag(p, start.Class).noRoom(all.Gear)
	r.NoSpot = all.Carving != core.Carving{} && len(s.spots(all.Carving)) == 0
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
	t.sold()
}
