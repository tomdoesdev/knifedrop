package main

import (
	"fmt"
	"image/color"
	"slices"

	"knifedrop/player"
	"knifedrop/sim"
)

// All space is in the game's logical viewport. Reserve the side rails
// before fitting rooms so changing either dimension needs no new offsets.
type stairLayout struct {
	cols, rows            int
	cx, top, dx, dy, w, h float64
}

func layoutStair(cols, rows int, spare float64) stairLayout {
	const l, r = 284., wide - 468.
	top, bottom := 155-spare, high-134+spare
	dx, dy := (r-l)/float64(cols), (bottom-top)/float64(rows)
	w, h := min(dx*.945, dy*1.68), min(dy*.86, dx*.71)
	return stairLayout{cols, rows, (l + r) / 2, top, dx, dy, w, h}
}

// One rectangle for art, hit testing, preview links and slide endpoints.
// Centre is geometric, including when there is no middle column.
func (g stairLayout) slot(n int) zone {
	row, col := (n-1)/g.cols, (n-1)%g.cols
	return zone{id: stairID(n), x: g.cx + (float64(col)-float64(g.cols-1)/2)*g.dx - g.w/2,
		y: g.top + (float64(g.rows-row)-.5)*g.dy - g.h/2, w: g.w, h: g.h}
}

func (a *stairScene) draw(p pen) {
	r := a.view.Row
	g := layoutStair(r.Wide, r.Floors, a.spare())
	a.backdrop(p, "halls/stone", 8)
	a.veil(p, faint(ink, .58))
	p.glow(g.cx, 590, 780, 670, slate, .33)
	a.everywhere("stone", a.letGo)
	a.climbed(p, g)
	p.puppet(a.you().puppet, a.you().pose, g.cx, 1058+a.spare(), 112)
	p.symbol(sim.SignGoingDown, g.cx-93, 106-a.spare(), 41, lamp)
	p.fitted(bold, 33, g.cx+17, 106-a.spare(), 156, pale, middle, "Stairs")
	for row := range g.rows {
		a.stairRow(p, g, row)
	}
	a.stairHand(p)
	a.stairReport(p)
	a.gearButton(p)
	a.topBar(p)
}

// climbed is a line up through the rooms you've picked, as far as the row you're choosing from. It
// stops there, so that it doesn't look like a way on.
func (a *stairScene) climbed(p pen, g stairLayout) {
	top := 123 - a.spare()
	if done := len(a.view.Row.Stair.Picks); done < g.rows {
		z := g.slot(done*g.cols + 1)
		top = z.y + z.h
	}
	p.box(g.cx-2, top, 4, 967+a.spare()-top, slate)
}

// Only the last edited row moves. On undo the displaced slot is restored
// as the selected card returns from the centre.
func (a *stairScene) stairRow(p pen, g stairLayout, row int) {
	r := a.view.Row
	if m := a.stair.slide; m != nil && m.row == row {
		a.slidingRow(p, g, m)
		return
	}
	if row < len(r.Stair.Picks) {
		a.chosenRow(p, g, row)
		return
	}
	for j := range g.cols {
		a.stairSlot(p, g, row*g.cols+j+1)
	}
}

// slidingRow uses the accepted copy during the reverse transition too.
func (a *stairScene) slidingRow(p pen, g stairLayout, m *stairSlide) {
	row, r := m.row, a.view.Row
	t := pick(m.reverse, 1-m.amount, m.amount)
	for j := range g.cols {
		n := row*g.cols + j + 1
		if n != m.slot || m.reverse && r.Places[n-1].Card.Num != m.card.Num {
			a.stairFace(p.faded(1-t), g.slot(n), *r.Places[n-1].Card, slate, a.stair.lightAt(n))
		}
	}
	z := g.slot(m.slot)
	z.x += (g.cx - z.w/2 - z.x) * t
	a.stairFace(p, z, m.card, slate, litOpen+(litRoute-litOpen)*t)
}

func (a *stairScene) chosenRow(p pen, g stairLayout, row int) {
	r := a.view.Row
	n := r.Stair.Picks[row].Place
	z, c := g.slot(n), *r.Places[n-1].Card
	z.x = g.cx - z.w/2
	a.stairFace(p, z, c, slate, litRoute)
	z.tip = func() *tip { return a.aboutRowCard(c) }
	a.zone(z)
	if extra := r.Stair.Extras[row]; extra != nil {
		p.symbol("fang", z.x+z.w+32, z.y+z.h/2, 34, rose)
		p.fitted(label, 24, z.x+z.w+58, z.y+z.h/2, 215, rose, left, "+ "+extra.Name)
	}
	for _, step := range r.Ahead.Route {
		if step.Row == row+1 && step.Span == 2 {
			x, y := z.x-20, z.y+z.h/2
			p.box(x, y, 4, g.dy, lamp)
			p.box(x, y, 13, 4, lamp)
			p.box(x, y+g.dy, 13, 4, lamp)
		}
	}
}

// pointed is the room you'd go to next if you picked now, or 0. A locked one doesn't count.
func (a *stairScene) pointed() int {
	if _, ok := a.view.Row.Stair.Action(a.stair.focus, a.carrying); ok {
		return a.stair.focus
	}
	return 0
}

// How well lit each room is. You can go to the bright ones, and the rest are in shadow. Point at
// a room and the ones it leads to light up as well, while everything else gets darker.
const (
	litOpen   = 1.0
	litOther  = .6  // you could still go here instead of where you're pointing
	litRoute  = .72 // you've picked it already
	litLater  = .5
	litBeyond = .28 // you couldn't go here next from where you're pointing
	litLocked = .14
)

func (a *stairScene) lightOn(n int) float64 {
	r, at := a.view.Row, a.pointed()
	if _, ok := r.Stair.Action(n, a.carrying); ok {
		return pick(at == 0 || at == n, litOpen, litOther)
	}
	switch {
	case (n-1)/r.Wide == len(r.Stair.Picks):
		return litLocked
	case at == 0:
		return litLater
	case slices.Contains(r.Stair.Links[at-1], n):
		return litOpen
	}
	return litBeyond
}

func (a *stairScene) stairSlot(p pen, g stairLayout, n int) {
	r := a.view.Row
	c, z := *r.Places[n-1].Card, g.slot(n)
	cmd, ok := r.Stair.Action(n, a.carrying)
	light := a.stair.lightAt(n)
	if ok {
		p.glow(z.x+z.w/2, z.y+z.h/2, z.w*.72, z.h*.86, lamp, .5*light)
	}
	q := p.to(z.x+z.w/2, z.y+z.h/2).sized(1+a.stair.roomAt(n).raised*.06).to(-z.w/2, -z.h/2)
	at := zone{w: z.w, h: z.h}
	a.stairFace(q, at, c, pick(a.pointed() == n, cream, slate), light)
	if ok && a.carrying != 0 {
		word := pick(cmd.Kind == sim.ForceSlot, "Force", "Replace")
		q.notched(z.w-94, 0, 94, 32, 6, pick(cmd.Kind == sim.ForceSlot, rose, lamp))
		q.write(label, 21, z.w-47, 16, ink, middle, word)
	}
	if !ok && (n-1)/g.cols == len(r.Stair.Picks) {
		q.symbol(sim.SignLocking, z.w/2, z.h*.4, 34, fog)
	}
	z.tip = func() *tip { return a.aboutRowCard(c) }
	z.seen = z.y - g.dy // the row above lights up
	if ok && a.stair.slide == nil {
		z.do = func() { a.do(cmd) }
	}
	a.zone(z)
}

// Use the same room paintings and breathing combat puppets as the dungeon.
// Keep the name outside the artwork so legibility survives a taller deal. The shadow goes over
// all of it, because you could see through the joints of a puppet that was only faded.
func (a *stairScene) stairFace(p pen, z zone, c player.RowCard, edge color.RGBA, light float64) {
	q := p.to(z.x, z.y)
	bar := min(32., z.h*.26)
	q.box(0, 0, z.w, z.h, ink)
	room := q.stretched(z.w/roomWide, (z.h-bar)/roomHigh)
	room.picture(a.kit.picture("rooms/"+string(c.Kind)), 0, 0, roomWide, roomHigh)
	a.inside(room, c)
	size := min(23., bar*.78)
	q.symbol(kindSign(c.Kind), bar*.57, z.h-bar/2, size, bone)
	q.fitted(label, size, z.w/2+bar*.35, z.h-bar/2, z.w-bar*1.4, bone, middle, c.Name)
	q.frame(0, 0, z.w, z.h, 3, edge)
	if c.Level > 1 {
		q.tag(23, 22, 21, lamp, fmt.Sprint(c.Level))
	}
	if light < 1 {
		q.box(0, 0, z.w, z.h, faint(ink, 1-light))
	}
}

func (a *stairScene) stairHand(p pen) {
	s := a.spare()
	p.notched(16, 84-s, 248, 836+2*s, 16, faint(ink, .88))
	a.atTop(p, a.stairCards)
	a.atBottom(p, a.stairMoves)
}

func (a *stairScene) stairCards(p pen) {
	r := a.view.Row
	p.write(bold, 35, 140, 126, pale, middle, "Your hand")
	p.write(label, 22, 140, 172, bone, middle, "Click, or press Tab")
	for i, c := range r.Hand {
		z := zone{id: rowZone(c.Num), x: 32, y: 210 + float64(i)*198, w: 216, h: 147}
		edge := pick(a.carrying == c.Num, lamp, pick(a.hot(z.id), bone, slate))
		a.stairFace(p, z, c, edge, litOpen)
		if c.Holding > 0 {
			p.symbol(sim.SignThreat, 65, z.y+170, 24, rose)
			p.write(label, 22, 91, z.y+170, rose, left, fmt.Sprintf("+%d if held", c.Holding))
		}
		if len(r.Stair.Picks) < r.Floors && a.stair.slide == nil {
			z.do = func() { a.carrying = pick(a.carrying == c.Num, 0, c.Num); a.stair.focus = 0 }
		}
		z.tip = func() *tip { return a.aboutRowCard(c) }
		a.zone(z)
	}
}

// stairMoves is what you can do with one of them.
func (a *stairScene) stairMoves(p pen) {
	p.write(bold, 28, 140, 640, lamp, middle, "Replace")
	p.fittedParagraph(23, 140, 666, 213, 73, bone, "Swap it with an open card. The paths stay the same.")
	p.write(bold, 28, 140, 771, rose, middle, "Force")
	p.fittedParagraph(23, 140, 799, 213, 100, bone, "Use a monster to reach a locked card. You fight it too.")
}
