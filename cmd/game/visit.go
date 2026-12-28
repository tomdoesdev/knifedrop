package main

import (
	"fmt"
	"math"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// staying is whether there's still something for you to do where you are.
func (a *app) staying() bool {
	if v := a.view.Row.Visit; v != nil {
		return v.Left != 0
	}
	return a.offers(sim.OpenUp) != nil
}

// stop is somewhere on the map that has something for you.
func (a *app) stop(p pen) {
	a.hall(p)
	if v := a.view.Row.Visit; v != nil {
		a.visit(p, v)
	} else {
		a.closed(p)
	}
	a.gearButton(p)
	a.topBar(p)
}

func (a *app) leaveStop() { a.turn(func() { a.left = true }) }

// closed is a vault, which is up to you to open.
func (a *app) closed(p pen) {
	r := a.view.Row
	here := r.Map.Stops[r.Map.From]
	p.glow(1150, 480, 460, 430, hex("#ffcf7a"), .45)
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
func (a *app) visit(p pen, v *player.Visit) {
	a.stopAround(p, v.ID)
	a.standAt(p, visitorAt)
	p.notched(visitX-24, 84, visitWide+44, 972, 20, faint(ink, .9))
	p.fitted(bold, 54, visitX+8, 142, 700, lamp, left, v.Name)
	p.signs(sim.Signs{{Means: sim.SignLearning, N: a.view.Memories}}, visitX+visitWide-16, 142, 50, right, onDark)
	p.fitted(plain, 26, visitX+8, 194, visitWide-20, bone, left, sentence(v.Text))
	y := a.wares(p, v)
	a.deals(p, v, y)
	a.bigButton(p, "go", visitX+visitWide-190, 990, sim.SignStarting, "Move on", false, a.leaveStop)
}

func (a *app) stopAround(p pen, id sim.StopID) {
	if stopSign(id) == sim.SignCamping {
		flicker := 1 + a.dawdle(.06, 110)
		p.glow(240, 590, 500*flicker, 430*flicker, hex("#ffb445"), .6)
		p.picture(a.kit.picture("stops/camp"), -40, 424, 580, 280)
		return
	}
	p.glow(240, 480, 420, 400, hex("#ffcf7a"), .4)
	p.picture(a.kit.picture("stops/"+string(id)), -40, 160, 560, 532)
}

func priced(o player.Offer) sim.Signs { return sim.Signs{{Means: sim.SignLearning, N: o.Price}} }

// wares is the cards and equipment it sells. It says where the rest can go.
func (a *app) wares(p pen, v *player.Visit) float64 {
	const top, k = 226.0, .82
	var cards []player.Offer
	for _, o := range v.Offers {
		if o.Card != nil {
			cards = append(cards, o)
		}
	}
	if len(cards) == 0 {
		return top + 10
	}
	step := min(220, visitWide/float64(len(cards)))
	for i, o := range cards {
		a.ware(p, o, visitX+visitWide/2+(float64(i)-float64(len(cards)-1)/2)*step, top, k)
	}
	return top + cardHigh*k + 74
}

func (a *app) ware(p pen, o player.Offer, x, y, k float64) {
	c := *o.Card
	var do func()
	if o.Can {
		do = func() { a.do(sim.Command{Kind: sim.TakeOffer, Index: o.Index}) }
	}
	why := pick(o.Can, "Click to buy it", o.Why)
	a.gridCard(p.faded(pick(o.Can, 1, .5)), fmt.Sprintf("offer%d", o.Index), deckFace(c), x, y, k, 1, func() *tip { return describing(c.Name, c.Text, c.Words, c.Notes, c.Super, havingSome(c.Copies), why) }, do)
	beside := pick(o.CanSwap, 48., 0.)
	p.plaque(priced(o), x-beside, y+cardHigh*k+30, 32, ink, pick(o.Can, onDark, onlyIn(fog)))
	if o.CanSwap {
		a.smallButton(p, fmt.Sprintf("swap%d", o.Index), x+beside, y+cardHigh*k+30, "Swap", func() { a.opens("swap")(); a.offered = o.Index }, saying("Swap spares", fmt.Sprintf("Give %d spare copies of other equipment for this, instead of paying", o.Swap)))
	}
}

// deals is everything else you could do there, in two columns if there are a lot.
func (a *app) deals(p pen, v *player.Visit, y float64) {
	var deals []player.Offer
	for _, o := range v.Offers {
		if o.Card == nil {
			deals = append(deals, o)
		}
	}
	across := pick(len(deals) > 3, 2, 1)
	rows := math.Ceil(float64(len(deals)) / float64(across))
	w, h := (visitWide-16*float64(across-1))/float64(across), min(190, (925-y)/max(1, rows)-16)
	for i, o := range deals {
		a.deal(p, o, visitX+float64(i%across)*(w+16), y+float64(i/across)*(h+16), w, h)
	}
}

func (a *app) deal(p pen, o player.Offer, x, y, w, h float64) {
	id := fmt.Sprintf("offer%d", o.Index)
	q := p.faded(pick(o.Can, 1, .55))
	q.notched(x, y, w, h, 16, pick(o.Can && a.hot(id), lamp, hex("#3f3868")))
	q.notched(x+5, y+5, w-10, h-10, 13, dusk)
	room := w - 210
	if len(o.Signs) > 0 {
		q.fittedSigns(o.Signs[0], x+92, y+h/2, 50, 132, middle, onDark)
	}
	middleY := max(y+h/2-20, y+46) // so the name stays inside a short one
	q.fitted(bold, 35, x+178, middleY-22, pick(o.Price > 0, room-110, room), bone, left, o.Name)
	text := sentence(o.Text)
	if o.Why != "" {
		text = sentence(o.Why)
	}
	q.fittedParagraphLeft(23, x+178, middleY+2, room, y+h-middleY-14, pick(o.Can, pale, rose), text)
	if o.Price > 0 {
		p.plaque(priced(o), x+w-72, y+34, 32, ink, pick(o.Can, onDark, onlyIn(fog)))
	}
	z := zone{id: id, x: x, y: y, w: w, h: h, tip: saying(o.Name, sentence(o.Text), o.Why)}
	if o.Can {
		z.do = func() { a.accept(o) }
	}
	a.zone(z)
}

// accept takes an offer, or asks what it's for first.
func (a *app) accept(o player.Offer) {
	if o.Needs == "" {
		a.do(sim.Command{Kind: sim.TakeOffer, Index: o.Index})
		return
	}
	a.opens("choose")()
	a.offered, a.into, a.which = o.Index, 0, 0
}

// choosing is which of your cards or fragments an offer is for. Nothing happens until you confirm it.
func (a *app) choosing(p pen) {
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
	a.bigButton(p, "cancel", 240, 990, "no", "Cancel", false, a.back)
}

func (a *app) choosingCard(p pen, o player.Offer) {
	cards := make([]gridOne, len(o.Cards))
	for i, c := range o.Cards {
		cards[i] = gridOne{num: c.Num, card: c.Now, can: c.Can}
	}
	a.grid(p, gridBox{56, 190, 1380, 730}, cards)
	for _, c := range o.Cards {
		if c.Num == a.into {
			a.deciding(p, o, c)
			return
		}
	}
	p.write(plain, 30, 1660, 540, pale, middle, "Choose a card")
}

// deciding shows what the card would turn into, before you pay for it.
func (a *app) deciding(p pen, o player.Offer, c player.ForCard) {
	const x = 1660.0
	card := c.Now
	if c.After != nil {
		card = *c.After
	}
	p.fitted(bold, 36, x, 200, 400, lamp, middle, pick(c.After == nil, "You lose this card", "It turns into this"))
	a.gridCard(p, "after", deckFace(card), x, 240, 1.42, pick(c.After == nil, 0, 1), func() *tip { return describing(card.Name, card.Text, card.Words, card.Notes, card.Super) }, nil)
	words := o.Name
	if c.Price > 0 {
		words = fmt.Sprintf("Pay %d", c.Price)
	}
	a.confirming(p, x, c.Can, words, sim.Command{Kind: sim.TakeOffer, Index: o.Index, Num: c.Num})
}

func (a *app) confirming(p pen, x float64, can bool, words string, c sim.Command) {
	if !can {
		p.write(plain, 28, x, 860, rose, middle, "You don't have enough memories")
		return
	}
	a.bigButton(p, "confirm", x, 860, sim.SignLearning, words, true, func() {
		a.over = ""
		a.do(c)
	})
}

func (a *app) choosingFragment(p pen, o player.Offer) {
	for i, f := range o.Fragments {
		x, y := 78+float64(i%3)*600, 220+float64(i/3)*170
		a.shard(p, fmt.Sprintf("copy%d", i), f.Fragment, x, y, 570, a.which == i+1, func() { a.which = i + 1 })
	}
	if a.which < 1 || a.which > len(o.Fragments) {
		return
	}
	c := o.Fragments[a.which-1]
	a.confirming(p, 1500, c.Can, "Copy "+c.Name, sim.Command{Kind: sim.TakeOffer, Index: o.Index, Fragment: c.ID})
}

// swapping is choosing which spares to give for something on sale. Each copy is by itself.
func (a *app) swapping(p pen) {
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
	a.gridCard(p, "after", deckFace(card), 1660, 240, 1.42, 1, func() *tip {
		return describing(card.Name, card.Text, card.Words, card.Notes, card.Super, havingSome(card.Copies))
	}, nil)
	if len(give) == o.Swap {
		a.confirming(p, 1660, true, "Swap", sim.Command{Kind: sim.TakeOffer, Index: o.Index, Give: give})
	}
	a.bigButton(p, "cancel", 240, 990, "no", "Cancel", false, a.back)
}

// sparesToGive draws every spare, and returns the ones you've chosen.
func (a *app) sparesToGive(p pen, o player.Offer) (give []sim.CardID) {
	var all []player.DeckCard
	for _, c := range o.Spares {
		all = append(all, slices.Repeat([]player.DeckCard{c}, c.Count)...)
	}
	box := gridBox{56, 190, 1380, 730}
	across, k := gridFit(box, len(all))
	step := box.w / float64(across)
	for i, c := range all {
		x, y := box.x+step*(float64(i%across)+.5), box.y+float64(i/across)*(cardHigh*k+22)
		chosen := slices.Contains(a.giving, i)
		if chosen {
			give = append(give, c.ID)
			p.notched(x-cardWide*k/2-7, y-7, cardWide*k+14, cardHigh*k+14, 16, lamp)
		}
		var do func()
		if chosen || len(a.giving) < o.Swap {
			do = func() { a.giving = toggled(a.giving, i) }
		}
		a.gridCard(p.faded(pick(do != nil, 1, .4)), fmt.Sprintf("spare%d", i), deckFace(c), x, y, k, 1, func() *tip { return describing(c.Name, c.Text, c.Words, c.Notes, c.Super) }, do)
	}
	return give
}

func toggled(all []int, i int) []int {
	if at := slices.Index(all, i); at >= 0 {
		return slices.Delete(slices.Clone(all), at, at+1)
	}
	return append(slices.Clone(all), i)
}

// havingSome is how many copies you have of some equipment, or nothing for any other card.
func havingSome(c *player.Copies) string {
	if c == nil {
		return ""
	}
	return c.Describe()
}
