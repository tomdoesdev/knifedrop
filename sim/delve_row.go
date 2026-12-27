package sim

import (
	"fmt"
	"slices"
	"strings"
)

// Clash is everyone you'd fight together from one place on the board, and what the
// board does to them and you.
type Clash struct {
	From, Last int
	Cards      []*DelveCard
	Enemies    []Enemy
	OpeningAuras
	Why    []string // what caused all that
	Keeper bool
	Tired  bool
	Rested bool
	Danger int
}

// arrive is how you are when you get there, which depends on when you last rested.
func (m *muster) arrive() {
	m.Tired, m.Rested = m.d.Tired, m.d.Rested
	switch {
	case m.Tired:
		m.start(onTired, "You haven't rested since the last fight")
	case m.Rested:
		m.start(onRested, "You rested just before this fight")
	}
}

func (m *muster) start(rule, why string) {
	if auras := ruled(rule, 1, ""); auras != nil {
		m.Yours = append(m.Yours, auras...)
		m.because("%s. You %s", why, does(auras, youHave))
	}
}

// muster is a Clash that's still being worked out.
type muster struct {
	Clash
	d     *Delve
	kinds map[DelveCardID]bool // which monsters those are
	who   []EnemyID            // in the same order as Auras
}

func (m *muster) because(format string, args ...any) {
	m.Why = append(m.Why, fmt.Sprintf(format, args...))
}

// join brings enemies into the fight, who all start with the same auras.
func (m *muster) join(ids []EnemyID, auras []AuraStack) {
	for _, id := range ids {
		if len(m.who) >= mostRanked {
			return // there's no more room to wait
		}
		m.who = append(m.who, id)
		m.Auras = append(m.Auras, slices.Clone(auras))
	}
}

func (s *side) bringTeam(team []EnemyID) {
	first, led := len(s.who), []AuraStack(nil)
	for _, r := range s.k.gained(s.card.Level) {
		n := r.n.At(s.card.Level)
		if r.leader {
			led = append(led, r.gives(n, theirLevel))
			s.because("%s: one enemy is %s, because of its level", s.card.Name(), strings.ToLower(r.aura.Kind().Name))
			continue
		}
		s.give(r.gives(n, theirLevel), "their level")
	}
	s.join(team, s.auras)
	if first < len(s.who) {
		s.Auras[first] = append(s.Auras[first], led...)
	}
}

// addLate brings in everyone you were still holding when you reached the Keeper.
func (m *muster) addLate() {
	late := m.d.waiting()
	for _, c := range late {
		m.join(c.Who()[:1], nil)
	}
	if len(late) > 0 {
		m.because("Monsters you skipped that now fight beside the Keeper: %d", len(late))
	}
}

// theirLevel is where monsters get what their level lets them do.
const theirLevel = "Their level"

// side is the monsters from one card, and what the board does to them.
type side struct {
	*muster
	card  *DelveCard
	k     DelveCardKind
	auras []AuraStack
}

func (s *side) give(a AuraStack, why string) {
	if a.Aura != "" && a.Stacks > 0 {
		s.auras = append(s.auras, a)
		s.because("%s: %s, because of %s", s.card.Name(), a.Aura.stacked(a.Stacks), why)
	}
}

// keepCompany is what they get from any other kind of monster that's there.
func (s *side) keepCompany() {
	for _, p := range loaded.pairs {
		if p.On == s.card.ID && s.kinds[p.Cards[0]] && s.kinds[p.Cards[1]] {
			s.give(p.Gives, "the company it keeps")
		}
	}
}

// waiting is the monsters you're still holding when you reach the Keeper.
func (d *Delve) waiting() []*DelveCard {
	var late []*DelveCard
	for _, c := range d.Hand {
		if c.Kind().Kind == Monsters {
			late = append(late, c)
		}
	}
	return late
}

// Worth is what a treasure on the board gives you when the round ends.
type Worth struct{ Items, Collars int }

func (c *DelveCard) worth() Worth {
	k := c.Kind()
	return Worth{Items: k.Items.At(c.Level), Collars: k.Collars.At(c.Level)}
}

// Ahead is what would happen if you walked the board now, apart from the fights
// themselves. It can't know what they'll cost you.
type Ahead struct {
	Route   []Passage // projected timeline, including a forced battle before an event
	Clashes []Clash
	Prizes  []Payout

	// How each would change.
	Health, Threat, Strain, Items int

	Memories int

	Keeper bool // threat fills up on the way, or as the round ends
	Dies   bool
}

// Ahead finds out by walking a copy of the board, and winning every fight. So it
// can't disagree with what really happens.
func (r *Run) Ahead() Ahead {
	if r.Delve == nil {
		return Ahead{}
	}
	return r.stairAhead()
}

// winAhead advances the forecast past a fight without running combat.
func (v *delver) winAhead() []Clash {
	if v.met == nil {
		return nil
	}
	c := *v.met
	v.met = nil
	v.beatStair(nil)
	return []Clash{c}
}
