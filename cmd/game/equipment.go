package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// gearCount is how many of your slots are full. They only matter between fights.
func gearCount(v player.View) string {
	return fmt.Sprintf("%d of %d slots", len(v.Equipped), v.Slots)
}

// gearButton stays outside the fan of board cards even on a full board. It has a star on it if you
// have enough spares to merge.
func (a *app) gearButton(p pen) {
	const x, y = 22., 942.
	p.notched(x-4, y-4, 236, 110, 16, hex("#4a4278"))
	p.notched(x, y, 228, 102, 14, pick(a.hot("gear"), slate, ink))
	p.write(bold, 30, x+114, y+32, lamp, middle, "Equipment")
	p.fitted(label, 22, x+114, y+71, 204, bone, middle, gearCount(a.view))
	more := ""
	if a.view.CanMerge {
		more = "You have enough spare copies to give something another star."
		p.dot(x+220, y+8, 21, ink)
		p.symbol(sim.SignStar, x+220, y+8, 30, lamp)
	}
	a.zone(zone{id: "gear", x: x, y: y, w: 228, h: 102, do: func() { a.gearPage = 0; a.opens("loadout")() }, tip: saying("Starting equipment", "Choose equipment to start every fight with. The rest stays in your deck.", more)})
}

// loadout is every piece you have, and how close it is to its next star. Paging leaves the active slots
// visible while browsing even a large collection.
func (a *app) loadout(p pen) {
	v := a.view
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	p.box(0, 0, wide, high, faint(ink, .68))
	p.write(bold, 48, 110, 96, lamp, left, "Starting equipment")
	p.write(label, 32, 1810, 96, bone, right, gearCount(v))
	p.write(label, 27, 110, 159, bone, left, "You start every fight with these. Click one to put it back in your deck.")
	a.slots(p)
	p.write(bold, 32, 110, 560, lamp, left, "In your deck")
	if len(v.Pack) > 0 {
		p.write(label, 26, 360, 560, bone, left, pick(len(v.Equipped) < v.Slots, "Click one to equip it. You can also draw and play it in a fight.", "You have no free slot. You can still draw and play these in a fight."))
	}
	a.packPage(p)
	a.bigButton(p, "done", 1610, 984, sim.SignStarting, "Done", true, a.back)
}

// slots are drawn closer together, and smaller, once there are too many to fit.
func (a *app) slots(p pen) {
	v := a.view
	if v.Slots == 0 {
		p.write(bold, 38, 960, 330, bone, middle, "You don't have any slots yet")
		p.write(label, 28, 960, 386, fog, middle, "Some merchants and events can give you one.")
		return
	}
	step := min(338, 1700/float64(v.Slots))
	k := min(1, step/258)
	for i := range v.Slots {
		x := 250 + float64(i)*step
		if v.Slots > 5 {
			x = 110 + (float64(i)+.5)*step
		}
		p.notched(x-124*k, 208, 248*k, 295*k, 18*k, faint(ink, .9))
		if i >= len(v.Equipped) {
			p.write(label, 28*k, x, 208+140*k, fog, middle, "Empty")
			continue
		}
		c := v.Equipped[i]
		a.gearCard(p, fmt.Sprintf("off%d", i), c, x, 208+17*k, .8*k, func() { a.do(sim.Command{Kind: sim.Unequip, Num: c.Num}) })
	}
}

// packPage clamps the page after the last card on it is equipped.
func (a *app) packPage(p pen) {
	const size = 7
	cards := a.view.Pack
	last := max(0, (len(cards)-1)/size)
	a.gearPage = min(a.gearPage, last)
	first := a.gearPage * size
	if len(cards) == 0 {
		p.write(label, 31, 960, 732, bone, middle, "You can find more equipment in chests and vaults, and from monsters.")
	}
	for i, c := range cards[first:min(first+size, len(cards))] {
		var equip func()
		if c.Playable {
			equip = func() { a.do(sim.Command{Kind: sim.Equip, Num: c.Num}) }
		}
		a.gearCard(p.faded(pick(c.Playable, 1, .6)), fmt.Sprintf("equip%d", i), c, 210+float64(i)*248, 610, .8, equip)
	}
	if a.gearPage > 0 {
		a.bigButton(p, "prev", 330, 984, sim.SignStepping, "Previous", false, func() { a.gearPage-- })
	}
	if a.gearPage < last {
		a.bigButton(p, "next", 920, 984, sim.SignStepping, "Next", false, func() { a.gearPage++ })
	}
}

func (a *app) gearCard(p pen, id string, c player.Card, x, y, k float64, do func()) {
	a.gridCard(p, id, handFace(c), x, y, k, 1, saying(c.Name, c.Text, c.Copies.Describe()), do)
	a.copies(p, id, c, x, y+cardHigh*k+20)
}

// copies is how many spares you have of a piece, or a way to merge them once you have enough.
func (a *app) copies(p pen, id string, c player.Card, x, y float64) {
	switch {
	case c.Copies.Can:
		a.smallButton(p, "merge_"+id, x, y+4, "Merge", func() { a.do(sim.Command{Kind: sim.Merge, Num: c.Num}) },
			saying("Merge", fmt.Sprintf("Use %d spare copies to give this another star", c.Copies.Needs), pick(c.Copies.Alters, "", "The next star doesn't change what it does yet")))
	case c.Copies.Needs > 0:
		p.write(label, 22, x, y, bone, middle, fmt.Sprintf("Spares: %d of %d", c.Copies.Spares, c.Copies.Needs))
	}
}

// smallButton is for something about one card, just under it.
func (a *app) smallButton(p pen, id string, x, y float64, words string, do func(), t func() *tip) {
	const tall = 40.0
	w := a.kit.width(bold, 24, words) + 36
	p.notched(x-w/2, y-tall/2, w, tall, 9, pick(a.hot(id), pale, lamp))
	p.write(bold, 24, x, y, ink, middle, words)
	a.zone(zone{id: id, x: x - w/2, y: y - tall/2, w: w, h: tall, do: do, tip: t})
}

// grant shows what a piece of gear would give you, before you use it.
func (a *app) grant(p pen) {
	c := a.gearChoice
	p.box(0, 0, wide, high, faint(ink, .94))
	p.write(bold, 50, 960, 134, lamp, middle, c.Name)
	a.gridCard(p, "grant", deckFace(*c.Grant), 960, 218, 1.32, 1, saying(c.Grant.Name, c.Grant.Text), nil)
	p.write(label, 29, 960, 694, bone, middle, fmt.Sprintf("Charges left: %d. Use 1 charge to get this card.", c.Uses))
	a.bigButton(p, "activate", 960, 806, sim.SignQuickly, "Use", true, func() { a.over = ""; a.do(sim.Command{Kind: sim.Activate, Index: a.which}) })
	a.bigButton(p, "cancelGear", 960, 967, sim.SignNo, "Cancel", false, a.back)
}

func (a *app) grantKeys() {
	if a.pressed(ebiten.KeyEnter) {
		a.press1("activate")
	}
}
