package main

import (
	"fmt"

	"knifedrop/engine"
)

const (
	slotSize  = 72.
	slotPitch = slotSize + 9
	beltTop   = high - 260
)

// Keep the icon grid fixed when an item is spent or a slot is empty.
// The top two positions remain nearest to the stack choices.
func slotPosition(i int) (x, y float64) {
	return 44 + float64(i%2)*slotPitch, 13 + float64(i/2)*slotPitch
}

// The belt grows down from its divider. All targets move with that
// divider when a taller display gives the table more room.
func (a *screens) belt(p pen) {
	p = p.to(0, beltTop)
	p.box(0, 0, wide, high-beltTop, ink)
	p.box(0, 0, wide, 3, ridge)
	for i, item := range a.view.Belt {
		x, y := slotPosition(i)
		a.itemSlot(p.to(x, y), item)
	}
	if a.tools.id != 0 {
		a.itemInfo(p.to(256, 0), a.item(a.tools.id))
	}
	a.itemHint(p)
}

// Empty slots have no hit target. A spent item can still be inspected.
func (a *screens) itemSlot(p pen, item engine.Tool) {
	if item.ID == 0 {
		p.notched(0, 0, slotSize, slotSize, 10, boneBlack)
		p.notched(2, 2, slotSize-4, slotSize-4, 8, stackInk)
		p.diamond(slotSize/2, slotSize/2, 5, boneBlack)
		return
	}
	a.panelArea(p, "item", item.ID, 0, 0, slotSize, slotSize)
	z := a.under()
	hot := z.kind == "item" && z.id == item.ID
	edge := pick(hot, bone, ridge)
	if a.tools.id == item.ID {
		edge = candle
		p.glow(36, 36, 84, 84, lamp, .45)
	}
	p.notched(0, 0, slotSize, slotSize, 10, edge)
	p.notched(3, 3, slotSize-6, slotSize-6, 8, pick(hot, slate, trayFloor))
	if item.Remaining == 0 {
		p = p.shaded(.62)
	}
	p.itemIcon(item, slotSize/2, slotSize/2, slotSize-4)
}

// Repeat the selected icon at the target so the player can see exactly
// what the next click will use. Unillustrated items get a neutral glyph.
func (p pen) itemIcon(item engine.Tool, x, y, size float64) {
	if icon := p.kit.picture("stacks/gear/" + item.Art); icon != nil {
		p.picture(icon, x-size/2, y-size/2, size, size)
	} else {
		p.symbol("tool", x, y, size*.65, bone)
	}
}

// Keep the description available after use. Show why a charge cannot
// be spent instead of presenting a button that would do nothing.
func (a *screens) itemInfo(p pen, item engine.Tool) {
	p.box(-30, 30, 2, 200, boneBlack)
	p.fitted(bold, 40, 0, 52, 565, cream, left, item.Name)
	p.paragraph(plain, p.kit.fits(29, 890, 76, item.Text), 0, 86, 890, bone, left, item.Text)
	p.fitted(label, 25, 237, 199, 210, aqua, left, fmt.Sprintf("%d/%d this phase", item.Remaining, item.Charges))
	if _, ok := a.itemChoice(item.ID, 0); !ok {
		p.write(label, 26, 0, 199, fog, left, pick(item.Remaining == 0, "Spent", "No target"))
		return
	}
	if a.tools.aiming {
		a.link(p, "useItem", item.ID, 96, 199, 192, "Cancel")
		return
	}
	a.panelArea(p, "useItem", item.ID, 0, 165, 192, 68)
	p.notched(0, 165, 192, 68, 12, pick(a.under().kind == "useItem", candle, lamp))
	p.write(bold, 34, 96, 199, ink, middle, "Use")
}

// Offer a short preview beside the grid. When another item is already
// selected, lift the hint clear of its controls.
func (a *screens) itemHint(p pen) {
	z := a.under()
	if a.panel != "" || z.kind != "item" || z.id == a.tools.id {
		return
	}
	item := a.item(z.id)
	q := p.to(224, 61)
	if a.tools.id != 0 {
		q = p.to(44, -153)
	}
	const width = 627.
	q.notched(0, 0, width, 138, 13, ridge)
	q.notched(3, 3, width-6, 132, 10, ink)
	q.fitted(bold, 29, 23, 35, width-46, candle, left, item.Name)
	q.paragraph(plain, q.kit.fits(26, width-46, 68, item.Text), 23, 57, width-46, cream, left, item.Text)
}
