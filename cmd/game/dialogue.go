package main

import (
	"fmt"
	"image/color"
	"strings"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

// Reserve the HUD even when a sheet is moved to a top corner. The narrower
// region leaves the character and lantern visible beside a reward.
func (l screenLayout) region(name string) dialog.Rect {
	x := 32.
	if name == "beside_hero" {
		x = 536
	}
	return dialog.Rect{X: x, Y: headerHeight + 24, W: wide - x - 32, H: high + l.extra - headerHeight - 48}
}

// Layout uses an absolute copy index only after binding the current
// page. A menu or deck over the forge has its own navigation state.
func (a *screens) dialoguePage(s dialog.Sheet, name string, count int) dialog.Page {
	s = s.Visible(a.available)
	index := a.page
	if name == "recipes" && a.panel != "" {
		index = a.parent.page
	}
	return s.Page(count, index)
}

// Resolve the anchor once for both the paint and hit areas. Layout data
// contains no commands and can be reused after each engine decision.
func (a *screens) dialogue(p pen, name string, count int) {
	s := a.kit.dialogues[name]
	page := a.dialoguePage(s, name, count)
	region := a.region(s.Anchor.Region)
	x, y, k := page.Place(s.Anchor, region)
	q := p.to(x, y).sized(k)
	theme := s.Theme()
	if a.layoutDemo != nil {
		a.layoutDemo.region = region
		a.layoutDemo.panel = dialog.Rect{X: x, Y: y, W: k * page.Width, H: k * page.Height}
	}
	q.dialogueFrame(page.Width, page.Height, accents[theme.Accent])
	a.focusing(p, func() {
		a.elements(q, page, theme)
		if name == "keep_one" && a.panel == "" {
			a.inspectCompact(p, page.Layout, x, y, k)
		}
		if page.Pages > 1 {
			a.pageLinks(q, page)
		}
	})
}

// Draw contextual help last so pointer focus can see the entire row.
func (a *screens) elements(q pen, page dialog.Page, theme dialog.Theme) {
	var help dialog.Cell
	for _, cell := range page.Cells {
		c, ok := page.Bind(cell)
		if !ok {
			continue
		}
		if c.Node.Value == "choice.help" {
			help = c
			continue
		}
		a.element(q, c, theme)
	}
	if help.Node != nil {
		a.element(q, help, theme)
	}
}

// Use the same clipped corners as the hand and the room frames. Thin
// inset rules keep the panel distinct from dark illustrations behind it.
func (p pen) dialogueFrame(w, h float64, accent color.RGBA) {
	p.notched(-8, 5, w+16, h+10, 36, faint(ink, .6))
	p.notched(0, 0, w, h, 30, boneDark)
	p.notched(4, 4, w-8, h-8, 28, trayFloor)
	p.notched(14, 14, w-28, h-28, 21, boneBlack)
	p.notched(16, 16, w-32, h-32, 20, ink)
	p.glow(w/2, 109, w*.43, 105, accent, .09)
	for _, y := range []float64{15, h - 15} {
		p.box(w/2-87, y-1, 174, 2, accent)
		p.diamond(w/2, y, 12, ink)
		p.diamond(w/2, y, 8, accent)
		p.diamond(w/2-92, y, 4, accent)
		p.diamond(w/2+92, y, 4, accent)
	}
}

// Prev/next, the counter and all buttons above them stay in place on
// a short final page. The active page comes from the clamped layout.
func (a *screens) pageLinks(p pen, page dialog.Page) {
	y, w := page.Height-69, page.Width
	if page.Number > 0 {
		a.link(p, "page", engine.ID(page.Number-1), w*.24, y, w*.31, "Previous")
	}
	p.write(label, 26, w/2, y, bone, middle, fmt.Sprintf("%d / %d", page.Number+1, page.Pages))
	if page.Number+1 < page.Pages {
		a.link(p, "page", engine.ID(page.Number+1), w*.76, y, w*.31, "Next")
	}
}

// Bind the template's names explicitly. A label or list position is never
// a command. The exact same offer ID supplies the preview and the button.
func (a *screens) dialogueText(c dialog.Cell) string {
	switch c.Node.Value {
	case "room.name":
		return a.view.Active.Name
	case "camp.heal":
		if a.view.Heal == 0 {
			return "You're at full health."
		}
		return fmt.Sprintf("Restore %d health.", a.view.Heal)
	case "price":
		return a.offerPrice()
	case "choice.help":
		return a.choiceHelp()
	case "reward.name":
		return a.view.Active.Prize
	case "reward.benefit":
		r := a.view.Active
		return strings.TrimSpace(r.Benefit+"\n"+r.Details) + note(r.NoRoom, engine.NoRoom) + note(r.NoSpot, engine.NoSpot)
	case "die.text":
		return a.dieText()
	case "carving.name":
		return a.carvingName()
	case "carving.effect":
		return a.view.Active.Details
	case "carving.help":
		return a.carvingHelp()
	case "detail.name", "detail.text":
		return a.pieceDetail(c.Node.Value)
	case "item.name":
		return a.view.Gear[c.Index].Name
	case "item.text":
		return a.view.Gear[c.Index].Text
	case "recipe.pair":
		m := a.view.Merges[c.Index]
		return a.pieceName(m.Left) + "   +   " + a.pieceName(m.Right)
	case "recipe.result":
		return "→ " + a.view.Merges[c.Index].Name
	case "left.name", "left.effect", "right.name", "right.effect", "result.name", "result.effect":
		return a.mergeText(c.Node.Value)
	case "offer.forecast":
		if cmd, ok := a.action("keep", a.view.Offers[c.Index].ID); ok {
			return engine.Incoming(a.forecast(cmd))
		}
		return ""
	}
	return c.Node.Text
}

func (a *screens) element(p pen, c dialog.Cell, theme dialog.Theme) {
	q := p.to(c.X+c.W/2, c.Y+c.H/2)
	switch c.Node.Kind {
	case "fire":
		a.fire(q, 0, 0, min(c.W/370, c.H/370))
	case "icon":
		size := min(c.W, c.H)
		q.emblem(c.Node.Value, size, accents[theme.Accent])
	case "card":
		a.portraitCell(q, c)
	case "die":
		a.dieCell(q, c)
	case "button":
		a.dialogueButton(q, c)
	case "slot", "grid", "backpack":
		a.container(q, c)
	default:
		size := q.dialogueWords(c, a.dialogueText(c), theme)
		if a.layoutDemo != nil {
			a.layoutDemo.checkSize(q, c, size, a.pixelWidth)
		}
	}
}

// A small badge sits beside text. Larger emblems get a faceted
// backing and the same corner glints as the surrounding frame.
func (p pen) emblem(name string, size float64, accent color.RGBA) {
	p.glow(0, 0, size*1.6, size*.85, accent, .23)
	if size > 110 {
		p.diamond(0, 0, size*.5, boneDark)
		p.diamond(0, 0, size*.47, trayFloor)
		for _, side := range []float64{-1, 1} {
			p.diamond(side*size*.52, 0, 7, accent)
			p.diamond(side*size*.66, 0, 4, accent)
		}
		size *= .63
	}
	p.symbol(name, 0, 0, size*.92, accent)
}

// Wrap first, then fit each line to protect the panel from a long
// unbroken name. Labels reserve their own space above the action.
func (p pen) dialogueWords(c dialog.Cell, s string, theme dialog.Theme) float64 {
	font, size, tint := plain, float64(theme.Text), bone
	switch c.Node.Kind {
	case "heading":
		font, size, tint = bold, float64(theme.Heading), cream
	case "caption":
		font, size, tint = label, float64(theme.Caption), accents[theme.Accent]
	}
	w := c.W - 12
	lines := p.kit.wrap(font, size, w, s)
	for size > 22 && float64(len(lines))*1.24*size > c.H {
		size -= 2
		lines = p.kit.wrap(font, size, w, s)
	}
	step := min(size*1.24, c.H/float64(len(lines)))
	size = min(size, step/1.2)
	smallest := size
	for i, line := range lines {
		y := (float64(i) - float64(len(lines)-1)/2) * step
		actual := p.fitWidth(font, size, w, line)
		smallest = min(smallest, actual)
		p.write(font, actual, 0, y, tint, middle, line)
	}
	return smallest
}

// A vertical layout uses smaller portraits. Use spare space beside its
// frame for a full-size inspection without covering any other choices.
func (a *screens) inspectCompact(p pen, plan dialog.Layout, x, y, k float64) {
	left, right := x, wide-(x+plan.Width*k)
	room := max(left, right)
	if room < 266 {
		return
	}
	center := pick(left >= right, left/2, wide-right/2)
	for _, c := range plan.Cells {
		if c.Node.Kind != "card" || c.H*k >= 300 {
			continue
		}
		card := a.view.Offers[c.Index]
		if a.inspecting(card.ID) {
			q := p.to(center, y+plan.Height*k/2).sized(min(1.5, (room-32)/228))
			q.to(-110, -152).cardPortrait(card)
			return
		}
	}
}

// Pointer inspection and keyboard focus refer to the same offer.
func (a *screens) inspecting(id engine.ID) bool {
	return a.highlighted("inspectOffer", id) || a.highlighted("keep", id) || a.highlighted("take", id)
}

// Hovering the artwork is an inspection. Only its explicit Keep button
// can settle the choice, even when two cards look exactly alike.
func (a *screens) offerPortrait(p pen, c dialog.Cell) {
	card := a.view.Offers[c.Index]
	k := min(c.W/236, c.H/308)
	q := p.sized(k).to(-110, -152)
	a.panelArea(q, "inspectOffer", card.ID, 0, 0, 220, 304)
	if a.inspecting(card.ID) {
		q.glow(110, 156, 159, 204, lamp, .47)
		q.notched(-6, 22, 232, 287, 10, candle)
	}
	q.cardPortrait(card)
}

// Map a semantic button to the exact visible object. Disabled controls
// keep a focus stop for inspection, but have no executable action.
func (a *screens) buttonTarget(c dialog.Cell) zone {
	b := c.Node.Binding()
	z := zone{kind: b.Kind}
	switch b.Target {
	case dialog.Room:
		z.id = a.view.Active.ID
	case dialog.Card:
		z.id = a.view.Deck[c.Index].ID
	case dialog.Offer:
		z.id = a.view.Offers[c.Index].ID
	case dialog.Recipe:
		z.id = engine.ID(c.Index)
	case dialog.Branch:
		z.id = engine.ID(c.Index + 1)
	}
	return z
}

func (a *screens) dialogueButton(p pen, c dialog.Cell) {
	z := a.buttonTarget(c)
	enabled := a.enabled(z)
	if c.Node.HideUnavailable && !enabled {
		return
	}
	size := a.paintButton(p, c, z, enabled)
	if a.layoutDemo != nil {
		a.layoutDemo.checkSize(p, c, size, a.pixelWidth)
	}
}

// Paint returns the fitted text size, which the preview checks.
func (a *screens) paintButton(p pen, c dialog.Cell, z zone, enabled bool) float64 {
	w, narrow := min(c.W-12, 460.), min(c.W, 370.)
	switch {
	case c.Node.Secondary && enabled:
		return a.link(p, z.kind, z.id, 0, 0, narrow, a.buttonText(z.kind, c.Node.Text))
	case c.Node.Secondary:
		return a.unavailable(p, z.id, narrow, c.Node.Text)
	case enabled:
		return a.button(p, z.kind, z.id, 0, 0, w, a.buttonText(z.kind, c.Node.Text))
	}
	a.panelArea(p, "disabled", z.id, -w/2, -c.H/2, w, c.H)
	p.notched(-w/2, -c.H/2, w, c.H, 12, pick(a.highlighted("disabled", z.id), boneDark, slate))
	return p.fitted(bold, 42, 0, 0, w-32, bone, middle, c.Node.Text)
}

func (a *screens) enabled(z zone) bool {
	switch z.kind {
	case "close", "back":
		return true
	case "turn":
		return len(a.view.Item(a.carry.id).Turns) > 1
	case "forge":
		_, ok := a.combineCommand(z.id)
		return ok
	}
	if required := dialog.Requirement(z.kind); required != "" {
		if z.id == 0 {
			return a.available(required)
		}
		_, ok := a.action(required, z.id)
		return ok
	}
	_, ok := a.commandFor(z)
	return ok
}

// Zero takes the rest of the reward and leaves the cards.
func (a *screens) claimCommand(place int) (engine.Command, bool) {
	for _, c := range a.choices {
		if c.Action == "claim" && c.Branch == place {
			return c, true
		}
	}
	return engine.Command{}, false
}

// Recheck the same command at activation as at paint time. A confirmation
// cannot silently substitute a different ingredient pair or deck copy.
func (a *screens) commandFor(z zone) (engine.Command, bool) {
	switch z.kind {
	case "branch":
		return a.branchCommand(int(z.id))
	case "combine":
		return a.currentPair()
	case "spot":
		return a.spot(z)
	case "carve", "bind":
		return a.spot(a.inspect)
	case "take", "none":
		return a.claimCommand(int(-z.id))
	}
	return a.action(z.kind, z.id)
}
