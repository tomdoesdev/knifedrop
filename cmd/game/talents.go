package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// keystones is remembering who you were. You can't go anywhere until you have.
func (a *app) keystones(p pen) {
	a.dusk(p, 960, 420)
	i := slices.IndexFunc(a.view.Trees, func(t player.Tree) bool {
		return t.Open && !slices.ContainsFunc(t.Keystones, func(k player.Keystone) bool { return k.Taken })
	})
	if i < 0 {
		return
	}
	all := a.view.Trees[i].Keystones
	a.was = min(a.was, len(all)-1)
	for n, k := range all {
		a.keystone(p, n, len(all), k)
	}
	a.bigButton(p, "go", 960, 976, "memory", "Remember", true, func() { a.do(sim.Command{Kind: sim.Remember, Talent: all[a.was].ID}) })
}

// dusk is the stone behind anything that isn't in the dungeon, with a light on it.
func (a *app) dusk(p pen, x, y float64) {
	p.box(0, 0, wide, high, dusk)
	p.picture(a.kit.picture("halls/rays"), x-2560, y-1440, 5120, 2880)
	flicker := 0.0
	if !a.prefs.Still {
		flicker = .03 * math.Sin(a.now/700)
	}
	p.glow(x, y, 900, 760, hex("#ff9c4a"), .28+flicker)
}

func (a *app) keystone(p pen, n, of int, k player.Keystone) {
	const w = 600.0
	x := wide/2 + (float64(n)-float64(of-1)/2)*620 - w/2
	chosen, y, h, id := n == a.was, 92.0, 794.0, fmt.Sprintf("keystone%d", n)
	if chosen {
		y, h = 64, 850
	}
	p.notched(x, y, w, h, 24, pick(chosen, lamp, pick(a.hot(id), slate, hex("#2a2140"))))
	p.notched(x+7, y+7, w-14, h-14, 20, ink)
	mid := x + w/2
	p.fitted(bold, 56, mid, y+82, w-60, bone, middle, k.Name)
	a.fans(p, k.Cards, mid, y+120, h-150)
	a.zone(zone{id: id, x: x, y: y, w: w, h: h, do: func() { a.was = n }})
}

// fans is as many rows of cards as it takes, in the middle of some space this tall.
func (a *app) fans(p pen, cards []player.DeckCard, x, y, tall float64) {
	const most, gap = 4, 44.0
	rows := [][]player.DeckCard{cards}
	if len(cards) > most {
		half := (len(cards) + 1) / 2
		rows = [][]player.DeckCard{cards[:half], cards[half:]}
	}
	used := gap * float64(len(rows)-1)
	for _, row := range rows {
		used += fanSize(len(row)) * cardHigh
	}
	y += (tall - used) / 2
	for _, row := range rows {
		a.fan(p, row, x, y)
		y += fanSize(len(row))*cardHigh + gap
	}
}

// fanSize is how big each card is, so that they all fit side by side.
func fanSize(cards int) float64 { return min(.84, 2.5/float64(max(1, cards))) }

// fan is a few cards, side by side.
func (a *app) fan(p pen, cards []player.DeckCard, x, y float64) {
	n := float64(len(cards))
	k := fanSize(len(cards))
	for i, c := range cards {
		o := float64(i) - (n-1)/2
		p.to(x+o*cardWide*k*1.04, y+o*o*4).turned(o * 3).sized(k).card(deckFace(c))
	}
}

// bigButton has words on it, with its middle at x, y.
func (a *app) bigButton(p pen, id string, x, y float64, means, words string, main bool, do func()) {
	const size, tall = 50.0, 96.0
	w := a.kit.width(bold, size, words) + 190
	c, on := pick(a.hot(id), slate, ink), bone
	if main {
		c, on = pick(a.hot(id), pale, lamp), ink
	}
	p.arrowed(x-w/2, y-tall/2, w, tall, 21, c)
	p.symbol(means, x-w/2+66, y, 48, on)
	p.write(bold, size, x-w/2+112, y-1, on, left, words)
	a.zone(zone{id: id, x: x - w/2, y: y - tall/2, w: w, h: tall, do: do})
}

// Where talents go, by how far along they are.
var majorsAt = []float64{760, 1080, 1400}

const (
	minorsAt  = 1736.0
	nodeWide  = 268.0
	minorWide = 300.0
)

// talents is everything you could remember, a tree at a time.
func (a *app) talents(p pen) {
	a.dusk(p, 300, 520)
	a.zone(zone{id: "away", w: wide, h: high, do: a.back})
	trees := a.view.Trees
	a.tree = min(a.tree, len(trees)-1)
	t := trees[a.tree]
	p.puppet(a.you().puppet, a.you().pose, 300, 880, 560)
	if i := slices.IndexFunc(t.Keystones, func(k player.Keystone) bool { return k.Taken }); i >= 0 {
		a.grown(p, t, t.Keystones[i])
	} else {
		a.unstarted(p, t)
	}
	a.treeTabs(p)
	a.topBar(p)
}

// grown is a tree you've started on.
func (a *app) grown(p pen, t player.Tree, k player.Keystone) {
	a.nameplate(p, k.Name, saying(k.Name, k.Text))
	at := laidOut(k)
	for i, step := range k.Steps {
		for _, m := range step {
			a.leads(p, i, m, at)
		}
	}
	for _, m := range slices.Concat(k.Steps...) {
		a.talent(p, m, at[m.Name][0], at[m.Name][1], nodeWide, 128)
	}
	for n, m := range t.Minors {
		a.talent(p, m, minorsAt, spaced(n, len(t.Minors), 516, 742), minorWide, 76)
	}
	a.prices(p)
}

// laidOut is where each major goes, by its name.
func laidOut(k player.Keystone) map[string][2]float64 {
	at := map[string][2]float64{}
	for i, step := range k.Steps {
		for n, m := range step {
			at[m.Name] = [2]float64{majorsAt[min(i, len(majorsAt)-1)], spaced(n, len(step), 500, 720)}
		}
	}
	return at
}

func spaced(i, n int, mid, room float64) float64 {
	return mid + (float64(i)-float64(n-1)/2)*min(230, room/float64(max(1, n-1)))
}

func (a *app) nameplate(p pen, name string, t func() *tip) {
	w := min(500, a.kit.width(bold, 44, name)+130)
	p.arrowed(300-w/2, 926, w, 78, 17, lamp)
	p.symbol(sim.SignYou, 300-w/2+52, 965, 40, ink)
	p.fitted(bold, 44, 300-w/2+84, 964, w-120, ink, left, name)
	a.zone(zone{id: "keystone", x: 300 - w/2, y: 926, w: w, h: 78, tip: t})
}

func (a *app) leads(p pen, step int, m player.Talent, at map[string][2]float64) {
	from := at[m.Name]
	c := pick(m.Taken, lamp, slate)
	if step == 0 {
		p.curve(430, 520, from[0]-nodeWide/2, from[1], 90, pick(m.Taken, 7.0, 4), c)
	}
	for _, next := range m.Leads {
		if to, ok := at[next]; ok {
			p.curve(from[0]+nodeWide/2, from[1], to[0]-nodeWide/2, to[1], 46, pick(m.Taken, 7.0, 4), c)
		}
	}
}

// talent is one you have, could have, or can't have yet.
func (a *app) talent(p pen, m player.Talent, x, y, w, h float64) {
	id := "talent" + string(m.ID)
	can := m.Why == "" && !m.Taken
	c, words, q := faint(hex("#2a2450"), .9), bone, p
	switch {
	case m.Taken:
		c, words = lamp, ink
	case can:
		c = pick(a.hot(id), slate, hex("#5a3b7c"))
	default:
		q = p.faded(.5)
	}
	p.notched(x-w/2, y-h/2, w, h, 12, c)
	q.talentName(m, x, y, w, h, words)
	z := zone{id: id, x: x - w/2, y: y - h/2, w: w, h: h, tip: func() *tip { return a.aboutTalent(m) }}
	if can {
		z.do = func() { a.remember(m) }
	}
	a.zone(z)
}

// talentName shows the first effect in words. Details and alternate
// ways to use the effect are available when pointing at the talent.
func (p pen) talentName(m player.Talent, x, y, w, h float64, words color.RGBA) {
	if h < 100 {
		p.fitted(bold, 25, x, y, w-24, words, middle, m.Name)
		return
	}
	p.fitted(bold, 26, x, y-34, w-24, words, middle, m.Name)
	first, _, _ := strings.Cut(m.Text, ". ")
	p.fittedParagraph(20, x, y-9, w-26, 63, words, first)
}

func (a *app) aboutTalent(m player.Talent) *tip {
	t := says(m.Name, m.Text)
	for _, c := range m.Cards {
		t.rows = append(t.rows, noting("", c.Name+": "+c.Text, c.Notes).rows...)
		t.rows[len(t.rows)-1-len(c.Notes)].signs = sim.Signs{{Means: sim.SignAnyCard, N: c.Count}}
	}
	switch {
	case m.Taken:
	case m.Why != "":
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: sim.SignNo}}, m.Why})
	case len(m.Trades) > 0:
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: "memory", N: m.Price}}, "Choose a card to replace"})
	default:
		t.rows = append(t.rows, tipRow{sim.Signs{{Means: "memory", N: m.Price}}, "Click to remember it"})
	}
	return t
}

// prices is what each kind costs, and how many more you've room for.
func (a *app) prices(p pen) {
	for _, t := range a.view.Tiers {
		x := map[sim.Tier]float64{"major": majorsAt[1], "minor": minorsAt}[t.Tier]
		if x == 0 {
			continue
		}
		p.plaque(sim.Signs{{Means: "memory", N: t.Price}}, x-52, 985, 36, ink, onDark)
		p.write(bold, 30, x+22, 985, faint(bone, .75), left, fmt.Sprintf("%d/%d", t.Taken, t.Room))
		a.zone(zone{id: "tier" + string(t.Tier), x: x - 110, y: 950, w: 220, h: 70, tip: saying(fmt.Sprintf("%d of %d", t.Taken, t.Room), fmt.Sprintf("The number of %s talents you have. Each costs %d memories", t.Tier, t.Price))})
	}
}

// unstarted previews a locked tree and lets you choose a keystone once it's open.
// Only the first tree gets the compulsory full-screen choice at the start of a run.
func (a *app) unstarted(p pen, t player.Tree) {
	n := len(t.Keystones)
	p.fitted(bold, 60, 1230, 150, 1200, bone, middle, t.Name)
	p.paragraph(plain, 26, 1230, 196, 900, faint(bone, .8), middle, t.Text)
	for i, k := range t.Keystones {
		x := 1230 + (float64(i)-float64(n-1)/2)*430
		p.notched(x-205, 300, 410, 480, 18, ink)
		p.fitted(bold, 36, x, 350, 370, bone, middle, k.Name)
		a.fan(p.to(x, 400).sized(.72), k.Cards, 0, 0)
		p.fittedParagraph(20, x, 607, 356, 70, bone, strings.SplitN(k.Text, ". ", 2)[0])
		z := zone{id: "could" + string(k.ID), x: x - 205, y: 300, w: 410, h: 480, tip: func() *tip { return a.aboutTalent(k.Talent) }}
		if k.Why == "" {
			p.arrowed(x-150, 696, 300, 60, 12, pick(a.hot(z.id), pale, lamp))
			p.write(bold, 32, x, 726, ink, middle, "Remember")
			z.do = func() { a.do(sim.Command{Kind: sim.Remember, Talent: k.ID}) }
		}
		a.zone(z)
	}
	if t.Open {
		return
	}
	if t.Why != "" {
		p.symbol(sim.SignLocking, 1230, 850, 46, fog)
		p.paragraph(label, 26, 1230, 886, 900, fog, middle, t.Why)
		return
	}
	a.bigButton(p, "open", 1230, 880, "keepsake", "Open this tree", true, func() { a.do(sim.Command{Kind: sim.OpenTree, Tree: t.ID}) })
}

func (a *app) treeTabs(p pen) {
	if len(a.view.Trees) < 2 {
		return
	}
	x := 34.0
	for i, t := range a.view.Trees {
		w := a.kit.width(label, 24, t.Name) + 44
		c, on := ink, faint(bone, pick(t.Open, .9, .5))
		if i == a.tree {
			c, on = lamp, ink
		}
		p.arrowed(x, 92, w, 48, 11, c)
		p.write(label, 24, x+w/2, 116, on, middle, t.Name)
		a.zone(zone{id: "tab" + string(t.ID), x: x, y: 92, w: w, h: 48, do: func() { a.tree = i }})
		x += w + 10
	}
}

// remember keeps a trade local until the player confirms it. Backing out
// sends no command, so it cannot spend a memory or change a save.
func (a *app) remember(m player.Talent) {
	if len(m.Trades) == 0 {
		a.do(sim.Command{Kind: sim.Remember, Talent: m.ID})
		return
	}
	a.trade, a.outgoing, a.over = m, 0, "exchange"
}

// exchange shows the incoming card beside the permanent cards it can replace.
func (a *app) exchange(p pen) {
	a.dusk(p, 1590, 440)
	m := a.trade
	p.write(bold, 52, 78, 68, bone, left, "Choose a card to replace")
	p.fitted(plain, 26, 80, 127, 1220, pale, left, m.Text)
	across := 6
	for float64((len(m.Trades)+across-1)/across)*cardHigh*1.2*deckSize(across) > 750 {
		across++
	}
	for i, c := range m.Trades {
		a.tradeCard(p, i, across, c)
	}
	in := m.Cards[0]
	p.fitted(bold, 38, 1660, 151, 394, lamp, middle, m.Name)
	a.gridCard(p, "incoming", deckFace(in), 1660, 215, 1.12, 1, func() *tip { return describing(in.Name, in.Text, in.Words, in.Notes, in.Super) }, nil)
	p.fittedParagraph(26, 1660, 640, 370, 160, bone, in.Text)
	a.bigButton(p, "cancelTrade", 300, 984, "no", "Cancel", false, a.back)
	a.tradeButton(p)
}

// tradeCard highlights the exact entry being given up, even if the deck
// contains cards with the same name from different sources.
func (a *app) tradeCard(p pen, i, across int, c player.Trade) {
	k := deckSize(across)
	x := 56 + 1420/float64(across)*(float64(i%across)+.5)
	y := 175 + float64(i/across)*cardHigh*k*1.2
	if c.Num == a.outgoing {
		p.notched(x-cardWide*k/2-7, y-7, cardWide*k+14, cardHigh*k+14, 16, lamp)
	}
	// A converted stack and the original stack can have identical faces.
	p.fitted(label, 23*k, x, y+(cardHigh+30)*k, cardWide*k, bone, middle, c.From)
	a.gridCard(p, fmt.Sprintf("trade%d", c.Num), deckFace(c.DeckCard), x, y, k, c.Count, func() *tip { return describing(c.Name, c.Text, c.Words, c.Notes, c.Super, "From "+c.From) }, func() { a.outgoing = c.Num })
}

// tradeButton names both cards so the player can verify the exchange before paying.
func (a *app) tradeButton(p pen) {
	i := slices.IndexFunc(a.trade.Trades, func(c player.Trade) bool { return c.Num == a.outgoing })
	if i < 0 {
		p.write(plain, 28, 1590, 980, pale, middle, "Choose a card first")
		return
	}
	m := a.trade
	p.fitted(bold, 29, 1580, 875, 610, bone, middle, m.Trades[i].Name+"  →  "+m.Cards[0].Name)
	a.bigButton(p, "confirmTrade", 1580, 980, "memory", fmt.Sprintf("Spend %d", m.Price), true, func() {
		a.over = "talents"
		a.do(sim.Command{Kind: sim.Remember, Talent: m.ID, Num: a.outgoing})
	})
}
