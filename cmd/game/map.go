package main

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

type mapScene struct{ *app }

func (a *mapScene) draw(p pen) {
	a.caves(p, true)
	a.carryingNow(p)
	a.gearButton(p)
	a.topBar(p)
}

type mapPanel struct{ *app }

func (a *mapPanel) draw(p pen) {
	if a.view.Row == nil {
		return
	}
	a.everywhere("away", a.back)
	a.caves(p, true)
	a.carryingNow(p)
	a.topBar(p)
}

// carryingNow is what you'd be taking with you.
func (a *app) carryingNow(p pen) {
	v := a.view
	line := sim.Signs{{Means: "heart", N: v.Health}}
	if v.Strains > 0 {
		line = append(line, sim.Sign{Means: sim.SignBadCard, N: v.Strains})
	}
	if n := len(v.Equipped); n > 0 {
		line = append(line, sim.Sign{Means: sim.SignItems, N: n})
	}
	const x = 282.0 // beside the equipment button
	w := a.kit.signsWidth(line, 38) + 52
	y := 1011 + a.spare()
	p.box(x, y-33, w, 66, ink)
	p.signs(line, x+26, y, 38, left, onDark)
	p.write(label, 24, x+26+w, y+1, faint(bone, .7), left, "Stops with a gold edge are where you can go next.")
}

// chartLayout is where on the map each stop is. The whole level always fits, however many there are, and it
// spreads out if there's spare room above and below.
type chartLayout struct {
	across, down float64 // how far apart they are
	lanes        int
	cave         float64 // how big each one is
}

func layoutChart(m player.Map, spare float64) chartLayout {
	last, lanes := 1, 1
	for _, s := range m.Stops {
		last, lanes = max(last, s.Column), max(lanes, s.Lane+1)
	}
	g := chartLayout{across: 1640 / float64(last), down: min(240, 690/float64(max(1, lanes-1))) * (690 + 2*spare) / 690, lanes: lanes}
	g.cave = min(1.1, g.across/205, g.down/205)
	return g
}

func (g chartLayout) at(m player.Map, i int) (x, y float64) {
	s := m.Stops[i]
	x, y = 140+g.across*float64(s.Column), 505.0
	if alone(m, s.Column) {
		return x, y
	}
	return x, y + (float64(s.Lane)-float64(g.lanes-1)/2)*g.down
}

// alone is for the start and the stairs, which every path goes through.
func alone(m player.Map, column int) bool {
	n := 0
	for _, s := range m.Stops {
		if s.Column == column {
			n++
		}
	}
	return n == 1
}

func (a *app) caves(p pen, backdrop bool) {
	m := a.view.Row.Map
	g := layoutChart(m, pick(backdrop, a.spare(), 0))
	lit := a.ways(m)
	a.paths.paint(p, a.view.Row, a.top(), func(q pen) {
		if backdrop {
			a.backdrop(q, "halls/stone", 8)
		}
		a.tunnels(q, m, g, lit, true)
		a.tunnels(q, m, g, lit, false)
	})
	for i := range m.Stops {
		a.cave(p, g, i, lit[i])
	}
}

// The map snapshot and whether a path can be selected determine
// every tunnel and dash. Keep moving characters and hover targets live.
type pathLayer struct {
	img                *ebiten.Image
	row                *player.Row
	transform          ebiten.GeoM
	selecting, visible bool
}

func (l *pathLayer) paint(p pen, row *player.Row, panel overlay, draw func(pen)) {
	// During fades the individual strokes must blend with one another.
	// The test menu can also change available paths without a new view.
	if _, debug := panel.(*testMenu); p.alpha < 1 || debug {
		draw(p)
		return
	}
	bounds := p.on.Bounds()
	if l.img == nil || l.img.Bounds() != bounds {
		l.release()
		l.img = ebiten.NewImageWithOptions(bounds, &ebiten.NewImageOptions{Unmanaged: true})
	}
	l.visible = true
	if l.row != row || l.transform != p.m || l.selecting != (panel == nil) {
		l.row, l.transform, l.selecting = row, p.m, panel == nil
		q := p
		q.on = l.img
		q.on.Clear()
		draw(q)
	}
	p.stamp(l.img)
}

// A full map texture is only worth its memory while the map is visible.
func (l *pathLayer) tidy() {
	if !l.visible {
		l.release()
	}
	l.visible = false
}

func (l *pathLayer) release() {
	if l.img != nil {
		l.img.Deallocate()
		*l = pathLayer{}
	}
}

// ways is every stop you could go to now.
func (a *app) ways(m player.Map) map[int]*player.Choice {
	lit := map[int]*player.Choice{}
	if tests, ok := a.top().(*testMenu); ok {
		return tests.anyway(m)
	}
	for i, c := range a.view.Choices {
		if c.Command.Kind == sim.TakePath && a.top() == nil {
			lit[c.Command.Num] = &a.view.Choices[i]
		}
	}
	return lit
}

func (a *app) tunnels(p pen, m player.Map, g chartLayout, lit map[int]*player.Choice, edge bool) {
	for i, s := range m.Stops {
		for _, to := range s.Paths {
			x, y := g.at(m, i)
			u, v := g.at(m, to)
			p.tunnel(x, y+20, u, v+20, 46*g.cave, edge, i == m.From && lit[to] != nil)
		}
	}
}

// tunnel is drawn twice. The first time is thicker, for its edges.
func (p pen) tunnel(x, y, u, v, thick float64, edge, open bool) {
	bend := (u - x) * .42
	if edge {
		p.curve(x, y, u, v, bend, thick, tunnelEdge)
		return
	}
	p.curve(x, y, u, v, bend, thick*.66, pick(open, tunnelOpen, tunnelShut))
	if open {
		p.dashes(x, y, u, v, bend, thick*.16, lamp)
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

func caveColours(open, here, past, elite bool) (edge, in, sign color.RGBA) {
	switch {
	case open:
		return lamp, caveOpen, pale
	case here:
		return bone, caveHere, bone
	case past:
		return caveRim, cavePast, caveFaded
	case elite:
		return rose, caveElite, bone
	}
	return caveRim, caveShut, bone
}

func (a *app) cave(p pen, g chartLayout, i int, way *player.Choice) {
	m, s := a.view.Row.Map, a.view.Row.Map.Stops[i]
	x, y := g.at(m, i)
	id, here, past := fmt.Sprintf("cave%d", i), i == m.From, s.Column < m.Stops[m.From].Column
	k := g.cave * pick(way != nil || here, 1.1, 1) * pick(way != nil && a.hot(id), 1.08, 1)
	edge, in, sign := caveColours(way != nil, here, past, s.Elite != nil)
	q := p.to(x, y+70*k).sized(k)
	img := a.kit.picture("map/cave")
	q.tinted(img, -100, -150, 200, 170, edge)
	q.to(0, -4).sized(.9).tinted(img, -100, -150, 200, 170, in)
	switch {
	case here:
		p.puppet(a.you().puppet, a.you().pose, x, y+66*k, 124*k)
	case s.Elite != nil:
		a.eliteAt(q.faded(pick(past, .35, 1)), s.Elite, i)
	default:
		q.symbol(stopSign(s.ID), 0, -58, 82, sign)
	}
	a.caveName(q, s, past)
	z := zone{id: id, x: x - 92*k, y: y + 70*k - 150*k, w: 184 * k, h: 200 * k, tip: func() *tip { return aboutStop(s) }}
	if way != nil {
		z.do = func() { a.panels = nil; a.do(way.Command) }
	}
	a.zone(z)
}

// eliteAt is whoever leads the fight there, standing in the mouth of the cave.
func (a *app) eliteAt(p pen, e *player.Elite, n int) {
	p.puppet(a.kit.puppet(string(e.Leader)), a.breathing(string(e.Leader), n), 0, 6, 132)
}

// caveName says which kind of stop it is, or which class an elite could teach you.
func (a *app) caveName(p pen, s player.Stop, past bool) {
	name, c := s.Name, faint(bone, pick(past, .4, .85))
	if s.Elite != nil {
		name = strings.Join(s.Elite.Classes, ", ")
		if !past {
			c = lamp
		}
	}
	w := min(190, a.kit.width(label, 25, name)+28)
	p.notched(-w/2, 12, w, 36, 8, faint(ink, .92))
	p.fitted(label, 25, 0, 30, w-18, c, middle, name)
}

func aboutStop(s player.Stop) *tip {
	if s.Elite == nil {
		return says(s.Name, sentence(s.Text), pick(s.Quiet, "There's no stair on the way, so you're there at once", ""))
	}
	classes := strings.Join(s.Elite.Classes, " and ")
	t := says(s.Elite.Name, "This elite leads the fight at the end of the stair")
	t.line(true, "You get an imbue slot", sim.Sign{Means: sim.SignImbuing, N: 1, Plus: true})
	t.line(true, "Choose a memory fragment. Class: "+classes, sim.Sign{Means: sim.SignFragment})
	return t
}

// stopSigns is the symbol for each kind of stop. Any other stop shows a door.
var stopSigns = map[sim.StopID]string{
	"stairs": sim.SignGoingDown, "camp": sim.SignCamping, "vault": "vault", "crypt": "crypt", "fight": "fang", "elite": "elite",
	"merchant": "merchant", "strange_merchant": "merchant", "event": "unknown", "echo": sim.SignFragment, "bandolier": "bag",
}

func stopSign(id sim.StopID) string {
	return cmp.Or(stopSigns[id], "door")
}

// dawdle is how much something bobs about, for whatever's asking you to look at it.
func (a *ui) dawdle(by, pace float64) float64 {
	if a.prefs.Still {
		return 0
	}
	return by * math.Sin(a.now/pace)
}
