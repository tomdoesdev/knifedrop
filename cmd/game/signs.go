package main

import (
	"fmt"
	"image/color"
	"strings"

	"knifedrop/sim"
)

// ground is what signs are drawn on, which decides their colours.
type ground struct {
	paper bool        // bone, instead of dark stone
	all   *color.RGBA // everything in one colour, on something bright
	up    bool        // the numbers are better than usual
}

var (
	onDark  = ground{}
	onPaper = ground{paper: true}
)

func onlyIn(c color.RGBA) ground { return ground{all: &c} }

func (k *kit) colour(means string, on ground) color.RGBA {
	if on.all != nil {
		return *on.all
	}
	return k.look.Tone(means).On(on.paper)
}

// symbol draws the picture for a meaning, in a box with its middle at x, y.
func (p pen) symbol(means string, x, y, size float64, c color.RGBA) {
	img := p.kit.picture("symbols/" + means)
	if img == nil {
		p.write(label, size*.4, x, y, c, middle, strings.ReplaceAll(means, "_", " "))
		return
	}
	s := size * 72 / 64 // there's a little room left around the edge
	p.tinted(img, x-s/2, y-s/2, s, s, c)
}

// How much of its size each thing in a line takes up.
const (
	coinWide = 1.24
	thenWide = .5
	between  = .14
)

func isJoiner(means string) bool { return means == sim.SignThen || means == sim.SignOr }

func (k *kit) signWidth(s sim.Sign, size float64) float64 {
	switch {
	case s.Coin:
		return size * (coinWide + .12)
	case isJoiner(s.Means):
		return size * (thenWide + .16)
	}
	w := size
	if n := number(s); n != "" {
		w += k.width(bold, size*.92, n) + size*.05
	}
	if s.Times > 1 {
		w += k.width(bold, size*.66, times(s.Times)) + size*.05
	}
	return w
}

func number(s sim.Sign) string { return strings.Replace(s.Number(), "-", "−", 1) }
func times(n int) string       { return fmt.Sprintf("×%d", n) }

func (k *kit) signsWidth(line sim.Signs, size float64) float64 {
	w := -size * between
	for _, s := range line {
		w += k.signWidth(s, size) + size*between
	}
	return max(0, w)
}

// signs draws a line of them with its middle at y, and says how wide it was.
func (p pen) signs(line sim.Signs, x, y, size float64, a align, on ground) float64 {
	w := p.kit.signsWidth(line, size)
	x -= w * float64(a) / 2
	for _, s := range line {
		p.sign(s, x, y, size, on)
		x += p.kit.signWidth(s, size) + size*between
	}
	return w
}

// fittedSigns makes them smaller if there isn't room.
func (p pen) fittedSigns(line sim.Signs, x, y, size, room float64, a align, on ground) {
	if w := p.kit.signsWidth(line, size); w > room {
		size *= room / w
	}
	p.signs(line, x, y, size, a, on)
}

// sign draws one, starting from its left edge.
func (p pen) sign(s sim.Sign, x, y, size float64, on ground) {
	if s.Coin {
		p.coin(s, x+size*(coinWide+.12)/2, y, size)
		return
	}
	c := p.kit.colour(s.Means, on)
	if isJoiner(s.Means) {
		p.faded(.75).symbol(s.Means, x+size*(thenWide+.16)/2, y, size*thenWide, c)
		return
	}
	if n := number(s); n != "" {
		p.write(bold, size*.92, x, y, p.numbered(c, on), left, n)
		x += p.kit.width(bold, size*.92, n) + size*.05
	}
	p.symbol(s.Means, x+size/2, y, size, c)
	if s.Times > 1 {
		p.write(bold, size*.66, x+size*1.03, y+size*.14, c, left, times(s.Times))
	}
}

func (p pen) numbered(c color.RGBA, on ground) color.RGBA {
	if on.up {
		return p.kit.look.Tone("heal").On(on.paper)
	}
	return c
}

// coin is something that stays on someone. The edge says if it's good for them.
func (p pen) coin(s sim.Sign, x, y, size float64) {
	r, rim, fill := size*coinWide/2, red, hex("#ffd9d0")
	if s.Good {
		rim, fill = blue, hex("#dcefff")
	}
	p.dot(x, y, r+size*.07, rim)
	p.dot(x, y, r, ink)
	if img := p.kit.picture("coins/" + s.Means); img != nil {
		in := size * .74 * 72 / 64
		p.tinted(img, x-in/2, y-in/2, in, in, fill)
	} else {
		p.symbol("memory", x, y, size*.7, fill) // it's from something you remember
	}
	for i := range min(s.Turns, 5) {
		p.lasting(x+(float64(i)-float64(min(s.Turns, 5)-1)/2)*size*.21, y-r-size*.02, size*.11)
	}
	if s.N > 0 {
		p.tag(x+r*.86, y+r*.72, size*.5, rim, number(s))
	}
}

// lasting is one more turn.
func (p pen) lasting(x, y, r float64) {
	p.diamond(x, y, r*1.45, ink)
	p.diamond(x, y, r, bone)
}

// tag is a small number on a coloured pill.
func (p pen) tag(x, y, size float64, c color.RGBA, s string) {
	w := max(size*1.35, p.kit.width(bold, size, s)+size*.55)
	p.notched(x-w/2, y-size*.62, w, size*1.24, size*.36, c)
	p.write(bold, size, x, y, ink, middle, s)
}
