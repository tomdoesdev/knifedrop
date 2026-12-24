package sim

import (
	"cmp"
	"slices"
)

// Victory keeps the edges and danger of a fight after its monsters turn into loot.
type Victory struct {
	Danger int `json:"danger"`
	From   int `json:"from"`
	Last   int `json:"last"`
}

func (w Victory) beside(i int) bool { return i == w.From-1 || i == w.Last+1 }

// returnTerrain shuffles unused terrain back in once, preserving its level.
// It isn't held, so it neither grows nor adds threat.
func (v *delver) returnTerrain() {
	d := v.Delve
	before := len(d.Deck)
	for i, c := range d.Row {
		if c == nil || c.Kind().Kind != Terrain {
			continue
		}
		if !slices.ContainsFunc(d.Victories, func(w Victory) bool { return w.beside(i) }) {
			d.Deck = append(d.Deck, c)
		}
	}
	if len(d.Deck) > before {
		shuffled(v.luck(), d.Deck)
	}
}

// assessFight counts cards, not the number of enemies they produce. The
// first card has no company bonus. Only the two exposed edges can touch
// terrain or prizes, however many cards make up the fight.
func (m *muster) assessFight() {
	if !m.d.Plan().BuildFights {
		return
	}
	m.Danger = len(m.Cards) - 1 + oneIf(m.Tired)
	for _, c := range m.Cards {
		m.Danger += c.monsterDanger()
	}
	m.edge(m.From-1, m.From)
	m.edge(m.Last+1, m.Last)
}

// monsterDanger counts every card as if it were standing separately. The
// shared combat level of a pile hides its base card's own level. A lure
// raises that card once, up to its usual cap.
func (c *DelveCard) monsterDanger() int {
	n := min(TopLevel, cmp.Or(c.Own, c.Level)+c.power(raising))
	for _, other := range c.Pile {
		n += other.Level + 1
	}
	return n
}

// edge links a prize to this fight or applies the neighbouring terrain
// to everyone. Both cards stay in place for a fight on their far side.
func (m *muster) edge(i, edge int) {
	if i < 0 || i >= len(m.d.Row) {
		return
	}
	c := m.d.Row[i]
	if c == nil || c.Given {
		return
	}
	switch c.Kind().Kind {
	case Terrain:
		m.Danger += c.Level
		m.because("Fighting in %s", c.Name())
		m.applyTerrain(c)
	case Prize:
	default:
		return
	}
	m.Links = append(m.Links, Link{i, edge})
}

// applyTerrain separates your opening auras from those shared by all enemies.
func (m *muster) applyTerrain(c *DelveCard) {
	for _, r := range c.Kind().onFight {
		a := AuraStack{r.aura, r.n.At(c.Level)}
		if r.yours {
			m.Yours = append(m.Yours, a)
		} else {
			m.AllEnemies = append(m.AllEnemies, a)
		}
	}
}

// Payout is what one prize earns from completed fights on either side.
// Both the real walk and the preview gather these at the end of the row.
type Payout struct {
	Place, Danger, Memories int
}

var prizeThresholds = [...]int{3, 5, 7}

func (d *Delve) prizeAt(i int) Payout {
	p := Payout{Place: i}
	for _, w := range d.Victories {
		if w.beside(i) {
			p.Danger += w.Danger
		}
	}
	for _, threshold := range prizeThresholds {
		if p.Danger >= threshold {
			p.Memories++
		}
	}
	return p
}
