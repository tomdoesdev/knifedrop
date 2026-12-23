package main

import (
	"fmt"

	"knifedrop/sim"
)

// hitView is something to show happening to someone, over their head.
type hitView struct {
	At   string `json:"at"` // a square, or "you"
	Text string `json:"text"`
	Good bool   `json:"good"`
}

func hitsFrom(f *sim.Fight, events []sim.Event) []hitView {
	hits := []hitView{}
	for _, e := range events {
		switch e.Kind {
		case sim.EnemyHurt:
			hits = append(hits, hitView{At: e.Target.String(), Text: fmt.Sprintf("-%d", e.Amount)})
		case sim.AuraHurt:
			if e.Name == "" {
				hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("-%d", e.Amount)})
			}
			for _, enemy := range f.Enemies {
				if enemy.Subject() == e.Who {
					hits = append(hits, hitView{At: enemy.At.String(), Text: fmt.Sprintf("-%d", e.Amount)})
				}
			}
		case sim.EnemyDied:
			hits = append(hits, hitView{At: e.Target.String(), Text: "dies"})
		case sim.PlayerAttacked:
			text := fmt.Sprintf("-%d", e.Amount)
			if e.Amount == 0 {
				text = "blocked"
			}
			hits = append(hits, hitView{At: "you", Text: text, Good: e.Amount == 0})
		case sim.BlockGained:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("+%d block", e.Amount), Good: true})
		case sim.HealthPaid:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("-%d", e.Amount)})
		case sim.Healed:
			hits = append(hits, hitView{At: "you", Text: fmt.Sprintf("+%d", e.Amount), Good: true})
		}
	}
	return hits
}
