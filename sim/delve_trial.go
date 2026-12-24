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

// wonBeside is every fight you've won that touches a place.
func (d *Delve) wonBeside(i int) []Victory {
	b := d.board()
	return slices.DeleteFunc(slices.Clone(d.Victories), func(w Victory) bool {
		return !slices.ContainsFunc(b.around(w.From, w.Last), func(l Link) bool { return l.From == i })
	})
}

// claim remembers a fight you've won, for the prizes it touches. Terrain only grows once
// its danger has been counted, so that's for later fights.
func (v *delver) claim(c Clash) {
	d := v.Delve
	d.Tired = true
	d.Victories = append(d.Victories, Victory{From: c.From, Last: c.Last, Danger: c.Danger})
	if d.Plan().TerrainGrows && !c.Keeper {
		v.growAround(c)
	}
}

// returnTerrain shuffles unused terrain back in once, preserving its level.
// It isn't held, so it neither grows nor adds threat.
func (v *delver) returnTerrain() {
	d := v.Delve
	before := len(d.Deck)
	for i, c := range d.Row {
		if c == nil || c.Kind().Kind != Terrain {
			continue
		}
		if len(d.wonBeside(i)) == 0 {
			d.Deck = append(d.Deck, c)
		}
	}
	if len(d.Deck) > before {
		shuffled(v.luck(), d.Deck)
	}
}

// assessFight counts cards, not the number of enemies they produce. The
// first card has no company bonus. Terrain and prizes count if they
// touch any of its cards, from either side, or from the floors above and below.
func (m *muster) assessFight() {
	if !m.d.Plan().BuildFights {
		return
	}
	m.Danger = len(m.Cards) - 1 + oneIf(m.Tired)
	for _, c := range m.Cards {
		m.Danger += c.monsterDanger()
	}
	for _, l := range m.d.board().around(m.From, m.Last) {
		m.edge(l)
	}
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
func (m *muster) edge(l Link) {
	c := m.d.Row[l.From]
	if c == nil || c.Given {
		return
	}
	switch c.Kind().Kind {
	case Terrain:
		m.Danger += c.Level
		m.because("Fighting in %s, level %d", c.Name(), c.Level)
		m.applyTerrain(c)
	case Prize:
	default:
		return
	}
	m.Links = append(m.Links, l)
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

// Payout is what one prize earns from the completed fights that touch it.
// Both the real walk and the preview gather these at the end of the row.
type Payout struct {
	Place, Danger, Memories int
}

func (d *Delve) prizeAt(i int) Payout {
	p := Payout{Place: i}
	for _, w := range d.wonBeside(i) {
		p.Danger += w.Danger
	}
	for _, threshold := range d.Row[i].Kind().Pays {
		if p.Danger >= threshold {
			p.Memories++
		}
	}
	return p
}
