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
		hits = append(hits, hitsOf(f, e)...)
	}
	return hits
}

// hitsOf is what one event shows, which is usually nothing.
func hitsOf(f *sim.Fight, e sim.Event) []hitView {
	switch e.Kind {
	case sim.EnemyHurt:
		return []hitView{{At: e.Target.String(), Text: fmt.Sprintf("-%d", e.Amount)}}
	case sim.AuraHurt:
		return auraHits(f, e)
	case sim.EnemyBroken:
		return []hitView{{At: e.Target.String(), Text: "broken", Good: true}}
	case sim.EnemyMissed:
		return []hitView{{At: e.Target.String(), Text: "misses", Good: true}}
	case sim.AttackDodged:
		return []hitView{{At: "you", Text: "dodged", Good: true}}
	case sim.EnemyRose:
		return []hitView{{At: e.Target.String(), Text: "gets up"}}
	case sim.EnemyDied:
		return []hitView{{At: e.Target.String(), Text: "dies"}}
	case sim.PlayerAttacked:
		if e.Amount == 0 {
			return []hitView{{At: "you", Text: "blocked", Good: true}}
		}
		return []hitView{{At: "you", Text: fmt.Sprintf("-%d", e.Amount)}}
	case sim.BlockGained:
		return []hitView{{At: "you", Text: fmt.Sprintf("+%d block", e.Amount), Good: true}}
	case sim.StrikeLanded:
		if e.Who == sim.You {
			return []hitView{{At: e.Target.String(), Text: "miss"}}
		}
	case sim.Healed:
		return []hitView{{At: "you", Text: fmt.Sprintf("+%d", e.Amount), Good: true}}
	}
	return nil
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
