package sim

import (
	"errors"
	"slices"

	lua "github.com/yuin/gopher-lua"
)

// Some stops offer you things, such as a camp, an event or a merchant. Each offer has a
// price in memories, which can be nothing, and a list of what it does. They're all written in Lua,
// so a new kind of stop needs no new rules.

// Offer is one thing you could take at a stop.
type Offer struct {
	Name  string
	most  int      // how many times you can take it in one visit
	limit int      // and in a whole run, or 0 for as often as you like
	cost  int      // in memories
	price callback // what it costs, if that depends on something
	stock string   // what it sells, if that's luck: "cards" or "items"
	count int      // and how many different ones are out
	owned int      // for items, the chance that 1 of them is a piece you have, in percent
	Swap  int      // and how many spares you can give for one instead of paying, or 0
	does  []rowDeed
}

// Visit is what a stop has out for you, until you leave.
type Visit struct {
	Stop  StopID `json:"stop"` // which one's offering. An event can turn out to be something else
	Wares []Ware `json:"wares"`
	Taken int    `json:"taken,omitempty"`
}

// Ware is an offer that's out. If it's a card or some equipment, it says which.
type Ware struct {
	Offer int    `json:"offer"`
	Card  CardID `json:"card,omitempty"`
	Taken int    `json:"taken,omitempty"`
}

var (
	ErrMemories   = errors.New("you don't have enough memories")
	ErrNoOffer    = errors.New("nobody's offering that here")
	ErrTakenHere  = errors.New("you've already chosen what to do here")
	ErrSoldOut    = errors.New("there's none of that left")
	ErrWhichCard  = errors.New("choose one of your cards for it")
	ErrNoStar     = errors.New("that card can't have another star")
	ErrLastAttack = errors.New("you can't forget your last attack")
	ErrWearing    = errors.New("take that off before you forget it")
)

// The things an offer can ask you to choose.
const (
	needsCard     = "card"
	needsFragment = "fragment"
)

func (v *Visit) clone() *Visit {
	if v == nil {
		return nil
	}
	c := *v
	c.Wares = slices.Clone(v.Wares)
	return &c
}

// Kind is the offer a ware is for.
func (v *Visit) Kind(cat *Catalog, i int) Offer { return v.Stop.kind(cat).Offers[v.Wares[i].Offer] }

// Says is what an offer does, in words.
func (o Offer) Says(cat *Catalog, level int) string { return said(cat, o.does, level) }

// Signs is the same, without them.
func (o Offer) Signs(cat *Catalog, level int) []Signs {
	if o.stock != "" {
		return []Signs{means(stockSigns[o.stock])}
	}
	return showsOf(cat, o.does, level)
}

var stockSigns = map[string]string{"cards": SignAnyCard, "items": SignItems}

// Needs is what you have to choose for it: "card", "fragment", "die", or nothing.
func (o Offer) Needs() string {
	for _, r := range o.does {
		if r.needs != "" {
			return r.needs
		}
	}
	return ""
}

// Stars is whether it gives one of your cards another star.
func (o Offer) Stars() bool { return doing(o.does, starring) }

// openVisit sets out everything a stop offers.
func (v *delver) openVisit(k StopKind) {
	if len(k.Offers) == 0 {
		return
	}
	visit := &Visit{Stop: k.ID}
	for i, o := range k.Offers {
		if o.stock == "" {
			visit.Wares = append(visit.Wares, Ware{Offer: i})
			continue
		}
		for _, id := range stocks[o.stock](v, o) {
			visit.Wares = append(visit.Wares, Ware{Offer: i, Card: id})
		}
	}
	v.Delve.Visit = visit
}

// stocks is where each kind of stock comes from.
var stocks = map[string]func(*delver, Offer) []CardID{
	"cards": func(v *delver, o Offer) []CardID {
		var all []CardID
		for _, id := range v.Classes() {
			all = append(all, id.Cards(v.Catalog)...)
		}
		return someOf(v, all, nil, o.count)
	},
	"items": func(v *delver, o Offer) []CardID { return v.pieces(o.count, o.owned) },
}

// asking is what a price can go by.
type asking struct{ stars, bought, level int }

var askingFields = map[string]func(asking) lua.LValue{
	"stars":  func(a asking) lua.LValue { return lua.LNumber(a.stars) },
	"bought": func(a asking) lua.LValue { return lua.LNumber(a.bought) },
	"level":  func(a asking) lua.LValue { return lua.LNumber(a.level) },
}

// Price is what an offer costs in memories, for one of your cards if it needs one.
func (r *Run) Price(ware, num int) int {
	return r.Delve.price(r.Person, purchase{Index: ware, Num: num})
}

func (d *Delve) price(p *Person, c purchase) int {
	o := d.Visit.Kind(d.Catalog, c.Index)
	if o.price == nil {
		return o.cost
	}
	a := asking{stars: 1, bought: d.Bought[o.Name], level: d.Level}
	if i := p.ownCard(c.Num); i >= 0 {
		a.stars = p.Cards[i].Stars()
	}
	n, _ := o.price(a).(lua.LNumber)
	return max(0, int(n))
}

func (p *Person) ownCard(num int) int {
	return slices.IndexFunc(p.Cards, func(c Card) bool { return c.Num == num })
}

// canTake says why you can't take an offer, or returns nil if you can.
func (d *Delve) canTake(p *Person, c purchase) error {
	if d.Phase != Walking && d.Phase != Visiting {
		return ErrNotNow
	}
	if d.Visit == nil || c.Index < 0 || c.Index >= len(d.Visit.Wares) {
		return ErrNoOffer
	}
	if err := d.sells(c.Index); err != nil {
		return err
	}
	if len(c.Give) > 0 {
		return d.canSwap(p, c)
	}
	if err := d.Visit.Kind(d.Catalog, c.Index).suits(d, p, c); err != nil {
		return err
	}
	return errorIf(d.price(p, c) > p.Memories, ErrMemories)
}

// sells is whether there's any left, for you.
func (d *Delve) sells(i int) error {
	picks, o := d.Visit.Stop.kind(d.Catalog).Picks, d.Visit.Kind(d.Catalog, i)
	switch {
	case picks > 0 && d.Visit.Taken >= picks:
		return ErrTakenHere
	case d.Visit.Wares[i].Taken >= o.most, o.limit > 0 && d.Bought[o.Name] >= o.limit:
		return ErrSoldOut
	}
	return nil
}

// suits is whether everything it does could happen, to what you've chosen.
func (o Offer) suits(d *Delve, p *Person, c purchase) error {
	for _, r := range o.does {
		if r.allowed != nil {
			if err := r.allowed(d, p, c); err != nil {
				return err
			}
		}
	}
	return o.suitsDie(p, c.Die)
}

// takeOffer pays for something, and then gives it to you.
func (v *delver) takeOffer(c purchase) {
	d := v.Delve
	o, price := d.Visit.Kind(v.Catalog, c.Index), d.price(v.Person, c)
	if len(c.Give) > 0 {
		v.drop(c.Give)
		price = 0
	}
	d.Visit = d.Visit.clone()
	ware := &d.Visit.Wares[c.Index]
	ware.Taken++
	d.Visit.Taken++
	if d.Bought == nil {
		d.Bought = map[string]int{}
	}
	d.Bought[o.Name]++
	if v.Memories -= price; price > 0 {
		v.emit(Event{Kind: MemoriesSpent, Amount: price})
	}
	if ware.Card != "" {
		v.keep(ware.Card)
	}
	v.happen(o.does, d.Level, passing{from: o.Name, chose: c})
	if d.Stacks != nil {
		v.finishStackOffer(o)
		return
	}
	if v.outcome == Ongoing && !v.offerLoot() {
		v.settle()
	}
}

// visitCommands is everything you might take here.
func (d *Delve) visitCommands(p *Person) []Command {
	if d.Visit == nil {
		return nil
	}
	var all []Command
	for i := range d.Visit.Wares {
		all = append(all, p.waysToTake(i, d.Visit.Kind(d.Catalog, i))...)
		all = append(all, p.waysToSwap(i, d.Visit.Kind(d.Catalog, i))...)
	}
	return all
}

// waysToTake is an offer with everything that it could be for.
func (p *Person) waysToTake(offer int, o Offer) []Command {
	c := Command{Kind: TakeOffer, Offer: offer}
	var all []Command
	switch o.Needs() {
	case needsDie:
		return p.waysToBuild(c, o)
	case needsCard:
		for _, card := range p.Cards {
			c.Num = card.Num
			all = append(all, c)
		}
	case needsFragment:
		for _, id := range p.OwnFragments() {
			c.Fragment = id
			all = append(all, c)
		}
	default:
		all = append(all, c)
	}
	return all
}

// These are what an offer can do to one of your cards.

func canStar(_ *Delve, p *Person, c purchase) error {
	i := p.ownCard(c.Num)
	switch {
	case i < 0:
		return ErrWhichCard
	case p.Cards[i].kind(p.Catalog).Item():
		return ErrOnlyCopies
	case p.Cards[i].Stars() >= p.Cards[i].ID.kind(p.Catalog).MostStars():
		return ErrNoStar
	}
	return nil
}

func (v *delver) addStar(m passing) {
	i := v.ownCard(m.chose.Num)
	v.Cards = slices.Clone(v.Cards) // the last fight's copies share it
	v.Cards[i].Upgrades++
	v.emit(starred(v.Catalog, v.Cards[i]))
}

func canForget(_ *Delve, p *Person, c purchase) error {
	i := p.ownCard(c.Num)
	switch {
	case i < 0:
		return ErrWhichCard
	case slices.Contains(p.Worn, c.Num):
		return ErrWearing
	case p.Cards[i].kind(p.Catalog).attack() && p.attacks() == 1:
		return ErrLastAttack
	}
	return nil
}

// Permanent removal returns the owned fragment exactly once. A temporary
// combat copy may have the same type but never owns another fragment.
func (p *Person) removeCard(i int) {
	card := p.Cards[i]
	p.Cards = slices.Delete(slices.Clone(p.Cards), i, i+1)
	if card.Fragment != "" {
		p.Fragments = append(slices.Clone(p.Fragments), card.Fragment)
	}
}

// forgetCard takes a card out of your deck. If it held a fragment, you get that back. Forgetting
// equipment takes its spares too.
func (v *delver) forgetCard(m passing) {
	i := v.ownCard(m.chose.Num)
	card := v.Cards[i]
	v.removeCard(i)
	v.Spares = slices.DeleteFunc(slices.Clone(v.Spares), func(id CardID) bool { return id == card.ID })
	v.emit(cardEvent(v.Catalog, CardForgotten, card))
}

func canCopy(_ *Delve, p *Person, c purchase) error {
	return errorIf(!slices.Contains(p.OwnFragments(), c.Fragment), ErrNoFragment)
}

func (v *delver) copyFragment(m passing) { v.learn(m.chose.Fragment) }

func canHoldMore(_ *Delve, p *Person, _ purchase) error {
	return errorIf(p.Slots >= mostSlots, ErrMostSlots)
}

func (v *delver) gainSlots(n int) {
	v.Slots = min(mostSlots, v.Slots+n)
	v.emit(Event{Kind: SlotGained, Amount: v.Slots})
}

func (v *delver) gainImbueSlots(n int) {
	v.ImbueSlots += n
	v.emit(Event{Kind: ImbueSlotGained, Amount: v.ImbueSlots})
}

// sleep ends whatever lasts until you rest.
func (v *delver) sleep() {
	v.emit(Event{Kind: Rested})
	for _, id := range v.forget(atRest) {
		v.emit(Event{Kind: AuraEnded, Aura: id, Text: id.Kind(v.Catalog).Name})
	}
}

// shareOf is some percent of a number, and at least 1 if there's any of it.
func shareOf(percent, of int) int { return (percent*of + 99) / 100 }

func (v *delver) healPart(percent int) { v.recover(shareOf(percent, v.mostHealth())) }

// healLost gives back part of what this stair has cost you.
func (v *delver) healLost(percent int) {
	v.recover(shareOf(percent, max(0, v.Delve.SetOut-v.Health)))
}

// readOffers reads what a stop has for you.
func (in *interpreter) readOffers(d *definition) []Offer {
	var all []Offer
	for i, t := range d.records("offers", "offer") {
		t.need("name")
		t.id = d.id + "." + lua.LNumber(i+1).String()
		o := Offer{Name: t.text("name"), most: 1, limit: t.number("limit", 1), stock: t.text("stock")}
		if t.has("most") {
			o.most = t.number("most", 1)
		}
		in.readPrice(t, &o)
		o.does = in.readRowDeeds(t, t.get("does", lua.LTTable), "does")
		t.refuseRow("does", o.does, rowDeed.notForPlayer)
		t.refuseRow("does", o.does, func(r rowDeed) bool { return r.needs != "" && r.needs != o.Needs() }) // you only choose one thing
		o.readStock(t)
		t.finish()
		all = append(all, o)
	}
	return all
}

// readPrice reads a number, or a function that works one out.
func (in *interpreter) readPrice(d *definition, o *Offer) {
	if d.fields.RawGetString("price").Type() == lua.LTFunction {
		o.price = in.callback(d, "price")
		return
	}
	o.cost = d.number("price", 0)
}

func (o *Offer) readStock(d *definition) {
	d.reject((o.stock == "") == (o.does == nil), "an offer needs either does or stock")
	if o.stock == "" {
		return
	}
	d.reject(stocks[o.stock] == nil, "stock should be cards or items")
	o.count = d.number("count", 1)
	if o.stock == "items" {
		d.need("owned")
		o.owned, o.Swap = d.number("owned", 0), d.number("swap", 1)
	}
}

// check makes sure that a saved visit still matches what the stop offers.
func (v *Visit) check(cat *Catalog) error {
	if v == nil {
		return nil
	}
	broken := errors.New("this save has a broken stop")
	if !v.Stop.Known(cat) {
		return broken
	}
	if offers := v.Stop.kind(cat).Offers; slices.ContainsFunc(v.Wares, func(w Ware) bool { return !w.fits(cat, offers) }) {
		return broken
	}
	return nil
}

// fits is whether it's really one of these offers, with something to sell if it needs that.
func (w Ware) fits(cat *Catalog, offers []Offer) bool {
	if w.Offer < 0 || w.Offer >= len(offers) || w.Taken < 0 {
		return false
	}
	return (w.Card == "") == (offers[w.Offer].stock == "") && (w.Card == "" || w.Card.Known(cat))
}
