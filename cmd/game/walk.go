package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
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
	a.dragCard(p)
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
	var who []sim.EnemyID
	for i := fights[0].From; i <= fights[0].Last; i++ {
		who = append(who, a.cardAt(i).Who...)
	}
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

// strip is a small board, with where you are on it.
func (a *app) strip(p pen) {
	r := a.view.Row
	for i, s := range r.Places {
		x, y := 34+float64(i%r.Wide)*56, 788+float64(i/r.Wide)*56
		c, on := slate, bone
		switch {
		case i+1 == r.At:
			c, on = lamp, ink
		case i+1 < r.At:
			c, on = hex("#2a2140"), hex("#5f5a92")
		}
		p.box(x, y, 50, 50, c)
		if s.Card != nil {
			p.symbol(kindSign(s.Card.Kind), x+25, y+25, 32, on)
			a.stripZone(p, i, x, y)
		}
	}
}

func (a *app) stripZone(p pen, i int, x, y float64) {
	c := a.view.Row.Places[i].Card
	z := zone{id: fmt.Sprintf("strip%d", i), x: x, y: y, w: 56, h: 56, do: a.letGo, tip: func() *tip { return a.aboutRowCard(*c) }}
	a.zone(z)
}

// crossroads is anything to choose here: a gamble, or remembering something before a fight.
func (a *app) crossroads(p pen) {
	open, on := a.offers(sim.OpenUp), a.offers(sim.WalkOn)
	switch {
	case open != nil:
		a.fork(p, append(sim.Signs{{Means: sim.SignHoldingOn}, {Means: sim.SignThen}}, a.gamble(p)...), open, on)
	case a.view.Row.Paused && a.view.CanGrow && on != nil:
		w := a.offer(p, 760, "grow", sim.Signs{{Means: "memory", N: a.view.Memories}, {Means: sim.SignThen}, {Means: sim.SignGrowing}}, true, a.opens("talents"), saying("Remember something", "You've enough to take a talent"))
		a.offer(p, 760+w+36, "go", sim.Signs{{Means: sim.SignStarting}}, false, func() { a.do(on.Command) }, saying(on.Name, on.Note))
	}
}

// gamble is what could come of the one you're standing at, if it is one.
func (a *app) gamble(p pen) sim.Signs {
	r := a.view.Row
	if len(r.Ahead.Odds) == 0 {
		return nil
	}
	o := r.Ahead.Odds[0]
	a.marks(p, o)
	if c := a.cardAt(r.At); c != nil && len(c.Signs) > 0 {
		return c.Signs[0]
	}
	return sim.Signs{{Means: sim.SignClearing, N: o.Good}, {Means: sim.SignOr}, {Means: sim.SignDanger, N: o.Marks - o.Good}}
}

func (a *app) cardAt(place int) *player.RowCard {
	if r := a.view.Row; place > 0 && place <= len(r.Places) {
		return r.Places[place-1].Card
	}
	return nil
}

// fork is doing something, or leaving it.
func (a *app) fork(p pen, line sim.Signs, do, leave *player.Choice) {
	w := a.offer(p, 610, "do", line, true, func() { a.do(do.Command) }, saying(do.Name, do.Note))
	if leave != nil {
		a.offer(p, 610+w+40, "go", sim.Signs{{Means: sim.SignStarting}}, false, func() { a.do(leave.Command) }, saying(leave.Name, leave.Note))
	}
}

// marks is what could come of a gamble: the good ones first, then the bad.
func (a *app) marks(p pen, o player.Odds) {
	for i := range o.Marks {
		x := 1100 + (float64(i)-float64(o.Marks-1)/2)*120
		good := i < o.Good
		p.diamond(x, 262, 58, pick(good, lamp, blood))
		p.symbol(pick(good, sim.SignItems, "fang"), x, 262, 52, pick(good, ink, rose))
	}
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

// goOn walks on by yourself, if you're standing somewhere with nothing left to choose. That's
// only after carrying on with a run, or once you've spent what you stopped to spend.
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
	choosing := offered(v, sim.OpenUp) != nil || v.Row.Paused && v.CanGrow
	return !choosing && offered(v, sim.WalkOn) != nil
}

// passBy walks on without showing you the room, if there's nothing in it for you. Whatever
// happens on the way is shown over what's already on the screen.
func (a *app) passBy() bool {
	if !a.onlyPassing(*a.next) || a.next.Row.Paused { // you might still be looking at your talents
		return false
	}
	events, ok := a.send(sim.Command{Kind: sim.WalkOn})
	if !ok {
		return false
	}
	if i := slices.IndexFunc(events, func(e sim.Event) bool { return e.Kind == sim.FightStarted }); i >= 0 {
		events = events[:i] // the rest belongs to the next screen
	}
	a.passed = true
	a.direct(events)
	a.then(a.walkOff)
	a.wait(walkingOff)
	return true
}

// How long you see yourself leave.
const walkingOff = 340.0

func (a *app) walkOff() {
	you := a.you()
	you.goal = wide + 200
	you.play("walk", a.now)
}

// stop is somewhere on the map: a camp, a vault, or a crypt.
func (a *app) stop(p pen) {
	a.hall(p)
	r := a.view.Row
	here := r.Map.Stops[r.Map.From]
	rest, open := a.offers(sim.Rest), a.offers(sim.OpenUp)
	a.stopAround(p, here.ID)
	a.standAt(p, stopAt)
	leave := func() { a.turn(func() { a.left = true }) }
	line := sim.Signs{{Means: sim.SignHoldingOn}, {Means: sim.SignThen}}
	do := open
	if do == nil {
		do, line[0].Means = rest, sim.SignCamping
	}
	if len(here.Signs) > 0 {
		line = append(line, here.Signs[0]...)
	}
	w := a.offer(p, 610, "do", line, true, func() { a.do(do.Command) }, saying(do.Name, do.Note))
	a.offer(p, 610+w+40, "go", sim.Signs{{Means: sim.SignStarting}}, false, leave, saying("Move on"))
	a.topBar(p)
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
		p.write(label, 32, 960, 242, bone, middle, "Take the card for your deck or leave it here")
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
