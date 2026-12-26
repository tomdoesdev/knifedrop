package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

func modulo(a, b float64) float64 { return math.Mod(a, b) }

// How long you stand somewhere before you go on by yourself.
const lookRound = 500.0

// walk is going through the board, a room at a time.
func (a *app) walk(p pen) {
	a.hall(p)
	a.zone(zone{id: "stone", w: wide, h: high, do: a.letGo})
	r := a.view.Row
	switch at := r.At - 1; {
	case r.Paused:
		a.whosNext(p)
	case at >= 0 && at < len(r.Places):
		a.roomAround(p, r.Places[at].Card)
	}
	a.standAt(p, walkAt)
	a.strip(p)
	a.crossroads(p)
	a.topBar(p)

}

// roomAround is what's in here with you. If it was monsters, you've beaten them.
func (a *app) roomAround(p pen, c *player.RowCard) {
	if c == nil {
		p.symbol(sim.SignResting, 1120, 420, 150, faint(lamp, .55))
		return
	}
	if len(c.Who) > 0 {
		return
	}
	p.glow(1100, 500, 420, 330, hex("#ffcf7a"), .32)
	p.picture(a.kit.picture("board/"+string(c.ID)), 620, 268, 960, 494)
}

// whosNext is who's waiting for you in the dark, when you've stopped just before a fight.
func (a *app) whosNext(p pen) {
	fights := a.view.Row.Ahead.Fights
	if len(fights) == 0 {
		return
	}
	who := fights[0].Team
	who = who[:min(len(who), a.view.Ranks)]
	p.glow((rankX(0)+rankX(sim.Rank(len(who)-1)))/2+100, 560, 260+110*float64(len(who)), 330, hex("#d5301f"), .3)
	for i, id := range who {
		a.posed(p.faded(.6), string(id), rankX(sim.Rank(i))+100, floor, foeTall)
	}
}

// Where you stand when it isn't a fight.
const walkAt, stopAt = 480.0, 690.0

// walkIn is you coming in from the left.
func (a *app) walkIn(x float64) {
	you := a.you()
	since := a.now - a.since
	you.goal = x
	if since < 60 {
		you.x = x - 260
	}
	usual := a.mood()
	if since < 420 {
		you.x = x - 260*(1-since/420)
		usual = "walk"
	}
	you.settle(usual, a.now)
}

// standAt is you, somewhere that isn't a fight.
func (a *app) standAt(p pen, x float64) {
	you := a.you()
	p.actor(you, floor, youTall, a.now)
	v := a.view
	p.health(you.x, floor+8, 250, v.Health, v.MaxHealth, 0, green)
	a.coins(p, v.Auras, you.x, floor+66, 30)
	a.zone(zone{id: "you", x: x - 110, y: floor - youTall, w: 220, h: youTall + 40, tip: func() *tip { return a.aboutYou() }})
}

// The strip uses the compiled encounters. Two selected rows can share
// one fight, and Force can put two different stops on one row.
func (a *app) strip(p pen) {
	r := a.view.Row
	steps := r.Stair.Journey
	dy := min(61., 800/float64(max(1, len(steps))))
	for i, s := range steps {
		y := 930 - float64(i)*dy
		c, on := slate, bone
		switch {
		case s.Place+s.Span-1 == r.At:
			c, on = lamp, ink
		case s.Place <= r.At:
			c, on = stone, fog
		}
		name := player.StepLabel(s)
		p.notched(30, y, 315, dy*.9, 7, c)
		p.symbol(kindSign(s.Kind), 56, y+dy*.45, min(30., dy*.61), on)
		p.fitted(label, min(24., dy*.57), 85, y+dy*.45, 245, on, left, name)
		a.zone(zone{id: fmt.Sprintf("strip%d", s.Place), x: 30, y: y, w: 315, h: dy * .9, tip: saying(name, s.Effect)})
	}
}

// Memory reminders are the only choice while crossing a committed line.
// Rewards have their own screen and explicitly resume the walk.
func (a *app) crossroads(p pen) {
	on := a.offers(sim.WalkOn)
	if !a.view.Row.Paused || !a.view.CanGrow || on == nil {
		return
	}
	w := a.offer(p, 760, "grow", sim.Signs{{Means: "memory", N: a.view.Memories}, {Means: sim.SignThen}, {Means: sim.SignGrowing}}, true, a.opens("talents"), saying("Remember something", "You have enough memories to learn a talent"))
	a.offer(p, 760+w+36, "go", sim.Signs{{Means: sim.SignStarting}}, false, func() { a.do(on.Command) }, saying(on.Name, on.Note))
}

// offer is a big button along the bottom. It says how wide it was.
func (a *app) offer(p pen, x float64, id string, line sim.Signs, main bool, do func(), t func() *tip) float64 {
	const y, tall, size = 890.0, 112.0, 56.0
	w := a.kit.signsWidth(line, size) + 86
	c, on := pick(a.hot(id), slate, ink), onDark
	if main {
		c, on = pick(a.hot(id), pale, lamp), onlyIn(ink)
	}
	p.arrowed(x, y, w, tall, 24, c)
	p.signs(line, x+w/2, y+tall/2, size, middle, on)
	a.zone(zone{id: id, x: x, y: y, w: w, h: tall, do: do, tip: t})
	return w
}

// walking is whether you're in a room that you're only passing through.
func (a *app) walking() bool { return a.scene == "run" && strings.HasPrefix(a.where(), "walk") }

// goOn advances once per visible stop after its dwell, including after reload.
func (a *app) goOn() {
	if !a.walking() || a.next != nil || a.fade != nil || a.over != "" || a.now-a.since < lookRound || !a.onlyPassing(a.view) {
		return
	}
	a.do(sim.Command{Kind: sim.WalkOn})
}

// onlyPassing is whether there's nothing here for you to do but walk on.
func (a *app) onlyPassing(v player.View) bool {
	if a.script != nil && a.script.manual || !v.Between || v.Row == nil || v.Row.Phase != sim.Walking {
		return false
	}
	choosing := v.Row.Paused && v.CanGrow
	return !choosing && offered(v, sim.WalkOn) != nil
}

// stop is somewhere on the map: a camp, a vault, or a crypt.
func (a *app) stop(p pen) {
	a.hall(p)
	r := a.view.Row
	here := r.Map.Stops[r.Map.From]
	a.stopAround(p, here.ID)
	a.standAt(p, stopAt)
	leave := func() { a.turn(func() { a.left = true }) }
	x := 610.0
	for i, do := range a.stopOffers() {
		x += 40 + a.offer(p, x, pick(i == 0, "do", "prepare"), stopLine(do.Command.Kind, here), true, func() { a.do(do.Command) }, saying(do.Name, do.Note))
	}
	a.offer(p, x, "go", sim.Signs{{Means: sim.SignStarting}}, false, leave, saying("Move on"))
	a.topBar(p)
}

// stopOffers is what you could do where you've stopped.
func (a *app) stopOffers() []*player.Choice {
	var can []*player.Choice
	for _, kind := range []sim.CommandKind{sim.OpenUp, sim.Rest, sim.PrepareGear} {
		if c := a.offers(kind); c != nil {
			can = append(can, c)
		}
	}
	return can
}

// stopLine is one of those, and what it does for you.
func stopLine(kind sim.CommandKind, here player.Stop) sim.Signs {
	if kind == sim.PrepareGear {
		return sim.Signs{{Means: sim.SignItems}, {Means: sim.SignThen}, {Means: "bag", N: 1, Plus: true}, {Means: sim.SignThreat, N: sim.CampThreat, Plus: true}}
	}
	line := sim.Signs{{Means: pick(kind == sim.Rest, sim.SignCamping, sim.SignHoldingOn)}, {Means: sim.SignThen}}
	if len(here.Signs) > 0 {
		line = append(line, here.Signs[0]...)
	}
	return line
}

func (a *app) stopAround(p pen, id sim.StopID) {
	if stopSign(id) == sim.SignCamping {
		flicker := 1 + .06*math.Sin(a.now/110)
		p.glow(1130, 590, 500*flicker, 430*flicker, hex("#ffb445"), .6)
		p.picture(a.kit.picture("stops/camp"), 1000, 424, 580, 280)
		return
	}
	p.glow(1150, 480, 460, 430, hex("#ffcf7a"), .45)
	p.picture(a.kit.picture("stops/"+string(id)), 850, 140, 600, 570)
}

func stopSign(id sim.StopID) string {
	switch id {
	case "stairs":
		return sim.SignGoingDown
	case "camp":
		return sim.SignCamping
	case "vault", "crypt":
		return string(id)
	}
	return "door"
}

// chart is choosing where to go next.
func (a *app) chart(p pen) {
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	a.caves(p)
	a.carryingNow(p)
	a.topBar(p)
}

func (a *app) lookAtMap(p pen) {
	if a.view.Row == nil {
		return
	}
	p.picture(a.kit.picture("halls/stone"), -8, -8, wide+16, high+16)
	a.zone(zone{id: "away", w: wide, h: high, do: a.back})
	a.caves(p)
	a.carryingNow(p)
	a.topBar(p)
}

// carryingNow is what you'd be taking with you.
func (a *app) carryingNow(p pen) {
	v := a.view
	n := len(v.Equipped)
	line := sim.Signs{{Means: "heart", N: v.Health}}
	if v.Strains > 0 {
		line = append(line, sim.Sign{Means: sim.SignBadCard, N: v.Strains})
	}
	if n > 0 {
		line = append(line, sim.Sign{Means: sim.SignItems, N: n})
	}
	w := a.kit.signsWidth(line, 38) + 52
	p.box(34, 984, w, 66, ink)
	p.signs(line, 60, 1017, 38, left, onDark)
}

// where on the map each stop is.
func (a *app) caveAt(i int) (x, y float64) {
	m := a.view.Row.Map
	last, row, rows := 1, 0, 0
	for n, s := range m.Stops {
		last = max(last, s.Column)
		if s.Column == m.Stops[i].Column {
			rows++
			row += pick(n < i, 1, 0)
		}
	}
	return 180 + 1560*float64(m.Stops[i].Column)/float64(last), 520 + (float64(row)-float64(rows-1)/2)*250
}

func (a *app) caves(p pen) {
	m := a.view.Row.Map
	lit := map[int]*player.Choice{}
	for i, c := range a.view.Choices {
		if c.Command.Kind == sim.TakePath && a.over == "" {
			lit[c.Command.Num] = &a.view.Choices[i]
		}
	}
	for _, thick := range []float64{52, 34} {
		a.tunnels(p, m, lit, thick)
	}
	for i := range m.Stops {
		a.cave(p, i, lit[i])
	}
}

func (a *app) tunnels(p pen, m player.Map, lit map[int]*player.Choice, thick float64) {
	for i, s := range m.Stops {
		for _, to := range s.Paths {
			a.tunnel(p, i, to, thick, i == m.From && lit[to] != nil)
		}
	}
}

// tunnel is drawn twice. The first time is thicker, for its edges.
func (a *app) tunnel(p pen, from, to int, thick float64, open bool) {
	x, y := a.caveAt(from)
	u, v := a.caveAt(to)
	if thick > 40 {
		p.curve(x, y+20, u, v+20, 150, thick, hex("#0c0815"))
		return
	}
	p.curve(x, y+20, u, v+20, 150, thick, hex(pick(open, "#6b4550", "#332c58")))
	if open {
		p.dashes(x, y+20, u, v+20, 150, 8, lamp)
	}
}

// dashes are along the same curve as curve draws.
func (p pen) dashes(x, y, u, v, bend, thick float64, c color.RGBA) {
	const steps = 46
	at := func(t float64) (float64, float64) {
		s := 1 - t
		return s*s*s*x + 3*s*s*t*(x+bend) + 3*s*t*t*(u-bend) + t*t*t*u, s*s*s*y + 3*s*s*t*y + 3*s*t*t*v + t*t*t*v
	}
	for i := 0; i < steps; i += 2 {
		ax, ay := at(float64(i) / steps)
		bx, by := at(float64(i+1) / steps)
		p.curve(ax, ay, bx, by, (bx-ax)/3, thick, c)
	}
}

func caveColours(open, here, past bool) (edge, in, sign color.RGBA) {
	switch {
	case open:
		return lamp, hex("#8a4a2a"), hex("#ffe0a0")
	case here:
		return bone, hex("#6a4a5e"), bone
	case past:
		return hex("#5d589a"), hex("#241d3d"), hex("#5f5a92")
	}
	return hex("#5d589a"), hex("#3a3465"), bone
}

func (a *app) cave(p pen, i int, way *player.Choice) {
	m, s := a.view.Row.Map, a.view.Row.Map.Stops[i]
	x, y := a.caveAt(i)
	id, here := fmt.Sprintf("cave%d", i), i == m.From
	k := pick(way != nil || here, 1.2, 1.08) * pick(way != nil && a.hot(id), 1.08, 1)
	edge, in, sign := caveColours(way != nil, here, s.Column < m.Stops[m.From].Column)
	q := p.to(x, y+70).sized(k)
	img := a.kit.picture("map/cave")
	q.tinted(img, -100, -150, 200, 170, edge)
	q.to(0, -4).sized(.9).tinted(img, -100, -150, 200, 170, in)
	if here {
		p.puppet(a.you().puppet, a.you().pose, x, y+66, 112)
	} else {
		q.symbol(stopSign(s.ID), 0, -58, 78, sign)
	}
	if len(s.Signs) > 0 && s.Signs[0][0].Means != stopSign(s.ID) && !here && s.Column > m.Stops[m.From].Column {
		q.plaque(s.Signs[0], 0, 26, 27, ink, onDark)
	}
	z := zone{id: id, x: x - 100*k, y: y + 70 - 150*k, w: 200 * k, h: 200 * k, tip: saying(s.Name, s.Text)}
	if way != nil {
		z.do = func() { a.do(way.Command) }
	}
	a.zone(z)
}

// memory shows each offered card before it can enter the permanent deck.
func (a *app) memory(p pen) {
	r := a.view.Row
	a.hall(p)
	p.box(0, 0, wide, high, faint(ink, .72))
	p.glow(960, 250, 420, 330, hex("#bfe9f2"), .42)
	if r.Found[0].Item {
		p.write(bold, 56, 960, 170, lamp, middle, "Equipment found")
		p.write(label, 32, 960, 242, bone, middle, "Add a card to your deck, or leave it here")
	} else {
		p.picture(a.kit.picture("board/unknown_memory"), 720, 76, 480, 247)
	}
	k := min(1.5, 9/float64(max(4, len(r.Found)+2)))
	for i, c := range r.Found {
		x := 960 + (float64(i)-float64(len(r.Found)-1)/2)*(cardWide*k+80)
		id := fmt.Sprintf("found%d", i)
		up := pick(a.hot(id), 22.0, 0)
		a.gridCard(p, id, deckFace(c), x, 380-up, k, 1, func() *tip { return describing(c.Name, c.Text, c.Words, c.Notes, c.Super) }, func() { a.do(sim.Command{Kind: sim.PickCard, Num: i + 1}) })
	}
	if r.Picks > 1 {
		p.plaque(sim.Signs{{Means: sim.SignAnyCard, N: r.Picks}}, 960, 960, 44, ink, onDark)
	}
	p.arrowed(1700, 950, 150, 92, 20, pick(a.hot("skip"), slate, ink))
	p.symbol(sim.SignNo, 1775, 996, 48, bone)
	a.zone(zone{id: "skip", x: 1700, y: 950, w: 150, h: 92, do: func() { a.do(sim.Command{Kind: sim.PickCard}) }, tip: saying("Leave it", "Don't take any of these")})
	a.topBar(p)
}
