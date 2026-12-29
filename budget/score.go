package budget

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"knifedrop/sim"
)

// Score is what a card's worth, and what it should be.
type Score struct {
	ID              sim.CardID
	Card            sim.CardKind
	Parts           []Part
	Missing         []Price // actual price keys an author can supply
	CombatDependent bool    // a static price cannot stand in for a live combat rule
	Points          float64
	Budget          float64
	Hits            int     // how many times equipment would add something
	Geared          float64 // the points with that added
	Why             string  // it's meant to break the budget, if this isn't empty
	Verdict         Verdict
}

// Part is one thing a card does.
type Part struct {
	Says   string  `json:"says"`
	Points float64 `json:"points"`
}

// Percent is how much of a card's budget some points are.
func (s Score) Percent(points float64) float64 { return 100 * points / s.Budget }

// Scorable requires both a complete price list and a known quantity.
// Keep this decision shared by reports, deck comparisons and Studio.
func (s Score) Scorable() bool {
	return !s.CombatDependent && len(s.Missing) == 0
}

// Note explains why the fixed parts alone might not add up to a score.
func (s Score) Note() string {
	if s.Why != "" {
		return s.Why
	}
	var notes []string
	if s.CombatDependent {
		notes = append(notes, "The result depends on combat conditions and has no fixed score")
	}
	if len(s.Missing) > 0 {
		var names []string
		for _, price := range s.Missing {
			names = append(names, price.Name)
		}
		notes = append(notes, "no price for "+strings.Join(names, ", "))
	}
	return strings.Join(notes, ". ")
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
	for _, act := range k.Acts {
		p.addAct(&s, act)
	}
	if k.Loud {
		s.add("adds threat", p, Price{Effects, loud}, 1)
	}
	for _, word := range k.Keywords {
		s.add(word.Name(), p, Price{Keywords, string(word)}, 1)
	}
	if k.HasRule(p.Catalog) {
		s.CombatDependent = true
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

// sale is one thing to pay for.
type sale struct {
	says  string
	price Price
	units int
	reach int // how many ranks it reaches at once, or 0 if you aim it
}

// addAct is one thing a card does. If something has to happen first, it only counts for as often
// as that does.
func (p *Prices) addAct(s *Score, act sim.Act) {
	often, says := 1.0, ""
	switch when := condition(s.Card, act.When); when {
	case "":
	case sim.SignDamaging: // it happens each time you hit someone, so there's no need to guess
		often, says = float64(s.Hits), " (each hit)"
	default:
		often, says = s.look(p, Price{Multiply, when}), " ("+when+")"
	}
	one := p.saleOf(act)
	if one.reach > 0 {
		often *= min(s.look(p, Price{Multiply, everyone}), float64(one.reach)) // 1 rank is only ever 1 enemy
		says += reaches(one.reach)
	}
	s.add(one.says+says, p, one.price, often*float64(one.units))
	if act.Deed.Do == "set_up" {
		less := sim.Sign{Means: sim.SignExerting, N: -act.N}
		s.add(less.String(p.Catalog)+" ("+sim.SignAttackCard+")", p, Price{Effects, discount}, s.look(p, Price{Multiply, sim.SignAttackCard})*float64(act.N))
	}
}

// condition is what multiply calls it.
func condition(k sim.CardKind, when string) string {
	if when != sim.SignSuper {
		return when
	}
	if k.Range[len(k.Range)-1].Front() {
		return inFront
	}
	return further
}

func (p *Prices) saleOf(act sim.Act) sale {
	d, says := act.Deed, cmp.Or(act.Says.String(p.Catalog), act.Deed.Do)
	switch {
	case d.Do == "":
		return p.signSale(act.Says[0])
	case d.Aura != "":
		a := d.Aura.Kind(p.Catalog)
		units := max(1, a.Strength(max(1, act.N))) * max(1, a.Lasts(d.Term).Turns)
		return sale{says, Price{Auras, string(d.Aura)}, units, d.Reach()}
	case d.Distance > 0:
		// It says how far, but a push or pull has one price however far it goes.
		return sale{act.Says[0].Means + " " + rankCount(int(d.Distance)), Price{Effects, priceOf(d.Do)}, 1, 0}
	case d.Do == "set_up": // act.N is what it takes off, and it's always 1 card
		return sale{says, Price{Effects, "draw_bonus"}, 1, 0}
	}
	return sale{says, Price{Effects, priceOf(d.Do)}, max(1, act.N) * max(1, d.Times), d.Reach()}
}

// signSale is for something that isn't a deed, so its sign is all there is to go on.
func (p *Prices) signSale(sign sim.Sign) sale {
	price := Price{Effects, signPrice(sign)}
	if sign.Coin {
		price = Price{Auras, sign.Means}
	}
	return sale{sign.String(p.Catalog), price, max(1, sign.N, -sign.N) * max(1, sign.Times) * max(1, sign.Turns), 0}
}

func rankCount(n int) string {
	if n == 1 {
		return "1 rank"
	}
	return fmt.Sprintf("%d ranks", n)
}

// reaches says why it counts for more than one enemy.
func reaches(ranks int) string {
	switch ranks {
	case 1:
		return ""
	case sim.Ranks:
		return " (" + everyone + ")"
	}
	return " (several ranks)"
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
	for _, act := range k.Acts {
		switch {
		case act.Deed.Do != "":
			n += act.Deed.Hits()
		case act.Says[0].Means == sim.SignDamaging, act.Says[0].Means == sim.SignSweeping:
			n += max(1, act.Says[0].Times)
		}
	}
	return n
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
	case !s.Scorable():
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
