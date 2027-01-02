package main

import (
	"fmt"
	"image/color"
	"strings"

	"knifedrop/engine"
	"knifedrop/look"
)

// The top and any Lantern reveal share the same centre on the table.
func stackX(i int) float64 { return 960 + 554*float64(i-1) }

const (
	headerHeight = 61.
	roomWidth    = 500.
	// The candle bases meet the floor here in the background.
	tableFloor  = 918.
	roomRim     = 4.
	insideWidth = roomWidth - 2*roomRim
)

// Grow the piles together in the space between the bars. Stop before
// the outer cards and their lifted previews crowd the window edges.
func (l screenLayout) stacksPen(p pen) pen {
	// Local bounds include the glow above the face and the Below link.
	const top, bottom = 101., 918.
	gap := beltTop + l.extra - headerHeight
	scale := min(1.1, gap/(bottom-top))
	return p.to(wide/2, headerHeight+gap/2).sized(scale).to(-wide/2, -(top+bottom)/2)
}

func (a *screens) table(p pen) {
	// Keep the painted candles just above the belt, clear of the icons.
	a.backdrop(p.stretched(1, (beltTop+a.extra)/tableFloor), "stacks/table", 0)
	piles := a.stacksPen(p)
	for i, r := range a.view.Stacks {
		a.pile(piles, stackX(i), i, r)
	}
	if a.motion != nil {
		a.moveCard(p)
	}
	a.hud(p)
	a.belt(p.to(0, a.extra))
}

// The Hook pulls the incoming card from behind the previous top. Draw
// that top in place until the moving card covers it.
func (a *screens) pile(p pen, x float64, i int, r engine.Room) {
	if a.moving(i) && a.motion.kind == pullForward {
		r = a.motion.previous
	}
	if r.ID == 0 {
		p.write(label, 31, x, 500, fog, middle, "Empty")
		return
	}
	q := p.to(x-250, 146)
	if !a.roomTarget(r.ID) {
		q = q.shaded(.55)
	} else {
		a.panelArea(q, "enter", r.ID, 0, 0, 500, 666)
	}
	q.backs(r.Count)
	a.room(q, r, false)
	if !a.moving(i) {
		a.roomControls(q, i, r)
	}
}

// A preview, a panel or a moving card cannot accept a room action.
func (a *screens) roomHovered(id engine.ID) bool {
	z := a.under()
	return a.panel == "" && z.kind == "enter" && z.id == id
}

// The ink outline is also the inner boundary of the hover light.
func roomFrame() [16]float64 {
	return notchPoints(-5, -5, roomWidth+10, 676, 25)
}

// Read the area and health together. Keep the inventory target next to
// them as either label grows, leaving the centre free for actual stakes.
func (a *screens) hud(p pen) {
	v := a.view
	p.box(0, 0, wide, headerHeight, faint(ink, .72))
	const leftEdge, nameWidth, healthWidth = 41., 380., 149.
	p.fitted(bold, 30, leftEdge, 31, nameWidth, bone, left, v.Chapter)
	end := leftEdge + min(nameWidth, p.kit.width(bold, 30, v.Chapter))
	p.write(bold, 30, end+26, 31, bone, middle, "·")
	p.symbol("heart", end+68, 32, 35, rose)
	hp := fmt.Sprintf("%d/%d", v.HP, v.MaxHP)
	p.fitted(bold, 30, end+95, 31, healthWidth, cream, left, hp)
	bag := end + 95 + min(healthWidth, p.kit.width(bold, 30, hp)) + 49
	a.area("gear", 0, bag-32, 0, 64, headerHeight)
	p.symbol("bag", bag, 31, 35, pick(a.under().kind == "gear", lamp, bone))
	if v.MaxThreat > 0 {
		p.fitted(label, 25, wide/2, 31, 372, candle, middle, fmt.Sprintf("Threat %d/%d   ·   %s", v.Threat, v.MaxThreat, engine.Count(v.Coins, "coin")))
	}
	if a.available("upgrade") {
		a.link(p, "deck", 0, 1334, 31, 277, fmt.Sprintf("Upgrade   ·   %d", v.Upgrades))
	}
	a.belongings(p)
}

type roomStyle struct {
	edge, ribbon, aura     color.RGBA
	background, icon, verb string
}

var styles = map[string]roomStyle{
	"shop":    {coinGood, shopRibbon, candle, "treasure", "vault", "Browse"},
	"smith":   {candle, shopRibbon, candle, "treasure", "items", "Visit forge"},
	"bargain": {rose, eventRibbon, eventGlow, "event", "threat", "See terms"},
	"fight":   {rose, fightRibbon, red, "fight", "damage", "Fight"},
	"boss":    {stackPurple, eliteRibbon, violet, "elite", "elite", "Face boss"},
	"chest":   {aqua, prizeRibbon, prizeGlow, "treasure", "vault", "Open"},
	"portal":  {stackPurple, eliteRibbon, violet, "elite", "then", "Enter portal"},
	"camp":    {candle, shopRibbon, candle, "event", "camp", "Visit camp"},
	"event":   {coinGood, eventRibbon, eventGlow, "event", "unknown", "Inspect"},
}

// A peek shows the same public face without offering a room action.
func (a *screens) room(p pen, c engine.Room, preview bool) {
	tone := styles[c.Kind]
	path := roomFrame()
	p.shape(ink, path[:]...)
	p.notched(0, 0, roomWidth, 666, 20, tone.edge)
	p.notched(roomRim, roomRim, insideWidth, 666-2*roomRim, 17, stackInk)
	a.roomArt(p.to(10, 10).portrait(480, 360), c, tone)
	p.trimRoomArt(tone.edge)
	p.notched(23, 24, 174, 51, 8, faint(ink, .92))
	p.symbol(tone.icon, 52, 50, 32, tone.edge)
	p.fitted(label, 23, 80, 50, 103, tone.edge, left, strings.ToUpper(c.Kind))
	// Only the picture has a dark inset. The banner meets the rim on both sides.
	p.box(roomRim, 370, insideWidth, 79, tone.ribbon)
	p.box(roomRim, 370, insideWidth, 2, tone.edge)
	p.box(roomRim, 447, insideWidth, 2, tone.edge)
	p.fitted(bold, 41, 250, 408, 416, cream, middle, c.Name)
	p.diamond(36, 410, 7, tone.edge)
	p.diamond(464, 410, 7, tone.edge)
	p.fittedParagraph(27, 250, 466, 442, 65, cream, c.Text)
	p.fittedParagraph(25, 250, 526, 448, 50, candle, roomDetail(c))
	p.warnings(warnings(c))
	if preview {
		p.notched(21, 582, 458, 64, 13, trayFloor)
		p.fitted(label, 29, 250, 612, 410, candle, middle, "Click to put back")
		return
	}
	a.stackAction(p, tone, c.ID)
}

type warning struct{ sign, text string }

// Warnings say that you couldn't use what's in a room.
func warnings(c engine.Room) (all []warning) {
	if c.NoRoom {
		all = append(all, warning{"bag", "Won’t fit"})
	}
	if c.NoSpot {
		all = append(all, warning{"die", "No spot"})
	}
	return all
}

// They're under the kind of room, clear of the controls on the right.
func (p pen) warnings(all []warning) {
	y := 82.
	for _, w := range all {
		p.notched(23, y, 174, 51, 8, faint(ink, .92))
		p.symbol(w.sign, 52, y+26, 30, candle)
		p.fitted(label, 23, 80, y+26, 107, candle, left, w.text)
		y += 58
	}
}

// Keep the illustration six units inside the coloured rim, including
// along its diagonal cuts. Finish both corners after all the art layers
// so moving actors, fire and the captured Lantern face share the trim.
func (p pen) trimRoomArt(edge color.RGBA) {
	for _, q := range [...]pen{p, p.to(roomWidth, 0).stretched(-1, 1)} {
		// Overlap the diagonal strips. End each in its own solid colour
		// so anti-aliasing the ends cannot leave a seam across the rim.
		q.shape(stackInk, 6, 12, 12, 6, 28, 6, 6, 28)
		q.shape(edge, 2, 16, 16, 2, 23, 2, 2, 23)
		q.shape(ink, 0, 16, 16, 0, 20, 0, 0, 20)
	}
}

func (a *screens) roomArt(p pen, c engine.Room, t roomStyle) {
	p.picture(a.kit.picture("stacks/back/"+t.background), 0, 0, 480, 360)
	for i, id := range c.Team {
		who := a.kit.puppet(id)
		x := 240 + (float64(i)-float64(len(c.Team)-1)/2)*418/float64(len(c.Team))
		h := min(360*look.Tall/max(who.Head(), 250.), 445.)
		p.puppet(who, a.breathing(id, i), x, 392, h)
	}
	if len(c.Team) > 0 {
		return
	}
	if c.Kind == "portal" {
		p.picture(a.kit.picture("doors/"+a.view.Hall), 44, 8, 392, 514)
		return
	}
	if c.Kind == "camp" {
		a.fire(p, 240, 213, .77)
		return
	}
	if c.Kind == "bargain" || c.Kind == "event" {
		p.picture(a.kit.picture("stops/echo"), 39, 42, 402, 302)
		return
	}
	a.stockArt(p, c, t)
}
func (a *screens) stockArt(p pen, c engine.Room, t roomStyle) {
	if c.Kind == "smith" {
		p.symbol(t.icon, 240, 190, 192, candle)
		return
	}
	key := pick(c.Kind == "shop", "merchant", c.Kind)
	if img := a.kit.picture("stacks/" + key); img != nil {
		p.picture(img, 0, 0, 480, 360)
		return
	}
	p.symbol(t.icon, 240, 200, 180, cream)
}

// Tilt only the backs. The upright face stays aligned with its hit zones.
func (p pen) backs(n int) {
	for i := min(n-1, 3); i > 0; i-- {
		j := float64(i)
		q := p.to(250, 333+12*j).turned(pick(i%2 == 0, -3., 2.)).to(-250, -333)
		q.notched(-5, -5, 510, 676, 28, ink)
		q.notched(0, 0, 500, 666, 24, ridge)
		q.notched(3, 3, 494, 660, 21, trayFloor)
		q.notched(10, 10, 480, 646, 17, boneBlack)
		q.notched(13, 13, 474, 640, 14, cardFace)
		for k := -2; k <= 2; k++ {
			q.diamond(250+float64(k)*42, 638, 9, boneBlack)
		}
	}
}

// The action shares the title ribbon. Hover feedback belongs to the whole face.
func (a *screens) stackAction(p pen, tone roomStyle, id engine.ID) {
	p.notched(21, 582, 458, 64, 13, tone.ribbon)
	if !a.roomTarget(id) {
		p.write(label, 29, 250, 612, bone, middle, "Unavailable")
		return
	}
	if a.tools.aiming {
		item := a.item(a.tools.id)
		verb := "Use " + item.Name
		line := min(348., p.kit.width(bold, 34, verb))
		p.itemIcon(item, 250-line/2-20, 614, 54)
		p.fitted(bold, 34, 280, 612, line, cream, middle, verb)
		return
	}
	line := min(348., p.kit.width(bold, 34, tone.verb))
	p.symbol(tone.icon, 250-line/2-20, 614, 33, cream)
	p.fitted(bold, 34, 274, 612, line, cream, middle, tone.verb)
}
