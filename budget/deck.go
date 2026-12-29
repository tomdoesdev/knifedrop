package budget

import (
	"math"
	"slices"

	"knifedrop/sim"
)

// A deck can be weak even if every card in it is fair. You draw a new hand each turn, and can
// only pay for some of it, so what you can afford matters as much as what you draw. docs/decks.md
// explains all of this.

// Deck is some cards, and who's using them.
type Deck struct {
	Name       string           `json:"name"`
	Adventurer sim.AdventurerID `json:"adventurer"`
	Class      sim.ClassID      `json:"class"` // for what's always true of you, or nothing for the adventurer's own
	Cards      []sim.CardID     `json:"cards"`
}

// EffectiveClass resolves a blank selection for the simulation and its
// cache key. Keep the saved deck blank so it follows future class changes.
func (d Deck) EffectiveClass(cat *sim.Catalog) sim.ClassID {
	if d.Class != "" {
		return d.Class
	}
	return d.Adventurer.Kind(cat).Class
}

// DeckScore is what a deck can do in a turn, once a fight's going.
type DeckScore struct {
	Verdict Verdict  `json:"verdict"`
	Percent *float64 `json:"percent"` // nothing if none of its cards can be scored
	Points  float64  `json:"points"`  // each turn
	Budget  float64  `json:"budget"`  // the same, if every card was exactly on budget

	Size    int     `json:"size"`
	Cost    float64 `json:"cost"`     // the average
	Draw    float64 `json:"draw"`     // how many points you get for each card you draw
	Plays   float64 `json:"plays"`    // how many cards you can keep playing each turn
	Short   string  `json:"short"`    // which you run out of first, or nothing if it's even
	Attack  int     `json:"attack"`   // how many cards attack
	Defend  int     `json:"defend"`   // and defend
	Lean    string  `json:"lean"`     // which of those there's a lot more of, or nothing
	NoHit   float64 `json:"no_hit"`   // the chance in percent that your first hand has no attack
	NoGuard float64 `json:"no_guard"` // or no defense
	Dud     bool    `json:"dud"`      // one of those is too likely

	Cards  []Link  `json:"cards"`
	Combos []Combo `json:"combos"`
}

// Link is one kind of card in a deck.
type Link struct {
	ID    sim.CardID `json:"id"`
	Count int        `json:"count"`
	Less  *Shift     `json:"less"` // what 1 fewer does to the deck's score, or nothing if it can't be scored
	Weak  bool       `json:"weak"` // it's holding the deck back
}

// Shift is how far a deck's score moves when its cards change, and the main reason.
type Shift struct {
	By  float64 `json:"by"`  // of its percentage
	Why string  `json:"why"` // or nothing if it doesn't move
}

// The score is for 1 turn. So it only moves if a draw is worth something else, or if you can pay
// for a different number of cards. Having more cards does nothing by itself.
const (
	BetterDraws = "better draws"
	WorseDraws  = "worse draws"
	MorePlays   = "more plays"
	FewerPlays  = "fewer plays"
)

// Combo is a chain that a deck has all the cards for.
type Combo struct {
	Cards  []sim.CardID `json:"cards"`
	Earns  sim.CardID   `json:"earns"`
	Chance float64      `json:"chance"` // of starting with all of them, in percent
}

const (
	Attacks  = "attack"
	Defenses = "defense"
	Draws    = "draws"
	Exertion = "exertion"
)

// pace is what a deck does each turn.
type pace struct{ cost, draw, plays float64 }

func (p pace) points() float64 { return p.plays * p.draw }

// paceOf is worked out from averages. Each card you play costs you its exertion, and the 1 you'd
// have got back for leaving it.
func paceOf(cards []Score, recovery int) pace {
	if len(cards) == 0 {
		return pace{}
	}
	var p pace
	for _, s := range cards {
		p.cost += float64(s.Card.Cost)
		p.draw += s.Points
	}
	n := float64(len(cards))
	p.cost, p.draw = p.cost/n, p.draw/n
	p.plays = min(sim.CardsATurn, affordable(p.cost, recovery))
	return p
}

// affordable is how many cards you could pay for each turn, if you drew enough of them.
func affordable(cost float64, recovery int) float64 {
	return float64(recovery+sim.CardsATurn) / (cost + 1)
}

// usualPlays is how many cards you'd usually play each turn. Discarding the rest pays for about that
// many, if they cost what most cards do.
const usualPlays = 2

// turnBudget is a usual turn of cards that are exactly on budget, and that cost all you get back.
func (p *Prices) turnBudget(recovery int) float64 {
	return p.EachExertion * float64(recovery+sim.CardsATurn-usualPlays)
}

// scorable leaves out cards without a fixed score. The page says which.
func (p *Prices) scorable(ids []sim.CardID) []Score {
	var all []Score
	for _, id := range ids {
		if s := p.Score(id); s.Scorable() {
			all = append(all, s)
		}
	}
	return all
}

// ScoreDeck works out everything about a deck that you can without playing it.
func (p *Prices) ScoreDeck(d Deck, r Rules) DeckScore {
	recovery := d.Adventurer.Kind(p.Catalog).Recovery
	cards := p.scorable(d.Cards)
	turn := paceOf(cards, recovery)
	s := DeckScore{
		Size: len(d.Cards), Cost: turn.cost, Draw: turn.draw, Plays: turn.plays,
		Points: turn.points(), Budget: p.turnBudget(recovery),
	}
	if s.Verdict = Unknown; len(cards) > 0 {
		s.Percent = new(100 * s.Points / s.Budget)
		s.Verdict = p.band(*s.Percent)
		s.Short = short(turn.cost, recovery)
	}
	s.balance(p.Catalog, d.Cards, r)
	s.Cards = p.links(d, r)
	return s
}

// short is what you run out of first, if it's a problem. You'll nearly always have some cards left
// over, and they help you recover, so that alone isn't one.
func short(cost float64, recovery int) string {
	switch plays := affordable(cost, recovery); {
	case plays > sim.CardsATurn+.1:
		return Draws
	case plays < usualPlays-.1:
		return Exertion
	}
	return ""
}

type openingCards struct {
	ids          []sim.CardID
	hits, guards int
}

func (p *openingCards) add(id sim.CardID, k sim.CardKind) {
	p.ids = append(p.ids, id)
	if k.CountsAs(sim.Attack) {
		p.hits++
	}
	if k.CountsAs(sim.Defend) {
		p.guards++
	}
}

func openingPools(cat *sim.Catalog, cards []sim.CardID) (innate, ordinary openingCards) {
	for _, id := range cards {
		k := id.Kind(cat)
		if k.Has(sim.Innate) {
			innate.add(id, k)
		} else {
			ordinary.add(id, k)
		}
	}
	return innate, ordinary
}

// balance is how many cards attack and defend, and how likely you are to start without one.
func (s *DeckScore) balance(cat *sim.Catalog, cards []sim.CardID, r Rules) {
	innate, ordinary := openingPools(cat, cards)
	s.Attack, s.Defend = innate.hits+ordinary.hits, innate.guards+ordinary.guards
	s.Lean = lean(s.Attack, s.Defend, r.Lopsided)
	// Reserve the guaranteed cards, then sample the unfilled slots.
	// Above the hand limit the sample comes from Innate cards alone.
	draws := min(len(ordinary.ids), max(0, sim.CardsATurn-len(innate.ids)))
	if len(innate.ids) > sim.OpeningLimit {
		ordinary, innate, draws = innate, openingCards{}, sim.OpeningLimit
	}
	if innate.hits == 0 {
		s.NoHit = chanceOfNone(len(ordinary.ids), ordinary.hits, draws)
	}
	if innate.guards == 0 {
		s.NoGuard = chanceOfNone(len(ordinary.ids), ordinary.guards, draws)
	}
	s.Combos = combos(cat, ordinary.ids, innate.ids, draws)
	s.Dud = s.Size > 0 && max(s.NoHit, s.NoGuard) > r.DudAbove
}

func lean(attack, defend int, lopsided float64) string {
	switch a, d := float64(attack), float64(defend); {
	case attack > defend && a >= lopsided*d:
		return Attacks
	case defend > attack && d >= lopsided*a:
		return Defenses
	}
	return ""
}

// links is each kind of card, in the order they come. A card's weak if you'd be better off with
// one fewer.
func (p *Prices) links(d Deck, r Rules) []Link {
	var all []Link
	for i, id := range d.Cards {
		if j := slices.IndexFunc(all, func(l Link) bool { return l.ID == id }); j >= 0 {
			all[j].Count++
			continue
		}
		l := Link{ID: id, Count: 1}
		if p.Score(id).Scorable() && len(d.Cards) > 1 {
			l.Less = p.Since(d, d.with(slices.Delete(slices.Clone(d.Cards), i, i+1)))
			l.Weak = l.Less != nil && l.Less.By >= r.WeakLink
		}
		all = append(all, l)
	}
	return all
}

func (d Deck) with(cards []sim.CardID) Deck {
	d.Cards = cards
	return d
}

// More is what 1 more of a card does to a deck's score, or nothing if it can't be scored.
func (p *Prices) More(d Deck, id sim.CardID) *Shift {
	if !p.Score(id).Scorable() {
		return nil
	}
	return p.Since(d, d.with(append(slices.Clone(d.Cards), id)))
}

// Since is how a deck's score compares with what it was. There's nothing to say if either can't
// be scored, or if someone else is using it, because their budget isn't the same.
func (p *Prices) Since(was, is Deck) *Shift {
	before, after := p.scorable(was.Cards), p.scorable(is.Cards)
	if len(before) == 0 || len(after) == 0 || was.Adventurer != is.Adventurer {
		return nil
	}
	recovery := is.Adventurer.Kind(p.Catalog).Recovery
	return new(shift(paceOf(before, recovery), paceOf(after, recovery), p.turnBudget(recovery)))
}

// shift splits the change in two, and those always add up to all of it. The bigger one is why.
func shift(was, is pace, budget float64) Shift {
	draws := (is.draw - was.draw) * (was.plays + is.plays) / 2
	plays := (is.plays - was.plays) * (was.draw + is.draw) / 2
	s := Shift{By: 100 * (draws + plays) / budget}
	switch {
	case math.Abs(s.By) < .001: // it's only rounding
		s.By = 0
	case s.By > 0 && draws >= plays:
		s.Why = BetterDraws
	case s.By > 0:
		s.Why = MorePlays
	case draws <= plays:
		s.Why = WorseDraws
	default:
		s.Why = FewerPlays
	}
	return s
}

// combos is every chain a deck can finish.
func combos(cat *sim.Catalog, cards, guaranteed []sim.CardID, draws int) []Combo {
	all := []Combo{}
	for _, chain := range cat.EveryChain() {
		want := missingCards(chain.Cards, guaranteed)
		if chance := chanceOfAll(cards, want, draws); chance > 0 {
			all = append(all, Combo{chain.Cards, chain.Earns, chance})
		}
	}
	return all
}

// One guaranteed copy fills one chain slot, even for repeated cards.
func missingCards(chain, held []sim.CardID) []sim.CardID {
	want := slices.Clone(chain)
	for _, id := range held {
		if i := slices.Index(want, id); i >= 0 {
			want = slices.Delete(want, i, i+1)
		}
	}
	return want
}

// chanceOfNone is how often a first hand has none of some cards, in percent.
func chanceOfNone(size, some, hand int) float64 {
	return 100 * ways(size-some, hand) / ways(size, hand)
}

// chanceOfAll is how often a first hand has all of some cards, in percent.
func chanceOfAll(deck, want []sim.CardID, hand int) float64 {
	return 100 * waysToHave(deck, want, hand) / ways(len(deck), hand)
}

// waysToHave is how many hands have at least these cards. It takes one kind at a time.
func waysToHave(deck, want []sim.CardID, hand int) float64 {
	if len(want) == 0 {
		return ways(len(deck), hand)
	}
	is := func(id sim.CardID) bool { return id == want[0] }
	others, left := slices.DeleteFunc(slices.Clone(deck), is), slices.DeleteFunc(slices.Clone(want), is)
	have, need := len(deck)-len(others), len(want)-len(left)
	total := 0.0
	for n := need; n <= min(have, hand); n++ {
		total += ways(have, n) * waysToHave(others, left, hand-n)
	}
	return total
}

// ways is how many ways there are to choose some things from a number of them.
func ways(from, choose int) float64 {
	if choose < 0 || choose > from {
		return 0
	}
	n := 1.0
	for i := range choose {
		n *= float64(from-i) / float64(i+1)
	}
	return n
}
