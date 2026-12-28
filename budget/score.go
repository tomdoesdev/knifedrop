package budget

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Score is what a card's worth, and what it should be.
type Score struct {
	ID      sim.CardID
	Card    sim.CardKind
	Parts   []Part
	Missing []Price // whatever has no price, so the points can't be right
	Points  float64
	Budget  float64
	Hits    int     // how many times equipment would add something
	Geared  float64 // the points with that added
	Why     string  // it's meant to break the budget, if this isn't empty
	Verdict Verdict
}

// Part is one thing a card does.
type Part struct {
	Says   string  `json:"says"`
	Points float64 `json:"points"`
}

// Percent is how much of a card's budget some points are.
func (s Score) Percent(points float64) float64 { return 100 * points / s.Budget }

// Note is anything else there is to say about it.
func (s Score) Note() string {
	if s.Why != "" || len(s.Missing) == 0 {
		return s.Why
	}
	var names []string
	for _, price := range s.Missing {
		names = append(names, price.Name)
	}
	return "no price for " + strings.Join(names, ", ")
}

// Counts is whether it's a card you'd choose to play. The dungeon gives you the others.
func Counts(k sim.CardKind) bool {
	return !k.Item() && !k.Negative()
}

// ScoreAll is every card that counts.
func (p *Prices) ScoreAll() []Score {
	var all []Score
	for _, id := range p.Catalog.EveryCard() {
		if Counts(id.Kind(p.Catalog)) {
			all = append(all, p.Score(id))
		}
	}
	return all
}

// Score adds up one card, as you first get it.
func (p *Prices) Score(id sim.CardID) Score { return p.ScoreAt(id, 1) }

// ScoreAt is for a card that you've added stars to.
func (p *Prices) ScoreAt(id sim.CardID, stars int) Score {
	k := id.AtStars(p.Catalog, stars)
	s := Score{ID: id, Card: k, Budget: p.allows(k.Cost), Hits: hits(k), Why: p.exceptions[id]}
	for _, line := range k.Signs {
		p.addLine(&s, line)
	}
	if k.Loud {
		s.add("adds threat", p, Price{Effects, loud}, 1)
	}
	for _, word := range k.Keywords {
		s.add(word.Name(), p, Price{Keywords, string(word)}, 1)
	}
	if k.HasRule(p.Catalog) {
		s.Missing = append(s.Missing, Price{Effects, "combat-dependent effect"})
		s.Why = ""
	}
	s.Geared = s.Points + p.EachHit*float64(s.Hits)
	s.Verdict = p.verdict(s)
	return s
}

func (p *Prices) allows(cost int) float64 {
	if cost == 0 {
		return p.FreeCard
	}
	return p.EachExertion * float64(cost)
}

// addLine is one line of a card's signs. If there's a "then" in it, what's before that says
// when the rest happens.
func (p *Prices) addLine(s *Score, line sim.Signs) {
	often, says := 1.0, ""
	if at := slices.IndexFunc(line, func(sign sim.Sign) bool { return sign.Means == sim.SignThen }); at > 0 {
		when := condition(s.Card, line[:at])
		if when == sim.SignDamaging { // it happens each time you hit someone, so there's no need to guess
			often, says = float64(s.Hits), " (each hit)"
		} else {
			often, says = s.look(p, Price{Multiply, when}), " ("+when+")"
		}
		line = line[at+1:]
	}
	for _, sign := range line {
		p.addSign(s, sign, often, says)
	}
}

// condition is what multiply calls it.
func condition(k sim.CardKind, when sim.Signs) string {
	if when[0].Means != sim.SignSuper {
		return when[0].Means
	}
	if k.Range[len(k.Range)-1].Front() {
		return inFront
	}
	return further
}

func (p *Prices) addSign(s *Score, sign sim.Sign, often float64, says string) {
	// A movement sign shows the distance, but a push or pull is priced
	// once per action, including the original unnumbered push.
	label, units := p.pricedUnits(sign)
	often *= float64(units * max(1, sign.Times) * max(1, sign.Turns))
	if s.Card.Calls() && againstThem(sign) {
		often *= min(s.look(p, Price{Multiply, everyone}), float64(s.Card.Reach())) // 1 rank is only ever 1 enemy
		says += reaches(s.Card)
	}
	price := Price{Effects, nameOf(sign)}
	if sign.Coin {
		price.Group = Auras
	}
	s.add(label+says, p, price, often)
}

func (p *Prices) pricedUnits(sign sim.Sign) (string, int) {
	if !sign.Coin && sign.N > 0 && (sign.Means == sim.SignPushing || sign.Means == sim.SignDragging) {
		ranks := "ranks"
		if sign.N == 1 {
			ranks = "rank"
		}
		return fmt.Sprintf("%s %d %s", sign.Means, sign.N, ranks), 1
	}
	return sign.String(p.Catalog), max(1, sign.N, -sign.N)
}

// reaches says why it counts for more than one enemy.
func reaches(k sim.CardKind) string {
	switch k.Reach() {
	case 1:
		return ""
	case sim.Ranks:
		return " (" + everyone + ")"
	}
	return " (several ranks)"
}

func againstThem(s sim.Sign) bool {
	return s.Means == sim.SignDamaging || s.Coin && !s.Good
}

func (s *Score) add(says string, p *Prices, price Price, times float64) {
	points := s.look(p, price) * times
	s.Parts = append(s.Parts, Part{says, points})
	s.Points += points
}

// look finds a price, or remembers that there isn't one.
func (s *Score) look(p *Prices, price Price) float64 {
	points, ok := p.each[price]
	if !ok && !slices.Contains(s.Missing, price) {
		s.Missing = append(s.Missing, price)
	}
	return points
}

// hits is how many times you hit the enemy you aim at.
func hits(k sim.CardKind) int {
	if k.Shape() != sim.Attack {
		return 0
	}
	n := 0
	for _, sign := range whatHappens(k.Signs) {
		if sign.Means == sim.SignDamaging || sign.Means == sim.SignSweeping {
			n += max(1, sign.Times)
		}
	}
	return n
}

// whatHappens leaves out when.
func whatHappens(lines []sim.Signs) sim.Signs {
	var all sim.Signs
	for _, line := range lines {
		at := slices.IndexFunc(line, func(sign sim.Sign) bool { return sign.Means == sim.SignThen })
		all = append(all, line[at+1:]...)
	}
	return all
}

// Verdict is which part of the report a card goes in.
type Verdict string

const (
	Weak      Verdict = "Weak"
	Fine      Verdict = "On budget"
	Strong    Verdict = "Strong"
	OnPurpose Verdict = "Meant to break the budget"
	Unknown   Verdict = "Can't be scored yet"
)

func (p *Prices) verdict(s Score) Verdict {
	switch {
	case s.Why != "":
		return OnPurpose
	case len(s.Missing) > 0:
		return Unknown
	}
	return p.band(s.Percent(s.Points))
}

// band is whether a percentage is weak or strong.
func (p *Prices) band(percent float64) Verdict {
	switch percent = math.Round(percent); { // so it agrees with what's shown
	case percent < p.WeakBelow:
		return Weak
	case percent > p.StrongAbove:
		return Strong
	}
	return Fine
}
