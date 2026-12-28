package main

import "math"

// bigButton has words on it, with its middle at x, y.
func (a *ui) bigButton(p pen, id string, x, y float64, means, words string, main bool, do func()) {
	const size, tall = 50.0, 96.0
	w := a.kit.width(bold, size, words) + 190
	c, on := pick(a.hot(id), slate, ink), bone
	if main {
		c, on = pick(a.hot(id), pale, lamp), ink
	} else {
		p.arrowed(x-w/2-6, y-tall/2-6, w+12, tall+12, 24, ridge)
	}
	p.arrowed(x-w/2, y-tall/2, w, tall, 21, c)
	p.symbol(means, x-w/2+66, y, 48, on)
	p.write(bold, size, x-w/2+112, y-1, on, left, words)
	a.zone(zone{id: id, x: x - w/2, y: y - tall/2, w: w, h: tall, do: do})
}

// smallButton is for something about one card, just under it.
func (a *ui) smallButton(p pen, id string, x, y float64, words string, do func(), t func() *tip) {
	const tall = 40.0
	w := a.kit.width(bold, 24, words) + 36
	p.notched(x-w/2, y-tall/2, w, tall, 9, pick(a.hot(id), pale, lamp))
	p.write(bold, 24, x, y, ink, middle, words)
	a.zone(zone{id: id, x: x - w/2, y: y - tall/2, w: w, h: tall, do: do, tip: t})
}

// A click outside the panel dismisses it. Register the panel itself
// above the backdrop so clicks between its controls stay inside.
func (a *ui) panel(p pen, b gridBox, shade, outer, inner float64, close func()) {
	a.veil(p, faint(ink, shade))
	a.everywhere("away", close)
	p.notched(b.x-6, b.y-6, b.w+12, b.h+12, outer, shadow)
	p.notched(b.x, b.y, b.w, b.h, inner, ink)
	a.zone(zone{id: "panel", x: b.x, y: b.y, w: b.w, h: b.h})
}

type gridBox struct{ x, y, w, h float64 }

// fit lays out a grid once. Single selections and spare copies use the
// same spacing and highlight, regardless of how many can be selected.
func (box gridBox) fit(n int) func(pen, int, bool) (float64, float64, float64) {
	across := 4
	var k, step float64
	for {
		step = box.w / float64(across)
		k = min(1, (step-18)/cardWide)
		if math.Ceil(float64(n)/float64(across))*(cardHigh*k+22) <= box.h {
			break
		}
		across++
	}
	return func(p pen, i int, chosen bool) (x, y, scale float64) {
		x, y = box.x+step*(float64(i%across)+.5), box.y+float64(i/across)*(cardHigh*k+22)
		if chosen {
			p.notched(x-cardWide*k/2-7, y-7, cardWide*k+14, cardHigh*k+14, 16, lamp)
		}
		return x, y, k
	}
}

// gridAt is where one of several things goes in rows. x is the middle, and y is the top.
func gridAt(i, n, across int, wideEach, top, tallEach float64) (x, y float64) {
	inRow := min(across, n-i/across*across)
	return wide/2 + (float64(i%across)-float64(inRow-1)/2)*wideEach, top + float64(i/across)*tallEach
}

// gridCard is a card you can press, with how many there are.
func (a *ui) gridCard(p pen, id string, f face, x, y, k float64, n int, t func() *tip, do func()) {
	q := p.to(x, y).sized(k)
	if n > 1 {
		q.to(9, 9).faded(.6).card(f)
	}
	if do != nil && a.hot(id) {
		q.silhouette(f, 10, lamp)
	}
	q.card(f)
	if n < 1 {
		q.silhouette(f, 0, faint(ink, .6))
	}
	if n > 1 {
		q.box(68, 278, 56, 46, ink)
		q.write(bold, 28, 96, 300, bone, middle, times(n))
	}
	z := zone{id: id, x: x - cardWide*k/2, y: y, w: cardWide * k, h: cardHigh * k, do: do, tip: t}
	a.zone(z)
	a.tagZones(z, f.Tags, x, y, k)
	if a.hot(id) {
		q.to(-cardWide/2, 0).tags(f, a.ptr.tag)
	}
}
