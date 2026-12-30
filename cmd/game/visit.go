package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

type stopScene struct{ roomScene }

func (a *stopScene) tick() {
	a.walkIn(visitorAt)
}

// Reuse the visible controls so a sold or unaffordable offer cannot
// be bought by key. Enter always leaves, retaining the stock.
func (a *stopScene) keys() {
	if a.onEnter("go") || a.view.Row.Stacks == nil {
		return
	}
	if a.pressed(ebiten.KeyE) {
		a.press1("gear")
	} else if i := slices.IndexFunc(numberKeys, a.pressed); i >= 0 {
		a.press1(fmt.Sprintf("offer%d", i))
	}
}

// staying is whether there's still something for you to do at the stop you've reached.
func staying(view player.View) bool {
	if view.Row.Phase == sim.Visiting {
		return true
	}
	return view.Row.Phase == sim.Walking && view.Row.Visit != nil && view.Row.Visit.Left != 0
}

// draw keeps showing the stop while the next screen fades in, even though you've left it.
func (a *stopScene) draw(p pen) {
	a.hall(p)
	if v := a.view.Row.Visit; v != nil {
		a.visit(p, v)
	}
	a.gearButton(p)
	a.topBar(p)
}

func (a *stopScene) leaveStop() {
	if s := a.view.Row.Stacks; s != nil {
		a.do(*s.Leave)
		return
	}
	a.do(sim.Command{Kind: sim.WalkOn})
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
	words, x := "Move on", visitX+visitWide-190
	if leave := a.offers(sim.LeaveStop); leave != nil {
		words, x = leave.Name, visitX+visitWide-238
		p.fitted(label, 23, visitX+12, 975+s, 550, pale, left, leave.Note)
		p.fitted(label, 22, visitX+12, 1011+s, 550, candle, left, "Number  Choose   ·   Enter  Leave")
	}
	a.bigButton(p, "go", x, 990+s, sim.SignStarting, words, false, a.leaveStop)
}

// visiting is where you are, and what you have to spend.
func (a *stopScene) visiting(p pen) {
	v := a.view.Row.Visit
	p.fitted(bold, 54, visitX+8, 142, 700, lamp, left, v.Name)
	p.signs(sim.Signs{{Means: sim.SignLearning, N: a.view.Memories}}, visitX+visitWide-16, 142, 50, right, onDark)
	if v.Threat > 0 {
		text := fmt.Sprintf("+%d threat when you choose", v.Threat)
		if v.Merchant {
			text = fmt.Sprintf("+%d threat on your first purchase or trade", v.Threat)
		}
		if v.Warning != "" {
			text += "   ·   " + v.Warning
		}
		p.symbol(sim.SignThreat, visitX+27, 194, 30, stackPurple)
		p.fitted(label, 27, visitX+56, 194, visitWide-80, stackPurple, left, text)
	} else if len(v.Offers) != 1 { // or it would only say what the offer does
		p.fitted(plain, 26, visitX+8, 194, visitWide-20, bone, left, sentence(v.Text))
	}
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
	a.offerKey(p, o, x+73, y+21)
	if o.Sold {
		p.notched(x-76, y+cardHigh*k/2-26, 152, 52, 10, ink)
		p.write(bold, 28, x, y+cardHigh*k/2, candle, middle, "Sold")
		return
	}
	beside := pick(o.CanSwap, 48., 0.)
	p.plaque(priced(o), x-beside, y+cardHigh*k+30, 32, ink, pick(o.Can, onDark, onlyIn(fog)))
	if note := a.offerThreat(o); note != "" {
		p.fitted(label, 20, x, y+cardHigh*k+59, 197, stackPurple, middle, note)
	}
	if o.CanSwap {
		a.smallButton(p, fmt.Sprintf("swap%d", o.Index), x+beside, y+cardHigh*k+30, "Swap", func() { a.push(&swapPanel{cardPanel: cardPanel{runUI: a.runUI, offered: o.Index}}) }, saying("Swap spares", fmt.Sprintf("Give %d spare copies of other equipment for this, instead of paying", o.Swap)))
	}
}

// An offer keeps its key when the others sell out or the shop reopens.
func (a *stopScene) offerKey(p pen, o player.Offer, x, y float64) {
	if a.view.Row.Stacks != nil && o.Index < len(numberKeys) {
		p.notched(x-16, y-16, 32, 32, 5, ink)
		p.write(label, 22, x, y, pale, middle, fmt.Sprint(o.Index+1))
	}
}

// Identical costs share the visit heading. A custom stop can instead
// charge different amounts, even when only one choice summons the Keeper.
func (a *stopScene) offerThreat(o player.Offer) string {
	if a.view.Row.Visit.Threat != 0 || o.Threat == 0 {
		return ""
	}
	if o.Warning != "" {
		return fmt.Sprintf("+%d threat · Keeper", o.Threat)
	}
	return fmt.Sprintf("+%d threat", o.Threat)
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
	if note := a.offerThreat(o); note != "" {
		text = note + ". " + text
	}
	q.fittedParagraphLeft(23, x+178, middleY+2, room, y+h-middleY-14, pick(o.Can, pale, rose), text)
	a.offerKey(q, o, x+24, y+24)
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
	switch o.Needs {
	case "fragment":
		a.choosingFragment(p, o)
	case "die":
		a.choosingDie(p, o)
	default:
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

// dawdle is how much something bobs about, for whatever's asking you to look at it.
func (a *ui) dawdle(by, pace float64) float64 {
	if a.prefs.Still {
		return 0
	}
	return by * math.Sin(a.now/pace)
}
