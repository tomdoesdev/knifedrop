package player

import (
	"slices"

	"knifedrop/sim"
)

// Visit is what a stop has for you.
type Visit struct {
	Threat   int        `json:"threat,omitempty"`
	Warning  string     `json:"warning,omitempty"`
	Merchant bool       `json:"merchant,omitempty"`
	ID       sim.StopID `json:"id"`
	Name     string     `json:"name"`
	Text     string     `json:"text"`
	Left     int        `json:"left"` // how many offers you can still take, or -1 for as many as you like
	Offers   []Offer    `json:"offers"`
}

// Offer is one thing you could take there.
type Offer struct {
	Sold    bool        `json:"sold,omitempty"`
	Threat  int         `json:"threat,omitempty"`
	Warning string      `json:"warning,omitempty"`
	Index   int         `json:"index"`
	Name    string      `json:"name"`
	Text    string      `json:"text"`
	Signs   []sim.Signs `json:"signs"`
	Card    *DeckCard   `json:"card,omitempty"` // what it sells, if it's a card or some equipment
	Price   int         `json:"price"`          // in memories. If it's for one of your cards, it's the lowest it could be
	Can     bool        `json:"can"`
	Why     string      `json:"why"`   // you can't, or nothing
	Needs   string      `json:"needs"` // what you have to choose for it: "card", "fragment", "die", or nothing

	Swap    int        `json:"swap"`   // how many spares you could give for it instead of paying, or 0
	Spares  []DeckCard `json:"spares"` // the ones you could give, with how many of each
	CanSwap bool       `json:"canSwap"`

	Cards     []ForCard     `json:"cards"`     // each of your cards that it could be for
	Fragments []ForFragment `json:"fragments"` // each of your fragments that it could be for
	Dice      []ForDie      `json:"dice"`      // each of your dice, even if it can't be for that one
}

// ForCard is what an offer would do to one of your cards.
type ForCard struct {
	Num   int       `json:"num"`
	Price int       `json:"price"`
	Can   bool      `json:"can"`
	Now   DeckCard  `json:"now"`
	After *DeckCard `json:"after,omitempty"` // with its new star, if it would get one
}

// ForDie is what an offer would do to one of your dice.
type ForDie struct {
	Own  int        `json:"own"` // which one, from 1
	Now  sim.DieNet `json:"now"`
	Can  bool       `json:"can"`
	Why  string     `json:"why,omitempty"` // you can't
	Ways []DieWay   `json:"ways"`          // one for each side you could choose, or only 1 if it's for the whole die
}

// DieWay is a die afterwards.
type DieWay struct {
	Side  int        `json:"side,omitempty"` // from 1, or 0 for the whole die
	Can   bool       `json:"can"`
	After sim.DieNet `json:"after"`
}

type ForFragment struct {
	Fragment
	Can bool `json:"can"`
}

func visitOf(r *sim.Run) *Visit {
	d := r.Delve
	if d.Visit == nil {
		return nil
	}
	k := d.Visit.Stop.Kind(d.Catalog)
	v := &Visit{ID: k.ID, Name: k.Name, Text: k.Text(d.Catalog, d.Level), Left: -1, Offers: []Offer{}}
	if k.Picks > 0 {
		v.Left = k.Picks - d.Visit.Taken
	}
	for i := range d.Visit.Wares {
		v.Offers = append(v.Offers, offerOf(r, i))
	}
	if d.Stacks != nil {
		v.stackTerms(r, k)
	}
	return v
}

func offerOf(r *sim.Run, i int) Offer {
	kind := r.Delve.Visit.Kind(r.Catalog, i)
	o := Offer{Index: i, Name: kind.Name, Text: kind.Says(r.Catalog, r.Delve.Level), Signs: linesOf(kind.Signs(r.Catalog, r.Delve.Level)),
		Price: r.Price(i, 0), Needs: kind.Needs(), Cards: []ForCard{}, Fragments: []ForFragment{}, Dice: []ForDie{}, Spares: []DeckCard{}}
	if id := r.Delve.Visit.Wares[i].Card; id != "" {
		card := foundCard(r, id)
		o.Card, o.Name, o.Text = &card, card.Name, card.Text
		o.swapping(r, kind.Swap)
	}
	command := sim.Command{Kind: sim.TakeOffer, Offer: i}
	switch o.Needs {
	case "card":
		o.forCards(r, command)
	case "fragment":
		o.forFragments(r, command)
	case "die":
		o.forDice(r, command)
	default:
		o.Why = why(r, command)
		o.Can = o.Why == ""
	}
	o.Sold = !o.Can && !o.CanSwap && r.Check(command) == sim.ErrSoldOut
	return o
}

// forCards lists the cards it could be for, even if you can't pay for it yet.
func (o *Offer) forCards(r *sim.Run, c sim.Command) {
	o.Why = "None of your cards can have that"
	for _, card := range r.Cards {
		c.Num = card.Num
		err := r.Check(c)
		if err != nil && err != sim.ErrMemories && err != sim.ErrTakenHere && err != sim.ErrSoldOut {
			continue
		}
		each := ForCard{Num: card.Num, Price: r.Price(c.Offer, card.Num), Can: err == nil, Now: aCard(r, card)}
		if r.Delve.Visit.Kind(r.Catalog, c.Offer).Stars() {
			card.Upgrades++
			after := aCard(r, card)
			each.After = &after
		}
		o.Cards = append(o.Cards, each)
		o.note(err, c, r)
	}
}

// note keeps the reason you can't, unless you could with another card.
func (o *Offer) note(err error, c sim.Command, r *sim.Run) {
	switch {
	case o.Can:
	case err == nil:
		o.Can, o.Why = true, ""
	default:
		o.Why = why(r, c)
	}
}

func (o *Offer) forFragments(r *sim.Run, c sim.Command) {
	o.Why = "You don't have a memory fragment yet"
	for _, id := range r.OwnFragments() {
		c.Fragment = id
		err := r.Check(c)
		o.Fragments = append(o.Fragments, ForFragment{Fragment: display{r.Catalog}.fragmentOf(id), Can: err == nil})
		o.note(err, c, r)
	}
}

func (o *Offer) forDice(r *sim.Run, c sim.Command) {
	o.Why = "You don't have any dice"
	kind := r.Delve.Visit.Kind(r.Catalog, c.Offer)
	for i, own := range r.OwnDice {
		c.Die = i + 1
		d := ForDie{Own: c.Die, Now: own.Net(r.Catalog)}
		for _, c.Side = range kind.Sides() {
			d.Ways = append(d.Ways, wayFor(r, c, kind, d.Now))
			o.note(r.Check(c), c, r)
			d.Why = why(r, c)
		}
		if d.Can = slices.ContainsFunc(d.Ways, func(w DieWay) bool { return w.Can }); d.Can {
			d.Why = ""
		}
		o.Dice = append(o.Dice, d)
	}
}

func wayFor(r *sim.Run, c sim.Command, o sim.Offer, now sim.DieNet) DieWay {
	way := DieWay{Side: c.Side, Can: r.Check(c) == nil, After: now}
	if after, err := o.Changes(r.Catalog, r.OwnDice, c); err == nil {
		way.After = after.Net(r.Catalog)
	}
	return way
}

func aCard(r *sim.Run, c sim.Card) DeckCard {
	return display{r.Catalog}.viewDeck(sim.DeckEntry{Card: c.ID, Growth: c.Growth, From: r.Source(c), Count: 1})
}

func ownDice(r *sim.Run) []sim.DieNet {
	return list(r.OwnDice, func(o sim.OwnDie) sim.DieNet { return o.Net(r.Catalog) })
}
