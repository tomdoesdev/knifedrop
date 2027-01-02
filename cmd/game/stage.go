package main

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/engine"
	"knifedrop/look"
)

// Where the knives hang on the first screen, and how big they are.
var hanging = [][3]float64{{620, 250, 1.5}, {800, 170, 1.05}, {975, 330, 2.1}, {1150, 210, 1.25}, {1320, 280, 1.7}, {1480, 150, .95}, {1640, 235, 1.35}, {1780, 170, 1}}

const ground850 = 856.0 // where the floor is on these screens

func (a *screens) cell(p pen, dark float64) {
	a.backdrop(p, "halls/title", 8)
	a.lamplight(p, 96, 262, 1)
	a.veil(p, faint(ink, dark))
}

// posed is anyone standing about on a screen that isn't part of a run.
func (a *stage) posed(p pen, id string, x, floor, tall float64) {
	p.puppet(a.kit.puppet(id), a.breathing(id, len(id)), x, floor, tall)
}

// breathing is someone standing about. Everyone's at a different moment.
func (a *stage) breathing(id string, n int) look.Turns {
	who := a.kit.puppet(id)
	clip := who.Moves.Clips["idle"]
	if len(clip) == 0 {
		return look.Turns{}
	}
	end := who.Pose(clip[len(clip)-1].Pose)
	return who.At(clip, end, math.Mod(a.idling()+float64(n)*433, clip.Takes()))
}

func (a *stage) lamplight(p pen, x, y, size float64) { a.lantern(p, x, y, size, 1) }

// lantern is a lamp hanging from the ceiling. It gives no light at 0, and all of it at 1.
func (a *stage) lantern(p pen, x, y, size, light float64) {
	far := size * a.flicker()
	p.glow(x, y, 640*far, 640*far, ember, .42*light)
	p.glow(x, y, 250*far, 250*far, pale, .55*light)
	swing := p.shaded(.8*(1-light)).to(x, y-420*size)
	swing = swing.turned(a.dawdle(1.1, 1300))
	swing.box(-4*size, -1000, 8*size, 1004, ink) // more cord, for a tall window
	swing.sized(size).picture(a.kit.picture("stops/lamp"), -60, 0, 120, 500)
}

// flicker is how far a flame's light reaches now, next to how far it usually does.
func (a *stage) flicker() float64 {
	return 1 + a.dawdle(.05, 190) + a.dawdle(.03, 71)
}

func (a *stage) dawdle(by, pace float64) float64 {
	return by * math.Sin(a.idling()/pace)
}

// Idling is the clock for whatever never ends, such as breathing and lamps. It
// can stand still, so that the same moves give the same picture.
func (a *stage) idling() float64 { return pick(a.calm, 0, a.now) }

func (a *stage) backdrop(p pen, key string, past float64) {
	p.picture(a.kit.picture(key), -past, -past, wide+2*past, high+2*past)
}

// Dim the whole window, including the strip below the stage.
func (a *screens) veil(p pen, c color.RGBA) { p.box(0, 0, wide, high+a.extra, c) }

// Clip artwork to each stack's illustrated area.
func (p pen) portrait(w, h float64) pen {
	x, y := p.m.Apply(0, 0)
	u, v := p.m.Apply(w, h)
	clip := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(u)), int(math.Ceil(v)))
	p.on = p.on.SubImage(clip).(*ebiten.Image)
	return p
}

func (a *app) title(p pen) {
	a.cell(p, .15)
	for i, k := range hanging {
		x, y, s := k[0], k[1], k[2]
		q := p.to(x, 0).turned(1.4 * math.Sin(a.idling()/1100+float64(i)*1.7))
		q.box(-2, -10, 4, y-26*s+10, faint(bone, .45))
		q.symbol("damage", 0, y+22*s, 104*s, pick(s > 1.4, red, steel))
	}
	a.posed(p, a.content.Portrait(a.start()), 330, ground850, 400)
	p.write(bold, 225, 560, 562, ink, left, "Knifedrop")
	p.write(bold, 225, 560, 548, bone, left, "Knifedrop")
	a.link(p, "origin", 0, 1060, 726, 790, "New run   ·   "+a.content.Title(a.start())+"    ›")
	x := 820.
	if a.slot.saved != nil || a.slot.recoverable() {
		a.button(p, "continue", 0, 800, 856, 390, pick(a.slot.recoverable(), "Recover earlier", "Continue"))
		x = 1230
	}
	a.button(p, "new", 0, x, 856, 405, "Wake up")
	p.arrowed(x+230, 808, 130, 96, 21, ink)
	a.menuButton(p, x+295, 856)
	p.write(label, 26, 960, 990, rose, middle, a.slot.warning)
	a.unlocked(p, 1035) // an imported win may have just unlocked a chapter
}

func (a *app) unlocked(p pen, y float64) {
	if a.slot.Slot != nil && a.slot.Unlocked != "" {
		p.fitted(bold, 45, 960, y, 1320, candle, middle, "Chapter unlocked · "+a.slot.Unlocked)
	}
}

// The preview uses the final label size, including space for the arrow.
func (a *screens) button(p pen, kind string, id engine.ID, x, y, w float64, name string) float64 {
	a.panelArea(p, kind, id, x-w/2, y-48, w, 96)
	p.arrowed(x-w/2, y-48, w, 96, 21, pick(a.highlighted(kind, id), candle, lamp))
	p.symbol("then", x-w/2+63, y, 37, ink)
	return p.fitted(bold, 52, x+24, y, w-126, ink, middle, name)
}
