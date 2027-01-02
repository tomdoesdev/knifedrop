package run

import (
	"slices"

	core "knifedrop/content"
)

// A carve is the second half of taking a reward. The room stays on its stack
// until then, so its reward still says what there is to place.
type carve struct {
	die  ID
	face int // none for a binding
}
type decline struct{}

func (c carve) apply(t *transaction) error {
	i := slices.IndexFunc(t.Hero.Dice, func(d die) bool { return d.ID == c.die })
	t.Hero.Dice[i] = t.Hero.Dice[i].With(t.prize(t.pack, t.Board.Top()).Carving, c.face)
	t.clearRoom()
	return nil
}
func (decline) apply(t *transaction) error { t.clearRoom(); return nil }

// Spots are where a carving can go. They leave out whatever would change
// nothing, so there can be none.
func (s *state) spots(c core.Carving) []carve {
	first, last := 0, 0
	if c.OnFace() {
		first, last = 1, core.Faces
	}
	var out []carve
	for _, d := range s.Hero.Dice {
		for face := first; face <= last; face++ {
			if d.With(c, face) != d {
				out = append(out, carve{d.ID, face})
			}
		}
	}
	return out
}

func (o *options) carvings(s *state, p *core.Pack) {
	c := s.prize(p, s.Board.Top()).Carving
	action := "bind"
	if c.OnFace() {
		action = "carve"
	}
	for _, at := range s.spots(c) {
		o.add(Command{Action: action, Source: at.die, Branch: at.face})
	}
	o.add(Command{Action: "decline"})
}
