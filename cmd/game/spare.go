package main

import "image/color"

// Everything's placed on a stage that's as big as wide and high. A window can be taller than that, and then
// there's spare room above and below. The stage stays in the middle. What belongs at the top or bottom of the
// screen moves out to the real edge, and a few screens spread out to use the rest.

// spare is how much room there is above the stage. There's as much below it.
func (a *app) spare() float64 {
	if a.h == 0 {
		return 0
	}
	k, _, y := a.fit()
	return y / k
}

// shifted moves something up or down, along with where you press it.
func (a *app) shifted(p pen, by float64, draw func(pen)) {
	a.shift += by
	draw(p.to(0, by))
	a.shift -= by
}

// atTop and atBottom are for whatever belongs at the edge of the screen.
func (a *app) atTop(p pen, draw func(pen))    { a.shifted(p, -a.spare(), draw) }
func (a *app) atBottom(p pen, draw func(pen)) { a.shifted(p, a.spare(), draw) }

// backdrop is a picture behind everything. past is how far it goes over the edge of the stage. It's mirrored
// in any spare room, so whatever's painted on it carries on from where it stopped.
func (a *app) backdrop(p pen, name string, past float64) {
	img := a.kit.picture(name)
	if a.spare() > past {
		const lap = 2 // so there's no gap where they meet
		p.to(0, 2*(lap-past)).stretched(1, -1).picture(img, -past, -past, wide+2*past, high+2*past)
		p.to(0, 2*(high+past-lap)).stretched(1, -1).picture(img, -past, -past, wide+2*past, high+2*past)
	}
	p.picture(img, -past, -past, wide+2*past, high+2*past)
}

// veil is one colour over the whole screen.
func (a *app) veil(p pen, c color.RGBA) {
	s := 2*a.spare() + lift + 1 // the stage moves inside the window, and this still has to cover it
	p.box(0, -s, wide, high+2*s, c)
}

// everywhere is pressing anywhere that nothing else is.
func (a *app) everywhere(id string, do func()) {
	s := a.spare() + 1
	a.zone(zone{id: id, y: -s, w: wide, h: high + 2*s, do: do})
}
