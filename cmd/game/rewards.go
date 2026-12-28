package main

import (
	"fmt"
	"strings"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Rewards animate in sequence from the time this offer becomes visible.
type rewardScene struct{ roomScene }

func (a *rewardScene) refresh(*player.Row) { a.arrivedHere() }

func (a *rewardScene) draw(p pen) {
	a.hall(p)
	a.veil(p, faint(ink, .72))
	if len(a.view.Row.FoundFragments) > 0 {
		a.fragments(p)
	} else {
		a.foundCards(p)
	}
	a.topBar(p)
}

// foundCards shows each one before it can go in your deck for good.
func (a *rewardScene) foundCards(p pen) {
	r := a.view.Row
	p.glow(960, 250, 420, 330, shard, .42)
	title, note := "Take a card", strings.Join(r.Of, " and ")
	if r.Found[0].Item {
		title, note = "Equipment found", "Choose 1 piece to keep. A copy of one you have goes in your spares"
	}
	p.write(bold, 56, 960, 170, lamp, middle, title)
	p.write(label, 32, 960, 242, bone, middle, note)
	k := min(1.5, 9/float64(max(4, len(r.Found)+2)))
	for i, c := range r.Found {
		x := sideBySide(i, len(r.Found), cardWide*k+80)
		id := fmt.Sprintf("found%d", i)
		up := pick(a.hot(id), 22.0, 0) + (1-a.arrived(i))*60
		a.gridCard(p.faded(a.arrived(i)), id, deckFace(c), x, 330-up, k, 1, deckTip(c, c.Copies.Describe()), a.takes(i+1))
		if c.Copies != nil {
			p.faded(a.arrived(i)).write(label, 28, x, 330+cardHigh*k+34, pick(c.Copies.Own, lamp, bone), middle, pick(c.Copies.Own, "You have this", "New"))
		}
	}
	if r.Picks > 1 {
		p.plaque(sim.Signs{{Means: sim.SignAnyCard, N: r.Picks}}, 960, 280, 40, ink, onDark)
	}
	a.declining(p)
}

func sideBySide(i, n int, step float64) float64 {
	return wide/2 + (float64(i)-float64(n-1)/2)*step
}

// arrived is how far each thing has got to being there, one after another.
func (a *rewardScene) arrived(i int) float64 {
	return look.Ease(max(0, min(1, (a.now-a.since-float64(i)*110)/360)))
}

func (a *rewardScene) takes(num int) func() {
	return func() { a.do(sim.Command{Kind: sim.PickCard, Num: num}) }
}

func (a *rewardScene) declining(p pen) {
	if n := a.view.Row.Decline; n > 0 {
		a.bigButton(p, "skip", 960, 940, sim.SignLearning, fmt.Sprintf("Take %d memories instead", n), false, a.takes(0))
		return
	}
	a.bigButton(p, "skip", 960, 940, sim.SignNo, pick(len(a.view.Row.Found) > 1, "Leave them", "Leave it"), false, a.takes(0))
}

// fragments is the best thing an elite can give you, so it's the only thing on the screen.
func (a *rewardScene) fragments(p pen) {
	r := a.view.Row
	in := look.Ease(min(1, (a.now-a.since)/700))
	p.to(960, 520).turned(a.dawdle(2.5, 2400)).sized(.6+.4*in).faded(in).picture(a.kit.picture("halls/rays"), -2560, -1440, 5120, 2880)
	p.glow(960, 520, 1000*in, 560*in, shard, .5+a.dawdle(.06, 500))
	p.carved(84, 960, 150, 10, cream, ink, "You remember something")
	p.write(label, 32, 960, 226, bone, middle, "Choose 1 memory fragment. You can put it in one of your cards")
	for i, f := range r.FoundFragments {
		a.fragment(p, i, len(r.FoundFragments), f)
	}
	x := 960.0
	if c := a.offers(sim.Reroll); c != nil {
		a.bigButton(p, "reroll", 660, 968, "swap", c.Name, false, func() { a.do(c.Command) })
		x = 1270
	}
	a.bigButton(p, "skip", x, 968, sim.SignNo, "Leave them", false, a.takes(0))
}

const tabletWide, tabletHigh = 440.0, 560.0

func (a *rewardScene) fragment(p pen, i, of int, f player.Fragment) {
	id, in := fmt.Sprintf("found%d", i), a.arrived(i+2)
	x := sideBySide(i, of, tabletWide+50)
	y := 300 + (1-in)*90 + a.dawdle(5, 520+float64(i)*70)
	hot := a.hot(id)
	q := p.to(x, y).faded(in)
	if hot {
		q.glow(0, tabletHigh/2, 330, 390, lamp, .5)
	}
	q.notched(-tabletWide/2, 0, tabletWide, tabletHigh, 26, pick(hot, lamp, aqua))
	q.notched(-tabletWide/2+7, 7, tabletWide-14, tabletHigh-14, 22, ink)
	q.glow(0, 130, 170, 150, shard, .55)
	q.symbol(sim.SignFragment, 0, 130, 150, shardBright)
	q.fitted(bold, 46, 0, 262, tabletWide-60, cream, middle, f.Name)
	q.fitted(label, 28, 0, 312, tabletWide-60, lamp, middle, f.Class)
	q.paragraph(plain, 27, 0, 352, tabletWide-70, bone, middle, sentence(f.Text))
	if len(f.Signs) > 0 {
		q.fittedSigns(f.Signs[0], 0, tabletHigh-52, 44, tabletWide-80, middle, onDark)
	}
	a.zone(zone{id: id, x: x - tabletWide/2, y: y, w: tabletWide, h: tabletHigh, do: a.takes(i + 1)})
}
