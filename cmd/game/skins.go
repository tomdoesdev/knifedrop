package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Some effects are on someone's own picture, such as light sliding across them. The shader gets
// how they look right now, so it follows whatever pose they're in and stops at their edge.

// skins draws every effect that's on this person's picture. They've just been drawn.
func (a *playfield) skins(p pen, who *actor, tall float64) {
	for _, f := range a.flares {
		if t := (a.now - f.since) / f.Takes; f.Skin && a.people[f.on] == who && t >= 0 && t <= 1 {
			q, t := p.stilled(t, a.prefs.Still)
			q.standing(who, floor, tall, a.now).skin(f, who, tall, t)
		}
	}
}

// skin draws one, from the middle of someone's feet.
func (p pen) skin(f flare, who *actor, tall, t float64) {
	// Some people are wider than they're tall, so there's room to spare on every side.
	const around, above, below = 1.1, 1.3, .3
	corners := [][2]float64{{-around, -above}, {around, -above}, {around, below}, {-around, below}}
	left, top, right, bottom := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range corners {
		x, y := p.m.Apply(c[0]*tall, c[1]*tall)
		left, top, right, bottom = min(left, x), min(top, y), max(right, x), max(bottom, y)
	}
	from := p.kit.reflecting(right-left, bottom-top)
	q := p
	q.on, q.alpha, q.shade = from, 1, 0
	q.m.Translate(-left, -top)
	q.puppet(who.puppet, who.pose, 0, 0, tall)

	tint := p.scale(hex(f.Colour))
	var box []ebiten.Vertex
	for _, c := range corners {
		x, y := p.m.Apply(c[0]*tall, c[1]*tall)
		along, down := c[0]/1.1+.5, (c[1]+.5)/.55 // someone's usually inside 0 to 1, and -1 to 1
		box = append(box, ebiten.Vertex{
			DstX: float32(x), DstY: float32(y), SrcX: float32(x - left), SrcY: float32(y - top),
			ColorR: tint.R(), ColorG: tint.G(), ColorB: tint.B(), ColorA: tint.A(),
			Custom0: float32(pick(f.flip, 1-along, along)), Custom1: float32(down), Custom2: float32(t), Custom3: float32(f.seed),
		})
	}
	p.on.DrawTrianglesShader32(box, []uint32{0, 1, 2, 0, 2, 3}, p.kit.shaders[f.Shader], &ebiten.DrawTrianglesShaderOptions{Images: [4]*ebiten.Image{from}})
}

// reflecting is an empty picture that's at least this big. It's only made when something needs it.
func (k *kit) reflecting(w, h float64) *ebiten.Image {
	if k.mirror != nil {
		if size := k.mirror.Bounds().Size(); float64(size.X) >= w && float64(size.Y) >= h {
			k.mirror.Clear()
			return k.mirror
		}
		k.mirror.Deallocate()
	}
	k.mirror = ownTexture(math.Ceil(w), math.Ceil(h))
	return k.mirror
}
