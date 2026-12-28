package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// sprite is one card in your hand, wherever it's got to. x and y are the middle of its bottom
// edge.
type sprite struct {
	id            string
	face          face
	x, y, turn, k float64
	seen          bool
}

func (s *sprite) toward(x, y, turn, k, dt float64) {
	by := min(1, dt/75)
	s.x += (x - s.x) * by
	s.y += (y - s.y) * by
	s.turn += (turn - s.turn) * by
	s.k += (k - s.k) * by
}

// send lets go of a card, so it flies off somewhere.
func (s *sprite) send(a *app, x, y, k float64) {
	a.fliers = append(a.fliers, flier{
		face: s.face, x: s.x, y: s.y - cardHigh*s.k/2, turn: s.turn, k: s.k, toX: x, toY: y, tk: k,
		since: a.now, takes: 430,
	})
	s.seen = true // so it isn't sent again
	s.id = ""
}

func spriteID(c player.Card) string { return fmt.Sprintf("%s#%d", c.ID, c.Num) }

// follow matches the cards on the screen to the ones in your hand. New ones come from the draw
// pile, and any that are gone fly to the discard pile.
func (a *app) follow() {
	old := a.sprites
	a.sprites = make([]*sprite, len(a.view.Hand))
	for i, c := range a.view.Hand {
		at := slices.IndexFunc(old, func(s *sprite) bool { return s.id == spriteID(c) })
		if at < 0 {
			a.sprites[i] = &sprite{id: spriteID(c), x: drawX, y: pilesY + 40, turn: 24, k: .15}
		} else {
			a.sprites[i] = old[at]
			old = slices.Delete(old, at, at+1)
		}
		a.sprites[i].face = handFace(c)
	}
	for _, s := range old {
		if s.id != "" {
			s.send(a, discX, pilesY, .1)
		}
	}
}

// hand is your cards, in a fan.
func (a *app) hand(p pen) {
	order, up := []int{}, -1
	for i := range a.view.Hand {
		a.handZone(i)
		if a.raised(i) {
			up = i
			continue
		}
		order = append(order, i)
	}
	if up >= 0 {
		order = append(order, up)
		a.handTags(up)
	}
	for _, i := range order {
		a.handCard(p, i)
	}
}

// handTags lets you point at the keywords of the card you're looking at, and see all of it. While you're dragging it,
// they'd get in the way of whatever you drop it on.
func (a *app) handTags(i int) {
	if a.ptr.dragging {
		return
	}
	x, y, _, k := a.placeOf(i)
	z := named(a.ptr.zones, cardZone(i))
	z.clear = [2]float64{x - cardWide*k/2, x + cardWide*k/2}
	a.tagZones(*z, a.view.Hand[i].Keywords, x, y-cardHigh*k, k)
}

func (a *app) raised(i int) bool {
	return a.from == "hand" && a.which == i || a.from == "" && a.hot(cardZone(i))
}

func cardZone(i int) string { return fmt.Sprintf("card%d", i) }

// spread is how far apart cards are in your hand.
func spread(n int) float64 { return min(196, 1056/float64(max(1, n))) }

// inFan is where a card goes when nothing's happening to it, and how far it is to the next.
func (a *app) inFan(i int) (x, y, turn, k, gap float64) {
	n := len(a.view.Hand)
	o := float64(i) - float64(n-1)/2
	mid := min(1075, 1010+50*max(0, float64(n)-5)) // a big hand keeps clear of your pips
	// Keep the leftmost card (even when raised) clear of a full row of equipment.
	gap = spread(n)
	if n := len(a.view.Equipped); n > 3 {
		left, right := gearX(n-1, n)+gearStep(n)+126, 1510.
		mid = (left + right) / 2
		gap = min(gap, (right-left)/float64(max(1, n-1)))
	}
	return mid + o*gap, 1066 + o*o*2.5, o * 1.6, .82, gap
}

// handZone lists where a card can be pressed. That doesn't move when the card does, or it'd
// flicker.
func (a *app) handZone(i int) {
	x, y, _, k, gap := a.inFan(i)
	top := y - cardHigh*k
	a.zone(zone{id: cardZone(i), x: x - max(gap, 60)/2, y: top, w: max(gap, 60), h: high - top, do: func() { a.choose("hand", i) }, lift: func() { a.pickUp("hand", i) }, tip: func() *tip { return a.aboutCard(a.view.Hand[i]) }})
}

// place moves a card towards where it should be.
func (a *app) place(i int) {
	x, y, turn, k := a.placeOf(i)
	a.sprites[i].toward(x, y, turn, k, a.dt)
}

func (a *app) placeOf(i int) (x, y, turn, k float64) {
	x, y, turn, k, _ = a.inFan(i)
	switch {
	case slices.Contains(a.giving, i):
		y -= 70
	case a.dragged(i):
		x, y, turn, k = a.in.x, a.in.y+170, 0, .95
	case a.raised(i) && a.from == "hand" && a.view.Hand[i].Targeted:
		y, turn, k = 1104, 0, .98 // out of the way of whoever you're aiming at
	case a.raised(i):
		y, turn, k = 1074, 0, 1.12
	case a.shimmers(i):
		y -= 20
	}
	return x, y, turn, k
}

// dragged is whether a card's following the mouse. One that needs aiming stays where it is.
func (a *app) dragged(i int) bool {
	return a.ptr.dragging && a.from == "hand" && a.which == i && !a.view.Hand[i].Targeted
}

func (a *app) handCard(p pen, i int) {
	c, s := a.view.Hand[i], a.sprites[i]
	shown := s.face
	t := a.handTarget(i, c)
	shown = shown.preview(t, a.raised(i))
	q := p.to(s.x, s.y).turned(s.turn).sized(s.k).to(0, -cardHigh)
	q.faded(.4).to(0, 10).silhouette(s.face, 0, ink)
	switch {
	case a.from == "hand" && a.which == i:
		q.silhouette(s.face, 10, lamp)
	case a.shimmers(i):
		a.shimmer(q, s.face)
	case c.BonusCard:
		q.silhouette(s.face, 6, faint(q.kit.colour(sim.SignBonusCard, onDark), .8))
	}
	q.card(shown)
	if a.raised(i) {
		q.to(-cardWide/2, 0).tags(shown, a.ptr.tag)
	}
	if a.dull(i) {
		q.silhouette(s.face, 0, faint(ink, .5))
	}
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
	if t != nil && len(f.Critical) > 0 {
		f.Aim = int(t.At) + 1
	}
	if t != nil && len(t.Words) > 0 {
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
func (a *app) handTarget(i int, c player.Card) *player.Target {
	if a.from != "hand" || a.which != i || len(c.Targets) == 0 {
		return nil
	}
	if a.ptr.hot == "" && a.aiming < len(c.Targets) {
		return &c.Targets[a.aiming]
	}
	return a.targetAt(a.aimedAt())
}

// warnings is anything you should know before you play a card.
func (a *app) warnings(q pen, i int, c player.Card) {
	if slices.Contains(a.giving, i) {
		q.symbol(sim.SignNo, 0, 150, 130, ink)
		q.symbol(sim.SignNo, 0, 150, 118, red)
	}
	if (c.Overexerts || c.Repeats) && c.Playable {
		q.notched(-65, -16, 130, 32, 7, pick(c.Overexerts, blood, ink))
		q.write(label, 19, 0, 0, pick(c.Overexerts, cream, q.kit.colour(sim.SignBonusCard, onDark)), middle, pick(c.Overexerts, pick(c.Item, "Overexert", "Overexert: twice"), "Happens twice"))
	}
	if c.Deadly() {
		q.symbol(sim.SignDying, 76, 26, 46, red)
	}
}

func (a *app) dull(i int) bool {
	c := a.view.Hand[i]
	if h := a.held(); h != nil && h.Clears && a.which != i {
		return !c.Spare
	}
	return !c.Playable && !c.Clears
}

func (a *app) aboutCard(c player.Card) *tip {
	t := describing(c.Name, c.Text, c.Words, c.Notes, c.Super)
	t.rows = append(t.rows, whyNow(c)...)
	if c.Overexerts {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignOverexerts}}, text: pick(c.Item, "This overexerts you. You equip it, get a Strain, and your turn ends", "This overexerts you. The card happens twice, you get a Strain, and your turn ends")})
	}
	if c.Repeats {
		t.rows = append(t.rows, tipRow{text: "An attack missed you, so this attack happens twice"})
	}
	if c.Bonus > 0 && len(c.Words) == 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignDamaging, N: c.Bonus, Plus: true}}, text: "Extra damage it would do now"})
	}
	if c.Then.Loses > 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignHurting, N: c.Then.Loses}}, text: "Health you would lose, because this ends your turn"})
	}
	if c.Loud {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: "loud"}}, text: "This is loud, so it adds threat"})
	}
	return t
}

// shimmers is whether a card stands out because now's the moment for it. None do while you're
// choosing what to give up.
func (a *app) shimmers(i int) bool { return a.view.Hand[i].Timely && !a.dull(i) && len(a.giving) == 0 }

// whyNow is what makes a card shimmer, unless its own words say so already.
func whyNow(c player.Card) []tipRow {
	switch {
	case !c.Timely:
		return nil
	case c.Continues:
		return []tipRow{{signs: sim.Signs{{Means: sim.SignChaining}}, text: "It's next in your chain"}}
	case c.Steadies():
		return []tipRow{{signs: sim.Signs{{Means: sim.SignDodged}}, text: "You could dodge again"}}
	}
	return nil
}

// pips is your breath. Filled ones are spent, and striped ones come back next turn.
func (a *app) pips(p pen, y float64) {
	v := a.view
	usable := v.BarSize - v.Locked
	cost := a.costNow()
	left := 272 - float64(v.BarSize)*21
	for i := range v.BarSize {
		x := left + 21 + float64(i)*42
		p.diamond(x, y, 24, ink)
		p.diamond(x, y, 18, a.pip(i, usable, cost))
		switch {
		case i >= usable:
			p.symbol(sim.SignLocking, x, y, 19, fog)
		case i < v.Exertion && i >= v.NextBar && cost == 0:
			p.box(x-9, y-1, 18, 3, hex("#8a5a1c"))
			p.box(x-6, y+5, 12, 3, hex("#8a5a1c"))
			p.box(x-6, y-7, 12, 3, hex("#8a5a1c"))
		case i == usable-1 && i >= v.Exertion:
			p.symbol(sim.SignOverexerts, x, y, 19, hex("#ffe6e0"))
		}
	}
	a.zone(zone{id: "pips", x: left, y: y - 26, w: float64(v.BarSize) * 42, h: 52, tip: func() *tip { return a.aboutPips(usable) }})
}

func (a *app) aboutPips(usable int) *tip {
	v := a.view
	t := says("Your exertion")
	t.rows = append(t.rows,
		tipRow{signs: sim.Signs{{Means: sim.SignExerting, N: v.Exertion}}, text: fmt.Sprintf("Exertion you have used, out of %d", usable)},
		tipRow{signs: sim.Signs{{Means: sim.SignBreathing, N: max(0, v.Exertion-v.NextBar)}}, text: "Exertion you would recover if you ended your turn now"})
	if v.Footing.Fleet {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignDodged}}, text: v.Footing.Describe()})
	}
	if v.Locks > 0 {
		t.rows = append(t.rows, tipRow{signs: sim.Signs{{Means: sim.SignOverexerts}, {Means: sim.SignThen}, {Means: sim.SignLocking, N: v.Locks}}, text: "Exertion that locks if you overexert and don't defeat an enemy"})
	}
	return t
}

func (a *app) pip(i, usable, cost int) color.RGBA {
	v := a.view
	switch {
	case i >= usable:
		return hex("#2a2140")
	case i < v.Exertion:
		return hex("#ffb02e")
	case i < v.Exertion+cost:
		return hex("#fff1c9")
	case cost == 0 && i < v.Exertion+v.Dodges.Cost:
		return blue
	case i == usable-1:
		return red
	}
	return slate
}

// costNow is what the card you're holding or pointing at would take.
func (a *app) costNow() int {
	c := a.considering()
	if c == nil || c.Quick || c.Negative && !c.Playable {
		return 0
	}
	return c.Cost
}

func (a *app) considering() *player.Card {
	if c := a.held(); c != nil {
		return c
	}
	for i := range a.view.Hand {
		if a.hot(cardZone(i)) {
			return &a.view.Hand[i]
		}
	}
	return nil
}

// costs is what going too far would do to you.
func (a *app) costs(p pen) {
	c := a.considering()
	if c == nil || !c.Overexerts || !c.Playable {
		// Spare breath alone doesn't say whether you can still dodge.
		// Give the overexertion warning priority when both would fit here.
		if footing := a.view.Footing; footing.Fleet || footing.Flat {
			p.fitted(label, 23, 272, 881, 436, pale, middle, footing.Describe())
		}
		return
	}
	line := sim.Signs{{Means: pick(c.Item, sim.SignItems, sim.SignTwice)}, {Means: sim.SignThen}}
	if a.view.Locks > 0 {
		line = append(line, sim.Sign{Means: sim.SignLocking, N: a.view.Locks})
	}
	p.plaque(append(line, sim.Sign{Means: sim.SignBadCard}, sim.Sign{Means: sim.SignEnding}), 272, 876, 36, blood, onlyIn(cream))
}

// Your ability is first, so it stays where it is as you use things up.
const abilityX = 32.0

// gearStep is how far apart your equipment is. More than five pieces have to squeeze up.
func gearStep(n int) float64 { return min(96, 480/float64(max(1, n))) }

func gearX(i, n int) float64 { return abilityX + 108 + gearStep(n)*float64(i) }

func (p pen) slot(x, y, size float64, c color.RGBA) { p.notched(x, y, size, size, size*3/22, c) }

// gear is what you're carrying, and what you can do yourself.
func (a *app) gear(p pen) {
	v := a.view
	a.abilityButton(p, abilityX)
	if slices.ContainsFunc(v.Equipped, func(c player.Card) bool { return c.Quick }) {
		a.itemsLeft(p, gearX(0, len(v.Equipped))+18)
	}
	for i := range v.Equipped {
		a.item(p, i)
	}
}

// itemsLeft is whether you can still use an item this turn. It's over your equipment, because your
// ability doesn't count.
func (a *app) itemsLeft(p pen, x float64) {
	c := pick(a.view.UsedItem, slate, lamp)
	p.symbol(sim.SignQuickly, x, 936, 30, c)
	p.write(bold, 23, x+20, 936, c, left, times(pick(a.view.UsedItem, 0, 1)))
}

func (a *app) item(p pen, i int) {
	it, id := a.view.Equipped[i], fmt.Sprintf("gear%d", i)
	n := len(a.view.Equipped)
	x, size := gearX(i, n), gearStep(n)-8
	y := 1008 - size/2
	p.slot(x, y, size, faint(ink, .85))
	if a.from == "gear" && a.which == i || a.hot(id) && it.Playable {
		p.slot(x, y, size, slate)
	}
	p.worn(it, x, size)
	z := zone{id: id, x: x, y: y, w: size, h: size, tip: func() *tip { return describing(it.Name, it.Text, it.Words, it.Notes, it.Super) }}
	if it.Playable {
		z.do, z.lift = func() { a.choose("gear", i) }, func() { a.pickUp("gear", i) }
	}
	a.zone(z)
}

// worn is dimmed while you can't use it. If it's never something you use, it's always working.
func (p pen) worn(it player.Card, x, size float64) {
	x, k := x+size/2, size/88
	if !it.Quick {
		p.itemPicture(string(it.ID), x, 1008, 60*k)
		return
	}
	p.faded(pick(it.Playable, 1, .45)).itemPicture(string(it.ID), x, 1008, 60*k)
	p.tag(x+26*k, 1008+32*k, 19*k, bone, fmt.Sprint(it.Uses))
}

func (p pen) itemPicture(id string, x, y, size float64) {
	img := p.kit.picture("items/" + id)
	if img == nil {
		p.symbol(sim.SignItems, x, y, size, bone)
		return
	}
	s := size * 76 / 64
	p.picture(img, x-s/2, y-s/2, s, s)
}

func (a *app) abilityButton(p pen, x float64) {
	who, q := a.view.Adventurer, p
	if !a.view.CanAbility {
		q = p.faded(.35)
	}
	q.slot(x, 964, 88, pick(a.hot("ability") || a.from == "ability", pale, lamp))
	means := sim.SignResting
	if len(who.Signs) > 0 && len(who.Signs[0]) > 0 {
		means = who.Signs[0][len(who.Signs[0])-1].Means
	}
	q.symbol(means, x+44, 994, 38, ink)
	q.fitted(label, 18, x+44, 1031, 80, ink, middle, who.AbilityName)
	a.zone(zone{id: "ability", x: x, y: 964, w: 88, h: 88, do: a.ability, tip: a.aboutAbility})
}

func (a *app) aboutAbility() *tip {
	who := a.view.Adventurer
	return describing(who.AbilityName, who.Ability, who.Description, sim.Notes(who.Signs), fmt.Sprintf("Uses left this fight: %d. You can also use an item this turn.", a.view.AbilityLeft))
}

func (a *app) piles(p pen) {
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

// endButton ends your turn. What that would cost is over your head, and on your health bar.
func (a *app) endButton(p pen) {
	v := a.view
	lit := a.next == nil
	if v.Over {
		return
	}
	q := a.goButton(p, "end", lit, a.endTurn, saying("End your turn", pick(v.Loses > 0, fmt.Sprintf("You'd lose %d health", v.Loses), "You wouldn't lose any health"), "You discard the rest of your hand", "Or press E"))
	q.symbol(sim.SignEnding, 1770, 994, 48, ink)
}

// goButton is the big one in the corner that moves things along.
func (a *app) goButton(p pen, id string, lit bool, do func(), t func() *tip) pen {
	p.arrowed(1654, 942, 232, 104, 18, ink)
	c := slate
	if lit {
		c = pick(a.hot(id), pale, lamp)
	}
	p.arrowed(1660, 948, 220, 92, 17, c)
	z := zone{id: id, x: 1654, y: 942, w: 232, h: 104, tip: t}
	if lit {
		z.do = do
	}
	a.zone(z)
	return p
}

// waysToPlay is what you can choose to do with the card you're holding.
func (a *app) waysToPlay(p pen) {
	c := a.held()
	if c == nil || a.way != nil {
		return
	}
	x := 640.0
	for i, w := range c.Ways {
		x += a.option(p, x, fmt.Sprintf("way%d", i), sentence(w.Text), w.Works, func() { a.choosesWay(w) }, saying(c.Name, w.Text)) + 24
	}
	if c.Clears {
		x += a.option(p, x, "clear", fmt.Sprintf("Clear (%d selected)", len(a.giving)), len(a.giving) > 0, a.clearIt, saying("Clear this card", "Choose the cards to discard, then press this")) + 24
	}
	if c.Absorbs > 0 {
		a.option(p, x, "absorb", fmt.Sprintf("Recover %d exertion", c.Absorbs), true, func() { a.use(0, sim.Absorb, nil) }, saying(c.Name, fmt.Sprintf("Use this on yourself to recover %d exertion", c.Absorbs)))
	}
}

// option is a labeled choice. It says how wide it was.
func (a *app) option(p pen, x float64, id, words string, works bool, do func(), t func() *tip) float64 {
	const y, tall = 640.0, 92.0
	w := a.kit.width(label, 28, words) + 76
	c, on := pick(a.hot(id), pale, lamp), ink
	if !works {
		c, on = stone, fog
	}
	p.arrowed(x-5, y-5, w+10, tall+10, 21, ink)
	p.arrowed(x, y, w, tall, 20, c)
	p.write(label, 28, x+w/2, y+tall/2, on, middle, words)
	z := zone{id: id, x: x, y: y, w: w, h: tall, tip: t}
	if works {
		z.do = do
	}
	a.zone(z)
	return w
}

// searching is choosing cards from your draw pile.
func (a *app) searching(p pen) {
	if a.way == nil {
		return
	}
	a.cover()
	p.box(0, 0, wide, high, faint(ink, .82))
	a.zone(zone{id: "away", w: wide, h: high, do: a.letGo})
	p.plaque(sim.Signs{{Means: sim.SignFinding, N: a.way.Finds - len(a.found)}}, wide/2, 110, 60, stone, onDark)
	for i, c := range a.view.Search {
		taken := 0
		for _, id := range a.found {
			taken += pick(id == c.ID, 1, 0)
		}
		id := fmt.Sprintf("find%d", i)
		x, y := gridAt(i, len(a.view.Search), 7, 262, 220, 300)
		a.gridCard(p, id, deckFace(c), x, y, .86, c.Count-taken, func() *tip { return describing(c.Name, c.Text, c.Words, c.Notes, c.Super) }, pick(taken < c.Count, func() { a.finds(c.ID) }, nil))
	}
}

// gridAt is where one of several things goes in rows. x is the middle, and y is the top.
func gridAt(i, n, across int, wideEach, top, tallEach float64) (x, y float64) {
	inRow := min(across, n-i/across*across)
	return wide/2 + (float64(i%across)-float64(inRow-1)/2)*wideEach, top + float64(i/across)*tallEach
}

// gridCard is a card you can press, with how many there are.
func (a *app) gridCard(p pen, id string, f face, x, y, k float64, n int, t func() *tip, do func()) {
	q := p.to(x, y).sized(k)
	if n > 1 {
		q.to(9, 9).faded(.6).card(f)
	}
	if do != nil && a.hot(id) {
		q.silhouette(f, 10, lamp)
	}
	q.card(f)
	if n < 1 {
		q.silhouette(f, 0, faint(ink, .6))
	}
	if n > 1 {
		q.box(68, 278, 56, 46, ink)
		q.write(bold, 28, 96, 300, bone, middle, times(n))
	}
	z := zone{id: id, x: x - cardWide*k/2, y: y, w: cardWide * k, h: cardHigh * k, do: do, tip: t}
	a.zone(z)
	a.tagZones(z, f.Tags, x, y, k)
	if a.hot(id) {
		q.to(-cardWide/2, 0).tags(f, a.ptr.tag)
	}
}
