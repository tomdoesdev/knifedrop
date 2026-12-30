package sim

import (
	"fmt"
	"slices"
	"strings"
)

// Clash is who you'd fight for a card, and what the dungeon does to them and you.
type Clash struct {
	Enemies []Enemy
	OpeningAuras
	Why    []string // what caused all that
	Keeper bool
	Rested bool
	Danger int
}

// muster is a Clash that's still being worked out.
type muster struct {
	Clash
	d    *Delve
	card *DelveCard
	who  []EnemyID // in the same order as Auras
}

func (m *muster) because(format string, args ...any) {
	m.Why = append(m.Why, fmt.Sprintf(format, args...))
}

// Fights before the introductory period ended keep their difficulty, so fought is how many you'd won
// when you saw this card. Rest and surviving summons still count as you arrive.
func (d *Delve) clash(c *DelveCard, fought int) Clash {
	m := &muster{d: d, card: c, Clash: Clash{Danger: c.Level, Keeper: d.Door}}
	m.bringTeam()
	m.toughen(fought)
	m.arrive()
	m.standingAuras()
	m.AllEnemies = append(m.AllEnemies, ruled(d.Catalog, onDeeper, d.Level-1, "Your level of the dungeon")...)
	m.Enemies = lineUp(d.Catalog, m.who)
	return m.Clash
}

// theirLevel is where monsters get what their level lets them do.
const theirLevel = "Their level"

// bringTeam brings everyone from the card into the fight. They all start with the same auras, apart
// from the first, who can have more.
func (m *muster) bringTeam() {
	everyone, led := m.collared(), []AuraStack(nil)
	for r, n := range atLevel(m.card.kind(m.d.Catalog).gained(m.card.Level), m.card.Level) {
		a := r.gives(n, theirLevel)
		if r.leader {
			led = append(led, a)
		} else {
			everyone = append(everyone, a)
		}
		m.explainLevel(a, r.leader)
	}
	m.who = m.card.Who(m.d.Catalog)
	for range m.who {
		m.Auras = append(m.Auras, slices.Clone(everyone))
	}
	m.Auras[0] = append(m.Auras[0], led...)
}

// collared is what the collars you found do to the Keeper and anyone with them.
func (m *muster) collared() []AuraStack {
	if m.card.kind(m.d.Catalog).Kind != KeeperCard {
		return nil
	}
	auras := ruled(m.d.Catalog, onCollar, m.d.Collars, "The collars you found")
	for _, a := range auras {
		m.explain(a, "the collars you found")
	}
	return auras
}

func (m *muster) explainLevel(a AuraStack, leader bool) {
	if !leader {
		m.explain(a, "their level")
	} else if k := a.Aura.Kind(m.d.Catalog); !k.Hidden {
		m.because("%s: one enemy is %s, because of its level", m.card.Name(m.d.Catalog), strings.ToLower(k.Name))
	}
}

func (m *muster) explain(a AuraStack, why string) {
	if !a.Aura.Kind(m.d.Catalog).Hidden {
		m.because("%s: %s, because of %s", m.card.Name(m.d.Catalog), a.Aura.stacked(m.d.Catalog, a.Stacks), why)
	}
}

// arrive is how you are when you get there. A rest helps, and going without one costs nothing.
func (m *muster) arrive() {
	if m.Rested = m.d.Rested; !m.Rested {
		return
	}
	auras := ruled(m.d.Catalog, onRested, 1, "")
	m.Yours = append(m.Yours, auras...)
	if text := does(m.d.Catalog, auras, youHave); text != "" {
		m.because("You rested just before this fight. You %s", text)
	}
}

func (m *muster) standingAuras() {
	for _, c := range m.d.Stacks.Echoes {
		for _, r := range c.kind(m.d.Catalog).onNextFight {
			m.AllEnemies = append(m.AllEnemies, r.gives(r.n.At(c.Level), c.Name(m.d.Catalog)))
			if !r.aura.Kind(m.d.Catalog).Hidden {
				m.because("%s affects the next fight", c.Name(m.d.Catalog))
			}
		}
	}
}

// PendingFight freezes the public opening before combat starts. Enemy clocks and
// choices are private to combat and rebuilt from its original seed.
type PendingFight struct {
	Team    []PendingEnemy
	Opening OpeningAuras
	Why     []string
	Danger  int
}

type PendingEnemy struct {
	ID EnemyID
	At Rank
}

// freeze records final ranks, once the Keeper has taken priority. Combat can
// change threat and health after that.
func freeze(c Clash) *PendingFight {
	f := &PendingFight{Opening: c.OpeningAuras, Why: c.Why, Danger: c.Danger}
	for _, e := range c.Enemies {
		f.Team = append(f.Team, PendingEnemy{e.ID, e.At})
	}
	return f
}

func (f *PendingFight) clone() *PendingFight {
	if f == nil {
		return nil
	}
	out := *f
	out.Team = slices.Clone(f.Team)
	out.Why = slices.Clone(f.Why)
	out.Opening.Yours = slices.Clone(f.Opening.Yours)
	out.Opening.AllEnemies = slices.Clone(f.Opening.AllEnemies)
	out.Opening.Auras = slices.Clone(f.Opening.Auras)
	for i, side := range f.Opening.Auras {
		out.Opening.Auras[i] = slices.Clone(side)
	}
	return &out
}

// resumeClash restores the initial actors, never their mid-turn state.
// Save.Continue replays accepted combat commands after this point.
func (d *Delve) resumeClash() Clash {
	f := d.Stacks.Pending
	c := Clash{OpeningAuras: f.Opening, Why: f.Why, Keeper: d.Door}
	for _, e := range f.Team {
		c.Enemies = append(c.Enemies, d.Catalog.NewEnemy(e.ID, e.At))
	}
	return c
}
