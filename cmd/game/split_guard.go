package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
)

// splitPlate identifies the cut independently of the wearer. The original
// artwork is still used for ordinary Block, even in the same frame.
type splitPlate struct {
	picture, shader string
	side            int
}

// Cut once per side, then let the same cache as the cards supply smaller
// copies. Starting one scale down keeps the tiny rivets steady at rest.
func (k *kit) plate(src *ebiten.Image, key splitPlate, scale float64) *ebiten.Image {
	page := k.plates.get(key, func() *ebiten.Image {
		img := k.sized(src, .49)
		size := img.Bounds().Size()
		part := ownTexture(float64(size.X), float64(size.Y))
		part.DrawRectShader(size.X, size.Y, k.shaders[key.shader], &ebiten.DrawRectShaderOptions{
			Images: [4]*ebiten.Image{img}, Uniforms: map[string]any{"Side": float32(key.side)},
		})
		return part
	})
	return page.sized(scale / float64(page.sizes[0].Bounds().Dy()))
}

// The shield uses Block's growth curve. The pieces spring apart before
// full size, then draw in under the flag as the gain sign floats away.
type guardFrame struct {
	height, back, alpha        float64
	open, kick, pulse, elapsed float64
}

// Time the break from the most recent gain. A long-lived aura only
// repeats the gentle glimmer in its gap, never the burst or fragments.
func (o ailment) guardAt(now float64, still, hero bool) guardFrame {
	rest := pick(hero, 40., 27.)
	if still {
		return guardFrame{height: o.Size, back: rest, alpha: min(1, o.is*2), open: 1, elapsed: 1000}
	}
	t := now - o.since
	growth, seen := appears(min(.5, t/640))
	settle := look.Ease((t - 324) / 361)
	peak := pick(hero, 109., 99.)
	rest += (pick(hero, 66., 62.) - rest) * (1 - look.Ease((t-900)/360))
	elapsed := t - 116
	f := guardFrame{
		height: o.Size * (1.625*growth*(1-settle) + settle), back: peak + (rest-peak)*settle, alpha: seen,
		elapsed: elapsed, open: 1 - math.Pow(1-min(1, max(0, elapsed/155)), 3),
		kick:  math.Sin(math.Pi * min(1, max(0, elapsed/240))),
		pulse: math.Pow(.5+.5*math.Cos(2*math.Pi*(t-350)/o.Takes), 5),
	}
	if o.goal == 0 {
		f.alpha *= look.Ease(o.is * 2.5)
		f.height *= .91 + .09*o.is
	}
	return f
}

// Draw the two halves from one upright anchor. Opposite offsets leave
// the broken crossbar and the glowing edge visible at combat scale.
func (f guardFrame) draw(p pen, each ailment) {
	src := p.kit.picture("effects/" + each.Picture)
	if src == nil {
		return
	}
	p = p.faded(f.alpha)
	h := f.height
	w := h * float64(src.Bounds().Dx()) / float64(src.Bounds().Dy())
	p.glow(0, -.053*h, h*.52, h*.5, hex(each.Colour), .25+.19*f.pulse+.36*f.kick)
	gap := (.078+.012*f.pulse)*f.open + .016*f.kick
	lean := f.open*(3+.8*f.pulse) + f.kick*3.1
	for _, side := range []int{-1, 1} {
		s := float64(side)
		q := p.to(s*h*gap, h*s*(-.013*f.open-.016*f.kick)).turned(s * lean)
		img := p.kit.plate(src, splitPlate{each.Picture, each.Split, side}, h*p.grain())
		q.picture(img, -w/2, -h/2, w, h)
	}
	f.scatter(p, each.Size)
}

// Flash along the fault, then throw seven chips sideways. Their size
// and trajectory use the original impact scale while the plates settle.
func (f guardFrame) scatter(p pen, size float64) {
	if f.elapsed < 0 || f.elapsed > 610 {
		return
	}
	if f.kick > .001 {
		q := p.faded(f.kick * f.kick).sized(f.height / 300)
		q.shape(hex("#ffb86a"), 28, -135, -12, -21, 32, 4, -38, 96, 6, 7, -32, -10)
		q.shape(hex("#fff2c1"), 17, -91, -20, -16, 25, 3, -18, 57, 13, 6, -25, -14)
		q.glow(0, -14, 88, 116, hex("#ff9c51"), .67)
	}
	for i := range 7 {
		n := float64(i)
		u := (f.elapsed - 12*math.Mod(3*n, 5)) / 550
		if u <= 0 || u >= 1 {
			continue
		}
		s := float64(1 - 2*(i%2))
		a := .28 + .55*math.Abs(math.Sin(n*1.7+.3))
		x := s * size * 1.7 * (.035 + (.45+.42*a)*u)
		y := size * 1.7 * (-.26 + .055*n - (.38+.21*math.Cos(n*2.4))*u + .88*u*u)
		q := p.faded(1-look.Ease((u-.44)/.54)).to(x, y).turned(83*n + s*330*u).sized((1 - .4*u) * a)
		q.shape(ink, -12, -5, 6, -9, 4, 3, -1, 8)
		q.shape(hex("#475667"), -10, -4, 5, -7, 3, 2, -1, 6)
		q.shape(hex("#c7c9c6"), -7, -3, 1, -6, 3, -1, -3, 1)
	}
}
