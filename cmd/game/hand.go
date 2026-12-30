package main

import (
	"fmt"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// sprite is one card in your hand, wherever it's got to. x and y are the middle of its bottom
// edge.
type sprite struct {
	card          *player.Card
	face          face
	x, y, turn, k float64
}

func (s *sprite) toward(x, y, turn, k, dt float64) {
	by := min(1, dt/75)
	s.x += (x - s.x) * by
	s.y += (y - s.y) * by
	s.turn += (turn - s.turn) * by
	s.k += (k - s.k) * by
}

// send lets go of a card, so it flies off somewhere.
func (s *sprite) send(a *playfield, x, y, k float64) {
	a.fliers = append(a.fliers, flier{
		face: s.face, x: s.x, y: s.y - cardHigh*s.k/2, turn: s.turn, k: s.k, toX: x, toY: y, tk: k,
		since: a.now, takes: 430,
	})
	s.card = nil // an outgoing sprite must not be matched or sent again
}

// Playback can send a card from the current hand. Once combat ends,
// only the fliers live on, so a new fight deals from the draw pile.
func (a *playfield) activeHand() []*sprite {
	if fight, ok := a.scene.(*combatScene); ok {
		return fight.sprites
	}
	return nil
}

// Views replace the hand rather than editing its cards in place. Only
// rematch sprites after a new hand arrives or a card has flown away.
func (a *combatScene) sameHand() bool {
	if len(a.sprites) != len(a.view.Hand) {
		return false
	}
	for i, s := range a.sprites {
		if s.card != &a.view.Hand[i] {
			return false
		}
	}
	return true
}

func (s *sprite) matches(c player.Card) bool {
	return s.card != nil && s.card.ID == c.ID && s.card.Num == c.Num
}

// follow matches the cards on the screen to the ones in your hand. New ones come from the draw
// pile, and any that are gone fly to the discard pile.
func (a *combatScene) follow() {
	old := a.sprites
	a.sprites = make([]*sprite, len(a.view.Hand))
	for i, c := range a.view.Hand {
		at := slices.IndexFunc(old, func(s *sprite) bool { return s.matches(c) })
		if at < 0 {
			a.sprites[i] = &sprite{x: drawX, y: pilesY + 40 + a.spare(), turn: 24, k: .15}
		} else {
			a.sprites[i] = old[at]
			old = slices.Delete(old, at, at+1)
		}
		a.sprites[i].card, a.sprites[i].face = &a.view.Hand[i], handFace(c)
	}
	for _, s := range old {
		if s.card != nil {
			s.send(a.playfield, discX, pilesY+a.spare(), .1)
		}
	}
}

// hand is your cards, in a row.
func (a *combatScene) hand(p pen) {
	// Hit zones stay in hand order. Paint the single raised card last
	// so it covers its neighbours without sorting or allocating a draw list.
	up, at := -1, -1
	for i := range a.view.Hand {
		a.handZone(i)
		if a.pointed(i) {
			at = i
		}
		if a.raised(i) {
			up = i
			continue
		}
		a.handCard(p, i)
	}
	if at >= 0 {
		a.handTags(at)
	}
	if up >= 0 {
		a.handCard(p, up)
	}
}

// handTags lets you point at the keywords of the card you're looking at, and see all of it. While you're dragging it,
// they'd get in the way of whatever you drop it on.
func (a *combatScene) handTags(i int) {
	if a.ptr.dragging {
		return
	}
	x, y, _, k := a.placeOf(i)
	z := named(a.ptr.last, cardZone(i))
	z.clear = [2]float64{x - cardWide*k/2, x + cardWide*k/2}
	a.tagZones(*z, a.view.Hand[i].Keywords, x, y-cardHigh*k, k)
}

// raised is whether a card comes up out of the row. One that you can't use stays where it is.
func (a *combatScene) raised(i int) bool {
	return a.pointed(i) && (a.from == "hand" || !a.dull(i))
}

// pointed is whether you're looking at a card, or holding it. You can read any of them.
func (a *combatScene) pointed(i int) bool {
	return a.from == "hand" && a.which == i || (a.from == "" || a.from == "die") && a.over(i)
}

// over is whether you're pointing at a card, or at a die that's on it.
func (a *combatScene) over(i int) bool {
	return a.hot(cardZone(i)) || slices.ContainsFunc(a.seated[a.view.Hand[i].Num], func(num int) bool { return a.hot(dieZone(num)) })
}

func cardZone(i int) string { return fmt.Sprintf("card%d", i) }

// inRow is where a card goes when nothing's happening to it, and how far it is to the next.
func (a *combatScene) inRow(i int) (x, y, turn, k, gap float64) {
	const size, most = .88, 204.0 // most is how far apart they are when there's room
	n := float64(len(a.view.Hand))
	first, last := a.panelEnd()+20+cardWide*size/2, 1546-cardWide*size/2
	gap = min(most, (last-first)/max(1, n-1))
	return (first+last)/2 + (float64(i)-(n-1)/2)*gap, 1064 + a.spare(), 0, size, gap
}

// handZone lists where a card can be pressed. That doesn't move when the card does, or it'd
// flicker.
func (a *combatScene) handZone(i int) {
	x, y, _, k, gap := a.inRow(i)
	top := y - cardHigh*k
	a.zone(zone{id: cardZone(i), x: x - max(gap, 60)/2, y: top, w: max(gap, 60), h: high + a.spare() - top, do: func() { a.choose("hand", i) }, lift: func() { a.pickUp("hand", i) }, drop: func() { a.droppedOn(i) }, tip: func() *tip { return a.aboutCard(a.view.Hand[i]) }})
}

// place moves a card towards where it should be.
func (a *combatScene) place(i int) {
	x, y, turn, k := a.placeOf(i)
	a.sprites[i].toward(x, y, turn, k, a.dt)
}

func (a *combatScene) placeOf(i int) (x, y, turn, k float64) {
	x, y, turn, k, _ = a.inRow(i)
	switch {
	case slices.Contains(a.giving, a.view.Hand[i].Num):
		y += pick(a.redrawing(), 60.0, -70)
	case a.dragged(i):
		x, y, turn, k = a.in.x, a.in.y+170, 0, .95
	case a.raised(i) && a.from == "hand" && a.view.Hand[i].Targeted:
		k = .94 // no higher, or it'd cover someone's health
	case a.raised(i):
		y, k = 1074+a.spare(), 1.06
	case a.aimingCard():
		y += 40
	case a.shimmers(i):
		y -= 20
	}
	return x, y, turn, k
}

// aimingCard is whether you're aiming something. The cards you aren't holding get out of the way.
func (a *combatScene) aimingCard() bool {
	c := a.held()
	return c != nil && c.Targeted && len(c.Targets) > 0
}

// dragged is whether a card's following the mouse. One that needs aiming stays where it is.
func (a *combatScene) dragged(i int) bool {
	return a.ptr.dragging && a.from == "hand" && a.which == i && !a.view.Hand[i].Targeted
}

func (a *combatScene) handCard(p pen, i int) {
	now, front := a.paid(i)
	c, s := *now, a.sprites[i]
	t := a.handTarget(i)
	c = c.Aimed(t)
	shown := front.preview(t, a.pointed(i))
	if t != nil {
		shown.Cost, shown.Dice = handFace(c).Cost, c.Dice
	}
	q := p.to(s.x, s.y).turned(s.turn).sized(s.k).to(0, -cardHigh)
	q.faded(.4).to(0, 10).silhouette(s.face, 0, ink)
	switch {
	case a.from == "hand" && a.which == i:
		q.silhouette(s.face, 10, lamp)
	case a.takesDie(c):
		q.silhouette(s.face, pick(a.over(i), 10.0, 6), lamp)
	case a.shimmers(i):
		a.shimmer(q, s.face)
	case c.BonusCard:
		q.silhouette(s.face, 6, faint(q.kit.colour(sim.SignBonusCard, onDark), .8))
	}
	lit := q
	switch {
	case a.dull(i):
		lit = q.shaded(1 - drainedLight)
		q.drained(shown)
	case a.aimingCard() && !a.raised(i):
		lit = q.shaded(.5)
		lit.card(shown)
	default:
		q.card(shown)
	}
	if a.pointed(i) {
		lit.to(-cardWide/2, 0).tags(shown, a.ptr.tag)
	}
	a.diceOn(p, lit, i)
	q.targetLoss(t, len(shown.Tags) > 0)
	a.warnings(q, i, c)
}

// preview keeps the divider visible in a resting hand. Only the selected
// copy gets the target ring and the target's adjusted damage.
func (f face) preview(t *player.Target, raised bool) face {
	if !raised {
		f.Calls = false
		if len(f.Critical) == 0 {
			f.Range = nil
		}
	}
	if t == nil {
		return f
	}
	if len(f.Critical) > 0 {
		f.Aim = int(t.At) + 1
	}
	if len(t.Critical) > 0 {
		f.Critical = t.Critical
	}
	if len(t.Words) > 0 {
		f.Words = t.Words
	}
	return f
}

// targetLoss includes reactions, armor and the enemy's remaining health.
func (q pen) targetLoss(t *player.Target, tagged bool) {
	if t != nil && t.Loses > 0 {
		q = q.to(0, pick(tagged, -32.0, 0)) // so you can still see its keywords
		q.notched(-78, 108, 156, 34, 8, ink)
		q.write(label, 21, 0, 125, bone, middle, fmt.Sprintf("Loses %d health", t.Loses))
	}
}

// handTarget follows both the mouse and the keyboard selection, just like
// the enemy health preview. Never change another copy in the player's hand.
func (a *combatScene) handTarget(i int) *player.Target {
	if a.from != "hand" || a.which != i {
		return nil
	}
	return a.selectedTarget()
}

// warnings is anything you should know before you play a card.
func (a *combatScene) warnings(q pen, i int, c player.Card) {
	if slices.Contains(a.giving, a.view.Hand[i].Num) {
		q.symbol(sim.SignNo, 0, 150, 130, ink)
		q.symbol(sim.SignNo, 0, 150, 118, red)
	}
	if (c.Overexerts || c.RepeatSource != "") && c.Playable {
		q.notched(-65, -16, 130, 32, 7, pick(c.Overexerts, blood, ink))
		q.write(label, 19, 0, 0, pick(c.Overexerts, cream, q.kit.colour(sim.SignBonusCard, onDark)), middle, pick(c.Overexerts, pick(c.Item, "Overexert", "Overexert: twice"), "Happens twice"))
	}
	if c.Deadly() {
		q.symbol(sim.SignDying, 76, 26, 46, red)
	}
}

func (a *combatScene) dull(i int) bool {
	c := a.view.Hand[i]
	if a.redrawing() {
		return c.BonusCard
	}
	if h := a.held(); h != nil && h.Clears && a.which != i {
		return !c.Spare
	}
	if a.from == "die" {
		return !a.takesDie(c)
	}
	return !c.Playable && !c.Clears && !a.chargeable(c)
}

func (a *combatScene) aboutCard(c player.Card) *tip {
	t := describing(c.Name, c.Text, c.Words, c.Notes, c.Super)
	t.line(a.usesDice() && !c.Item && !c.Negative, costInDice(c.Dice), sim.Sign{Means: sim.SignImbuing})
	// Explain the shimmer before listing the costs of playing the card.
	t.line(c.Timely && c.Ready, "You have what it asks for", sim.Sign{Means: sim.SignHoldingOn})
	t.line(c.Timely && c.Continues, "It's next in your chain", sim.Sign{Means: sim.SignChaining})
	t.line(c.Timely && !c.Overexerts && !c.Continues && c.Steadies(), "You could dodge again", sim.Sign{Means: sim.SignDodged})
	t.line(c.Overexerts, pick(c.Item, "This overexerts you. You equip it, get a Strain, and your turn ends", "This overexerts you. The card happens twice, you get a Strain, and your turn ends"), sim.Sign{Means: sim.SignOverexerts})
	if next := afterCard(c); c.Overexerts && next != nil {
		t.line(true, haveLeft(*next), sim.Sign{Means: sim.SignBreathing})
	}
	t.line(c.RepeatSource != "", "This attack happens twice because of "+c.RepeatSource)
	t.line(c.Bonus > 0 && len(c.Words) == 0, "Extra damage it would do now", sim.Sign{Means: sim.SignDamaging, N: c.Bonus, Plus: true})
	t.line(c.Then.Loses > 0, "Health you would lose, because this ends your turn", sim.Sign{Means: sim.SignHurting, N: c.Then.Loses})
	t.line(c.Loud, "This is loud, so it adds threat", sim.Sign{Means: "loud"})
	return t
}

// shimmers is whether a card stands out because now's the moment for it. None do while you're
// choosing what to give up.
func (a *combatScene) shimmers(i int) bool {
	return a.view.Hand[i].Timely && !a.dull(i) && len(a.giving) == 0 && !a.redrawing()
}

// costNow is what the card you're holding or pointing at would take.
func (a *combatScene) costNow() int {
	c := a.considering()
	if c == nil || c.Quick || c.Negative && !c.Playable {
		return 0
	}
	return c.Aimed(a.selectedTarget()).Cost
}

func (a *combatScene) considering() *player.Card {
	if c := a.held(); c != nil {
		return c
	}
	for i := range a.view.Hand {
		if a.over(i) {
			c, _ := a.paid(i)
			return c.Inspect()
		}
	}
	return nil
}

func (a *combatScene) piles(p pen) {
	v := a.view
	for _, each := range []struct {
		id, means string
		x         float64
		cards     []string
	}{{"Draw pile", sim.SignDrawing, drawX, v.Draw}, {"Discard pile", sim.SignDiscarding, discX, v.Discard}} {
		p.symbol(each.means, each.x-20, pilesY-14, 28, bone)
		p.write(bold, 24, each.x, pilesY-14, bone, left, fmt.Sprint(len(each.cards)))
		a.zone(zone{id: each.id, x: each.x - 40, y: pilesY - 40, w: 84, h: 50, tip: saying(each.id, countUp(each.cards))})
	}
}

// countUp turns a pile into "2 Jab, Pocket Sand".
func countUp(names []string) string {
	count, order := map[string]int{}, []string{}
	for _, n := range names {
		if count[n] == 0 {
			order = append(order, n)
		}
		count[n]++
	}
	text := ""
	for i, n := range order {
		text += pick(i > 0, ", ", "") + pick(count[n] > 1, fmt.Sprintf("%d ", count[n]), "") + n
	}
	return pick(text == "", "Nothing", text)
}

// waysToPlay is what you can choose to do with the card you're holding.
func (a *combatScene) waysToPlay(p pen) {
	c := a.held()
	if c == nil || a.way != nil {
		return
	}
	x := 640.0
	for i, w := range c.Ways {
		x += a.option(p, x, fmt.Sprintf("way%d", i), sentence(w.Text), w.Works, func() { a.choosesWay(w) }, saying(c.Name, w.Text)) + 24
	}
	if canPlayOrClear(c) {
		x += a.option(p, x, "play", "Play", true, func() { a.use(0, "", nil) }, saying(c.Name, c.Text)) + 24
	}
	if c.Clears {
		x += a.option(p, x, "clear", fmt.Sprintf("Clear (%d selected)", len(a.giving)), len(a.giving) > 0, a.clearIt, saying("Clear this card", "Choose the cards to discard, then press this")) + 24
	}
	if c.Absorbs > 0 {
		a.option(p, x, "absorb", fmt.Sprintf("Recover %d exertion", c.Absorbs), true, func() { a.use(0, sim.Absorb, nil) }, saying(c.Name, fmt.Sprintf("Use this on yourself to recover %d exertion", c.Absorbs)))
	}
}

// swaps asks which cards you'd like to redraw. The fight stays in view, because who you're facing decides which cards
// you want.
func (a *combatScene) swaps(p pen) {
	if !a.redrawing() {
		return
	}
	const y, between, edge, words = 758.0, 24.0, 18.0, "Choose any cards to redraw"
	n := len(a.giving)
	button := pick(n == 0, "Not now", fmt.Sprintf("Redraw %d", n))
	how := pick(n == 0, "You keep your hand, and can still redraw later in this fight", "You draw the new cards first. Then the old ones go back into your draw pile")
	asks, does := p.kit.width(label, 26, words), p.kit.width(bold, 24, button)+36
	first, _, _, _, _ := a.inRow(0)
	last, _, _, _, _ := a.inRow(len(a.view.Hand) - 1)
	x := (first + last - asks - between - does) / 2
	p.notched(x-edge, y-29, asks+between+does+2*edge, 58, 10, ink)
	p.write(label, 26, x, y, bone, left, words)
	a.smallButton(p, "swap", x+asks+between+does/2, y, button, a.redraw, saying(button, how, "Or press Enter"))
}

// redrawButton is by your draw pile, because that's where the cards go. It stays there once you've used it, so you can
// see that you have.
func (a *combatScene) redrawButton(p pen) {
	const x, y, wide, tall = 1562.0, pilesY - 34, 142.0, 40.0
	if a.view.Over {
		return
	}
	can := a.view.CanRedraw
	back := pick(a.hot("redraw") && can || a.redrawing(), pale, lamp)
	if !can {
		back = ridge
	}
	on := pick(can, ink, fog)
	p.notched(x, y, wide, tall, 9, back)
	p.symbol(sim.SignSwapping, x+26, y+tall/2, 26, on)
	p.write(bold, 23, x+46, y+tall/2, on, left, "Redraw")
	when := []string{"You can do this once each fight, at any time on your turn", "Or press Q"}
	if !can {
		when = []string{"You've done this. You can again in your next fight"}
	}
	a.zone(zone{id: "redraw", x: x, y: y, w: wide, h: tall, do: pick(can, a.startRedraw, nil), tip: saying("Redraw", append([]string{"Swap any cards in your hand for new ones, for free"}, when...)...)})
}

// option is a labeled choice. It says how wide it was.
func (a *combatScene) option(p pen, x float64, id, words string, works bool, do func(), t func() *tip) float64 {
	const y, tall = 560.0, 92.0
	w := a.kit.width(label, 28, words) + 76
	c, on := pick(a.hot(id), pale, lamp), ink
	if !works {
		c, on = stone, fog
	}
	p.arrowed(x-5, y-5, w+10, tall+10, 21, ink)
	p.arrowed(x, y, w, tall, 20, c)
	p.write(label, 28, x+w/2, y+tall/2, on, middle, words)
	a.zone(zone{id: id, x: x, y: y, w: w, h: tall, tip: t, do: pick(works, do, nil)})
	return w
}

// searching is choosing cards from your draw pile.
func (a *combatScene) searching(p pen) {
	if a.way == nil {
		return
	}
	a.cover()
	a.veil(p, faint(ink, .82))
	a.everywhere("away", a.letGo)
	p.plaque(sim.Signs{{Means: sim.SignFinding, N: a.way.Finds - len(a.found)}}, wide/2, 110, 60, stone, onDark)
	// Keep a readable three-row grid. The global indices remain stable
	// across pages and multiple selections of the same card.
	start := a.findPage * findPageSize
	end := min(len(a.view.Search), start+findPageSize)
	if start > 0 {
		a.smallButton(p, "previousFind", wide/2-270, 110, "Previous", func() { a.turnFind(-1) }, nil)
	}
	if end < len(a.view.Search) {
		a.smallButton(p, "nextFind", wide/2+270, 110, "Next", func() { a.turnFind(1) }, nil)
	}
	for i := start; i < end; i++ {
		c := a.view.Search[i]
		taken := 0
		for _, num := range a.found {
			taken += pick(slices.Contains(c.Numbers, num), 1, 0)
		}
		id := fmt.Sprintf("find%d", i)
		x, y := gridAt(i-start, end-start, 8, 230, 184, 296)
		a.gridCard(p, id, deckFace(c), x, y, .86, c.Count-taken, deckTip(c), pick(taken < c.Count, func() { a.finds(c.Numbers[taken]) }, nil))
	}
}
