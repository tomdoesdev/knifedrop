package headless

import "knifedrop/sim"

// Cheat is a change from the test menu. sim.CheatKind lists what each one does, and what it needs.
type Cheat struct {
	Do sim.CheatKind `json:"do"`
	ID string        `json:"id,omitempty"` // of what it gives you
	On CardRef       `json:"on,omitempty"` // which of your cards it's for
	To int           `json:"to,omitempty"` // how many you'll have, or a grid on this level
}

func (l Line) cheat(r *sim.Run) (sim.Command, error) {
	c := sim.Cheat{Do: l.Cheat.Do, ID: l.Cheat.ID, To: l.Cheat.To}
	if l.Cheat.On != "" {
		cards := append(append([]sim.Card{}, r.Cards...), r.Added...)
		i, err := l.Cheat.On.in(r.Catalog, "deck", cards)
		if err != nil {
			return sim.Command{}, err
		}
		c.Num = cards[i].Num
	}
	return sim.Command{Kind: sim.Cheating, Cheat: &c}, nil
}

// recordCheat names the exact card, so it replays the same.
func recordCheat(r *sim.Run, c sim.Cheat) Line {
	l := Cheat{Do: c.Do, ID: c.ID, To: c.To}
	if c.Num != 0 {
		for _, card := range append(append([]sim.Card{}, r.Cards...), r.Added...) {
			if card.Num == c.Num {
				l.On = numbered(card.ID, c.Num)
			}
		}
	}
	return Line{Cheat: &l}
}
