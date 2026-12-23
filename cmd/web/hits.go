package main

import (
	"fmt"

	"knifedrop/sim"
)

// hitView is something to show happening to someone, over their head.
type hitView struct {
	At   string `json:"at"` // a rank, or "you"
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
			hits = append(hits, auraHits(f, e)...)
		case sim.EnemyBroken:
			hits = append(hits, hitView{At: e.Target.String(), Text: "broken", Good: true})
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

// auraHits is empty if it killed an enemy, because there's nobody to show it over.
func auraHits(f *sim.Fight, e sim.Event) []hitView {
	text := fmt.Sprintf("-%d", e.Amount)
	var hits []hitView
	if e.Name == "" {
		hits = append(hits, hitView{At: "you", Text: text})
	}
	for _, enemy := range f.Enemies {
		if enemy.Subject() == e.Who {
			hits = append(hits, hitView{At: enemy.At.String(), Text: text})
		}
	}
	return hits
}
