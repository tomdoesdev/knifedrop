package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

func gearCount(v player.View) string {
	return fmt.Sprintf("%d/%d slots    %d/2 hands", len(v.Equipped), v.Slots, v.Hands)
}

// gearButton stays outside the fan of board cards even on a full board.
func (a *app) gearButton(p pen) {
	const x, y = 22., 942.
	p.notched(x, y, 228, 102, 14, pick(a.hot("gear"), slate, ink))
	p.write(bold, 30, x+114, y+32, lamp, middle, "Equipment")
	p.fitted(label, 22, x+114, y+71, 204, bone, middle, gearCount(a.view))
	a.zone(zone{id: "gear", x: x, y: y, w: 228, h: 102, do: func() { a.gearPage = 0; a.opens("loadout")() }, tip: saying("Starting equipment", "Choose cards to start every fight with. The rest stay in your draw pile.")})
}

// loadout keeps one control per physical copy. Paging leaves the active slots
// visible while browsing even a large collection.
func (a *app) loadout(p pen) {
	v := a.view
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	p.box(0, 0, wide, high, faint(ink, .68))
	p.write(bold, 48, 110, 96, lamp, left, "Starting equipment")
	p.write(label, 32, 1810, 96, bone, right, gearCount(v))
	p.write(label, 27, 110, 159, bone, left, "Equipped before the opening draw. Select a piece to return it to your deck.")
	for i := range v.Slots {
		x := 250 + float64(i)*338
		p.notched(x-124, 208, 248, 295, 18, faint(ink, .9))
		if i >= len(v.Equipped) {
			p.write(label, 28, x, 348, fog, middle, "Empty")
			continue
		}
		c := v.Equipped[i]
		a.gearCard(p, fmt.Sprintf("off%d", i), c, x, 225, func() { a.do(sim.Command{Kind: sim.Unequip, Num: c.Num}) })
	}
	p.write(bold, 32, 110, 560, lamp, left, "In your deck")
	p.write(label, 26, 360, 560, bone, left, "Select a piece to equip it. You can also draw and play it during combat.")
	a.packPage(p)
	a.bigButton(p, "done", 1610, 984, sim.SignStarting, "Done", true, a.back)
}

// packPage clamps the page after the last card on it is equipped.
func (a *app) packPage(p pen) {
	const size = 7
	cards := a.view.Pack
	last := max(0, (len(cards)-1)/size)
	a.gearPage = min(a.gearPage, last)
	first := a.gearPage * size
	if len(cards) == 0 {
		p.write(label, 31, 960, 732, bone, middle, "Find more gear in chests, vaults and monster drops.")
	}
	for i, c := range cards[first:min(first+size, len(cards))] {
		a.gearCard(p, fmt.Sprintf("equip%d", i), c, 210+float64(i)*248, 610, func() { a.prepare(c) })
	}
	if a.gearPage > 0 {
		a.bigButton(p, "prev", 330, 984, sim.SignStepping, "Previous", false, func() { a.gearPage-- })
	}
	if a.gearPage < last {
		a.bigButton(p, "next", 920, 984, sim.SignStepping, "Next", false, func() { a.gearPage++ })
	}
}

func (a *app) gearCard(p pen, id string, c player.Card, x, y float64, do func()) {
	a.gridCard(p, id, handFace(c), x, y, .80, 1, saying(c.Name, c.Text), do)
	p.write(label, 21, x, y+270, bone, middle, fmt.Sprintf("#%d", c.Num))
}

// prepare never removes anything without a separate, named confirmation.
func (a *app) prepare(c player.Card) {
	if len(c.Swaps) == 0 {
		a.do(sim.Command{Kind: sim.Equip, Num: c.Num})
		return
	}
	a.gearChoice = c
	a.opens("replace")()
}

// replaceGear also previews a granted card before spending the quick action.
func (a *app) replaceGear(p pen) {
	c := a.gearChoice
	p.box(0, 0, wide, high, faint(ink, .94))
	p.write(bold, 50, 960, 134, lamp, middle, c.Name)
	a.bigButton(p, "cancelGear", 960, 967, sim.SignNo, "Cancel", false, a.back)
	if c.Quick {
		a.gridCard(p, "grant", deckFace(*c.Grant), 960, 218, 1.32, 1, saying(c.Grant.Name, c.Grant.Text), nil)
		p.write(label, 29, 960, 694, bone, middle, fmt.Sprintf("Charges remaining %d   •   Spend one charge and your quick action to gain this card.", c.Uses))
		a.bigButton(p, "activate", 960, 806, sim.SignQuickly, "Activate", true, func() { a.over = ""; a.do(sim.Command{Kind: sim.Activate, Index: a.which}) })
		return
	}
	p.write(label, 31, 960, 228, bone, middle, pick(a.view.Between, "Choose what to return to your deck.", "Choose what sits out this fight. Your starting equipment stays the same."))
	for i, choice := range c.Swaps {
		y := 315 + float64(i)*106
		id := fmt.Sprintf("swap%d", i)
		p.notched(350, y, 1220, 88, 14, pick(a.hot(id), lamp, slate))
		p.fitted(bold, 34, 960, y+44, 1160, pick(a.hot(id), ink, bone), middle, fmt.Sprintf("%d   %s", i+1, choice.Name))
		a.zone(zone{id: id, x: 350, y: y, w: 1220, h: 88, do: func() {
			a.over = pick(a.view.Between, "loadout", "")
			a.do(choice.Command)
		}})
	}
}

// gearKeys requires a deliberate choice even when there is just one trade.
func (a *app) gearKeys() {
	if i := a.anyOf(numberKeys); i >= 0 {
		a.press1(fmt.Sprintf("swap%d", i))
	}
	if a.pressed(ebiten.KeyEnter) {
		a.press1("activate")
	}
}
