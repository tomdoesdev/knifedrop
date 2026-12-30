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
	w, h := min(dx*.75, dy*1.12), min(dy*.69, dx*.5) // which leaves room for the paths between them
	return stairLayout{cols, rows, (l + r) / 2, top, dx, dy, w, h}
}

// One rectangle for art, hit testing and where the paths go.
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
	a.paths(p, g)
	p.puppet(a.you().puppet, a.you().pose, g.cx, 1058+a.spare(), 112)
	p.signs(a.carryingNow(), g.cx+76, 1008+a.spare(), 38, left, onDark)
	a.level(p)
	for n := range r.Places {
		a.stairSlot(p, g, n+1)
	}
	a.stairHand(p)
	a.stairReport(p)
	a.gearButton(p)
	a.topBar(p)
}

// carryingNow is how you are before you set off.
func (a *stairScene) carryingNow() sim.Signs {
	line := sim.Signs{{Means: "heart", N: a.view.Health}}
	return line
}

// paths draws every way up, and then the one you've picked over the top of them.
func (a *stairScene) paths(p pen, g stairLayout) {
	r := a.view.Row
	for j := range r.Wide {
		if r.Places[j].Card != nil {
			a.path(p, g, 0, j+1, a.pathColor(0))
		}
	}
	for i, links := range r.Stair.Links {
		for _, to := range links {
			a.path(p, g, i+1, to, a.pathColor(i+1))
		}
	}
	from := 0
	for _, chosen := range r.Stair.Picks {
		a.path(p, g, from, chosen.Place, lamp)
		from = chosen.Place
	}
}

// pathColor is brighter for the ways you could go next, from where you are or where you're pointing.
func (a *stairScene) pathColor(from int) color.RGBA {
	picks := a.view.Row.Stair.Picks
	at := 0
	if len(picks) > 0 {
		at = picks[len(picks)-1].Place
	}
	if from == at || from != 0 && from == a.pointed() {
		return bone
	}
	return slate
}

// path goes from the top of one room to the bottom of another. The first one starts from you, which is 0.
func (a *stairScene) path(p pen, g stairLayout, from, to int, c color.RGBA) {
	x, y := g.cx, 946+a.spare()
	if from > 0 {
		z := g.slot(from)
		x, y = z.x+z.w/2, z.y
	}
	z := g.slot(to)
	p.curve(x, y, z.x+z.w/2, z.y+z.h, 0, pick(c == lamp, 7., 4), c)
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
	litRoute  = .85 // you've picked it already
	litLater  = .5
	litBeyond = .28 // you couldn't go here next from where you're pointing
	litLocked = .14
)

// pickedAt is which of your picks this room was, or -1.
func (a *stairScene) pickedAt(n int) int {
	return slices.IndexFunc(a.view.Row.Stair.Picks, func(c sim.SlotPick) bool { return c.Place == n })
}

func (a *stairScene) lightOn(n int) float64 {
	r, at := a.view.Row, a.pointed()
	if _, ok := r.Stair.Action(n, a.carrying); ok {
		return pick(at == 0 || at == n, litOpen, litOther)
	}
	switch {
	case a.pickedAt(n) >= 0:
		return litRoute
	case (n-1)/r.Wide <= len(r.Stair.Picks):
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
	if r.Places[n-1].Card == nil {
		return // no path goes this way
	}
	c, z := *r.Places[n-1].Card, g.slot(n)
	cmd, ok := r.Stair.Action(n, a.carrying)
	light := a.stair.lightAt(n)
	if ok {
		p.glow(z.x+z.w/2, z.y+z.h/2, z.w*.72, z.h*.86, lamp, .5*light)
	}
	q := p.to(z.x+z.w/2, z.y+z.h/2).sized(1+a.stair.roomAt(n).raised*.06).to(-z.w/2, -z.h/2)
	at, picked := zone{w: z.w, h: z.h}, a.pickedAt(n)
	a.stairFace(q, at, c, pick(picked >= 0, lamp, pick(a.pointed() == n, cream, slate)), light)
	if picked >= 0 {
		q.forcedToo(z, r.Stair.Extras[picked])
	}
	a.stairMark(q, z, n, cmd)
	z.tip = func() *tip { return a.aboutRowCard(c) }
	z.seen = z.y - g.dy // the row above lights up
	if ok {
		z.do = func() { a.do(cmd) }
	}
	a.zone(z)
}

// forcedToo is the monster you spent to get here, if you did.
func (p pen) forcedToo(z zone, extra *player.RowCard) {
	if extra == nil {
		return
	}
	p.box(3, 3, z.w-6, 30, faint(ink, .8))
	p.symbol("fang", 20, 18, 22, rose)
	p.fitted(label, 21, 36, 18, z.w-46, rose, left, "+ "+extra.Name)
}

// stairMark says what your card would do here, or that you can't get here.
func (a *stairScene) stairMark(p pen, z zone, n int, cmd sim.Command) {
	switch row := a.view.Row; {
	case cmd.Kind == sim.ForceSlot && cmd.Place == n:
		p.notched(z.w-94, 0, 94, 32, 6, rose)
		p.write(label, 21, z.w-47, 16, ink, middle, "Force")
	case cmd.Kind == sim.ReplaceSlot && cmd.Place == n:
		p.notched(z.w-94, 0, 94, 32, 6, lamp)
		p.write(label, 21, z.w-47, 16, ink, middle, "Replace")
	case cmd.Place != n && (n-1)/row.Wide == len(row.Stair.Picks):
		p.symbol(sim.SignLocking, z.w/2, z.h*.4, 34, fog)
	}
}

// Use the same room paintings and breathing combat puppets as the dungeon.
// Keep the name outside the artwork so legibility survives a taller deal. The shadow goes over
// all of it, because you could see through the joints of a puppet that was only faded.
func (a *runUI) stairFace(p pen, z zone, c player.RowCard, edge color.RGBA, light float64) {
	q := p.to(z.x, z.y)
	bar := min(32., z.h*.26)
	q.box(0, 0, z.w, z.h, ink)
	room := q.stretched(z.w/roomWide, (z.h-bar)/roomHigh)
	room.picture(a.kit.picture("rooms/"+roomOf(c.Kind)), 0, 0, roomWide, roomHigh)
	a.inside(room, c)
	size := min(23., bar*.78)
	q.symbol(rowSign(c), bar*.57, z.h-bar/2, size, bone)
	q.fitted(label, size, z.w/2+bar*.35, z.h-bar/2, z.w-bar*1.4, bone, middle, c.Name)
	q.frame(0, 0, z.w, z.h, 3, edge)
	if c.Level > 1 && c.Kind != sim.Stopping {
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
		if len(r.Stair.Picks) < r.Floors {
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
