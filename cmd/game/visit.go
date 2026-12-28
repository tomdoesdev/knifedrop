package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

type stopScene struct{ roomScene }

func (a *stopScene) tick() {
	a.walkIn(pick(a.view.Row.Visit != nil, visitorAt, stopAt))
}

// staying is whether there's still something for you to do where you are.
func staying(view player.View) bool {
	if v := view.Row.Visit; v != nil {
		return v.Left != 0
	}
	return offered(view, sim.OpenUp) != nil
}

// stop is somewhere on the map that has something for you.
func (a *stopScene) draw(p pen) {
	a.hall(p)
	if v := a.view.Row.Visit; v != nil {
		a.visit(p, v)
	} else {
		a.closed(p)
	}
	a.gearButton(p)
	a.topBar(p)
}

func (a *stopScene) leaveStop() { a.turn(func() { a.showScene(&mapScene{a.runUI}) }) }

// closed is a vault, which is up to you to open.
func (a *stopScene) closed(p pen) {
	r := a.view.Row
	here := r.Map.Stops[r.Map.From]
	p.glow(1150, 480, 460, 430, candle, .45)
	p.picture(a.kit.picture("stops/"+string(here.ID)), 850, 140, 600, 570)
	a.standAt(p, stopAt)
	x := 650.0
	if do := a.offers(sim.OpenUp); do != nil {
		line := sim.Signs{{Means: sim.SignHoldingOn}, {Means: sim.SignThen}}
		if len(here.Signs) > 0 {
			line = append(line, here.Signs[0]...)
		}
		x += 40 + a.offer(p, x, "do", line, true, func() { a.do(do.Command) }, saying(do.Name, do.Note))
	}
	a.offer(p, x, "go", sim.Signs{{Means: sim.SignStarting}}, false, a.leaveStop, saying("Move on"))
}

// Where everything that a stop offers you goes.
const visitX, visitWide = 800.0, 1080.0

// visit is a stop that offers you things, such as a camp or a merchant.
func (a *stopScene) visit(p pen, v *player.Visit) {
	a.stopAround(p, v.ID)
	a.standAt(p, visitorAt)
	s := a.spare()
	p.notched(visitX-24, 84-s, visitWide+44, 972+2*s, 20, faint(ink, .9))
	a.atTop(p, a.visiting)
	var cards, deals []player.Offer
	for _, o := range v.Offers {
		if o.Card != nil {
			cards = append(cards, o)
		} else {
			deals = append(deals, o)
		}
	}
	a.deals(p, deals, a.wares(p, cards))
	a.bigButton(p, "go", visitX+visitWide-190, 990+s, sim.SignStarting, "Move on", false, a.leaveStop)
}

// visiting is where you are, and what you have to spend.
func (a *stopScene) visiting(p pen) {
	v := a.view.Row.Visit
	p.fitted(bold, 54, visitX+8, 142, 700, lamp, left, v.Name)
	p.signs(sim.Signs{{Means: sim.SignLearning, N: a.view.Memories}}, visitX+visitWide-16, 142, 50, right, onDark)
	p.fitted(plain, 26, visitX+8, 194, visitWide-20, bone, left, sentence(v.Text))
}

func (a *stopScene) stopAround(p pen, id sim.StopID) {
	if stopSign(id) == sim.SignCamping {
		flicker := 1 + a.dawdle(.06, 110)
		p.glow(240, 590, 500*flicker, 430*flicker, lamp, .6)
		p.picture(a.kit.picture("stops/camp"), -40, 424, 580, 280)
		return
	}
	p.glow(240, 480, 420, 400, candle, .4)
	p.picture(a.kit.picture("stops/"+string(id)), -40, 160, 560, 532)
}

func priced(o player.Offer) sim.Signs { return sim.Signs{{Means: sim.SignLearning, N: o.Price}} }

// wares is the cards and equipment it sells. It says where the rest can go.
func (a *stopScene) wares(p pen, cards []player.Offer) float64 {
	const k = .82
	top := 226 - a.spare()
	if len(cards) == 0 {
		return top + 10
	}
	step := min(220, visitWide/float64(len(cards)))
	for i, o := range cards {
		a.ware(p, o, visitX+visitWide/2+(float64(i)-float64(len(cards)-1)/2)*step, top, k)
	}
	return top + cardHigh*k + 74
}

func (a *stopScene) ware(p pen, o player.Offer, x, y, k float64) {
	c := *o.Card
	do := pick(o.Can, func() { a.do(sim.Command{Kind: sim.TakeOffer, Offer: o.Index}) }, nil)
	why := pick(o.Can, "Click to buy it", o.Why)
	a.gridCard(p.faded(pick(o.Can, 1, .5)), fmt.Sprintf("offer%d", o.Index), deckFace(c), x, y, k, 1, deckTip(c, c.Copies.Describe(), why), do)
	beside := pick(o.CanSwap, 48., 0.)
	p.plaque(priced(o), x-beside, y+cardHigh*k+30, 32, ink, pick(o.Can, onDark, onlyIn(fog)))
	if o.CanSwap {
		a.smallButton(p, fmt.Sprintf("swap%d", o.Index), x+beside, y+cardHigh*k+30, "Swap", func() { a.push(&swapPanel{cardPanel: cardPanel{runUI: a.runUI, offered: o.Index}}) }, saying("Swap spares", fmt.Sprintf("Give %d spare copies of other equipment for this, instead of paying", o.Swap)))
	}
}

// deals is everything else you could do there, in two columns if there are a lot.
func (a *stopScene) deals(p pen, deals []player.Offer, y float64) {
	across := pick(len(deals) > 3, 2, 1)
	rows := math.Ceil(float64(len(deals)) / float64(across))
	w, h := (visitWide-16*float64(across-1))/float64(across), min(190, (925+a.spare()-y)/max(1, rows)-16)
	for i, o := range deals {
		a.deal(p, o, visitX+float64(i%across)*(w+16), y+float64(i/across)*(h+16), w, h)
	}
}

func (a *stopScene) deal(p pen, o player.Offer, x, y, w, h float64) {
	id := fmt.Sprintf("offer%d", o.Index)
	q := p.faded(pick(o.Can, 1, .55))
	q.notched(x, y, w, h, 16, pick(o.Can && a.hot(id), lamp, ridge))
	q.notched(x+5, y+5, w-10, h-10, 13, dusk)
	room := w - 210
	if len(o.Signs) > 0 {
		q.fittedSigns(o.Signs[0], x+92, y+h/2, 50, 132, middle, onDark)
	}
	middleY := max(y+h/2-20, y+46) // so the name stays inside a short one
	q.fitted(bold, 35, x+178, middleY-22, pick(o.Price > 0, room-110, room), bone, left, o.Name)
	text := sentence(cmp.Or(o.Why, o.Text))
	q.fittedParagraphLeft(23, x+178, middleY+2, room, y+h-middleY-14, pick(o.Can, pale, rose), text)
	if o.Price > 0 {
		p.plaque(priced(o), x+w-72, y+34, 32, ink, pick(o.Can, onDark, onlyIn(fog)))
	}
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, tip: saying(o.Name, sentence(o.Text), o.Why), do: pick(o.Can, func() { a.accept(o) }, nil)})
}

// accept takes an offer, or asks what it's for first.
func (a *stopScene) accept(o player.Offer) {
	if o.Needs == "" {
		a.do(sim.Command{Kind: sim.TakeOffer, Offer: o.Index})
		return
	}
	a.push(&offerPanel{cardPanel{runUI: a.runUI, offered: o.Index}})
}

// A merchant offer previews the selected card or fragment before charging for it.
type offerPanel struct{ cardPanel }

func (a *offerPanel) draw(p pen) {
	v := a.view.Row.Visit
	if v == nil || a.offered >= len(v.Offers) {
		return
	}
	o := v.Offers[a.offered]
	a.dusk(p, 1590, 440)
	p.fitted(bold, 52, 78, 78, 1000, bone, left, o.Name)
	p.fitted(plain, 27, 80, 138, 1300, pale, left, sentence(o.Text))
	p.signs(sim.Signs{{Means: sim.SignLearning, N: a.view.Memories}}, 1840, 78, 46, right, onDark)
	if o.Needs == "fragment" {
		a.choosingFragment(p, o)
	} else {
		a.choosingCard(p, o)
	}
	a.bigButton(p, "cancel", 240, 990, "no", "Cancel", false, a.pop)
}

var visitGrid = gridBox{56, 190, 1380, 730}

func (a *cardPanel) choosingCard(p pen, o player.Offer) {
	a.grid(p, visitGrid, o.Cards, false)
	if c := first(o.Cards, func(c player.ForCard) bool { return c.Num == a.into }); c != nil {
		a.deciding(p, o, *c)
		return
	}
	p.write(plain, 30, 1660, 540, pale, middle, "Choose a card")
}

// deciding shows what the card would turn into, before you pay for it.
func (a *cardPanel) deciding(p pen, o player.Offer, c player.ForCard) {
	const x = 1660.0
	card := c.Now
	if c.After != nil {
		card = *c.After
	}
	p.fitted(bold, 36, x, 200, 400, lamp, middle, pick(c.After == nil, "You lose this card", "It turns into this"))
	a.gridCard(p, "after", deckFace(card), x, 240, 1.42, pick(c.After == nil, 0, 1), deckTip(card), nil)
	words := o.Name
	if c.Price > 0 {
		words = fmt.Sprintf("Pay %d", c.Price)
	}
	a.confirming(p, x, c.Can, words, sim.Command{Kind: sim.TakeOffer, Offer: o.Index, Num: c.Num})
}

func (a *cardPanel) confirming(p pen, x float64, can bool, words string, c sim.Command) {
	if !can {
		p.write(plain, 28, x, 860, rose, middle, "You don't have enough memories")
		return
	}
	a.bigButton(p, "confirm", x, 860, sim.SignLearning, words, true, func() {
		a.pop()
		a.do(c)
	})
}

func (a *cardPanel) choosingFragment(p pen, o player.Offer) {
	for i, f := range o.Fragments {
		x, y := 78+float64(i%3)*600, 220+float64(i/3)*170
		a.shard(p, fmt.Sprintf("copy%d", i), f.Fragment, x, y, 570, a.which == i+1, func() { a.which = i + 1 })
	}
	if a.which < 1 || a.which > len(o.Fragments) {
		return
	}
	c := o.Fragments[a.which-1]
	a.confirming(p, 1500, c.Can, "Copy "+c.Name, sim.Command{Kind: sim.TakeOffer, Offer: o.Index, Fragment: c.ID})
}

// A trade selects individual spare copies, including duplicates.
type swapPanel struct {
	cardPanel
	giving []int
}

func (a *swapPanel) selected() bool  { return len(a.giving) > 0 }
func (a *swapPanel) clearSelection() { a.giving = nil }

func (a *swapPanel) draw(p pen) {
	v := a.view.Row.Visit
	if v == nil || a.offered >= len(v.Offers) || v.Offers[a.offered].Card == nil {
		return
	}
	o := v.Offers[a.offered]
	a.dusk(p, 1590, 440)
	p.fitted(bold, 52, 78, 78, 1000, bone, left, "Swap spare copies")
	p.fitted(plain, 27, 80, 138, 1300, pale, left, fmt.Sprintf("Choose %d to give. You keep the equipment in your deck.", o.Swap))
	give := a.sparesToGive(p, o)
	card := *o.Card
	p.fitted(bold, 36, 1660, 200, 400, lamp, middle, "You get this")
	a.gridCard(p, "after", deckFace(card), 1660, 240, 1.42, 1, deckTip(card, card.Copies.Describe()), nil)
	if len(give) == o.Swap {
		a.confirming(p, 1660, true, "Swap", sim.Command{Kind: sim.TakeOffer, Offer: o.Index, Give: give})
	}
	a.bigButton(p, "cancel", 240, 990, "no", "Cancel", false, a.pop)
}

// sparesToGive draws every spare, and returns the ones you've chosen.
func (a *swapPanel) sparesToGive(p pen, o player.Offer) (give []sim.CardID) {
	var all []player.DeckCard
	for _, c := range o.Spares {
		all = append(all, slices.Repeat([]player.DeckCard{c}, c.Count)...)
	}
	at := visitGrid.fit(len(all))
	for i, c := range all {
		chosen := slices.Contains(a.giving, i)
		x, y, k := at(p, i, chosen)
		if chosen {
			give = append(give, c.ID)
		}
		do := pick(chosen || len(a.giving) < o.Swap, func() { a.giving = toggled(a.giving, i) }, nil)
		a.gridCard(p.faded(pick(do != nil, 1, .4)), fmt.Sprintf("spare%d", i), deckFace(c), x, y, k, 1, deckTip(c), do)
	}
	return give
}

func toggled(all []int, i int) []int {
	if at := slices.Index(all, i); at >= 0 {
		return slices.Delete(slices.Clone(all), at, at+1)
	}
	return append(slices.Clone(all), i)
}
