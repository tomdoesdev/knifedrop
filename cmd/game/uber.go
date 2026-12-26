package main

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
	"knifedrop/sim"
)

// An uber finisher knocks someone off their feet, and tears them apart in the air. Their head
// and arms come off whole, and their body breaks into chunks of the same picture, so nobody
// needs any more art for it. assets/look/moves/ubers.lua says who's worth one.

// worthy is whether someone's torn apart when they die. Nobody is if you'd rather less moved.
func (a *app) worthy(who sim.Subject) bool {
	foe := a.foe(who)
	if foe == nil || a.prefs.Still {
		return false
	}
	_, ok := a.kit.look.Uber(string(foe.ID))
	return ok
}

// flies is how long they'd be in the air.
const flies = 460.0

// flight is someone who's been knocked off their feet.
type flight struct {
	since     float64 // when, or 0
	far, high float64 // how far they'll go, and how high

	along, up, turn float64 // where they've got to
}

// thrown is being hit hard enough to go somewhere.
func (a *actor) thrown(s look.Shot, now float64) {
	if s.Lifts == 0 {
		a.goal += s.Throws
		return
	}
	a.flight = flight{since: now, far: s.Throws, high: s.Lifts}
}

// move is where they are now. They stay where they land.
func (f *flight) move(now float64) {
	if f.since == 0 {
		return
	}
	t := min(1, (now-f.since)/flies)
	f.along, f.up, f.turn = f.far*t, 4*f.high*t*(1-t), lying*t
}

// tumbling turns someone over around their middle in the air, and around their feet as they land.
func (p pen) tumbling(a *actor, tall float64) pen {
	f := a.flight
	middle := tall / 2 * f.up / f.high
	return p.to(f.along, -f.up-middle).turned(f.turn*a.away()).to(0, middle)
}

// falling is anything that's been thrown, and comes down. Where it is only depends on when it is.
type falling struct {
	from   look.Point
	speed  look.Point // in dots for each millisecond
	ground float64    // where it stops
	since  float64
}

const gravity = .0021

// lands is how long it takes to come down.
func (f falling) lands() float64 {
	up := f.speed[1]
	return (-up + math.Sqrt(up*up+2*gravity*max(0, f.ground-f.from[1]))) / gravity
}

// at is where it is, and how long it's been moving for.
func (f falling) at(now float64) (at look.Point, t float64) {
	t = max(0, min(now-f.since, f.lands()))
	return look.Point{f.from[0] + f.speed[0]*t, f.from[1] + f.speed[1]*t + gravity*t*t/2}, t
}

func (f falling) down(now float64) bool { return now-f.since >= f.lands() }

// chunk is part of someone's picture, that isn't attached to them any more.
type chunk struct {
	falling
	img     *ebiten.Image
	where   ebiten.GeoM // from the picture to the stage, when it came off
	corners []look.Point
	across  look.Point // how big the whole picture is
	spin    float64    // in degrees for each millisecond
	gore    []float64  // the outline of the raw part, if it's got one
}

// drop is some blood. It's a stain once it's down.
type drop struct {
	falling
	size float64
}

// remains is what's left of someone.
type remains struct {
	blood  color.RGBA
	middle look.Point
	since  float64
	chunks []chunk
	drops  []drop
}

// tear is someone coming apart, wherever they are.
func (a *app) tear(who sim.Subject) {
	on, foe := a.people[who], a.foe(who)
	if on == nil || foe == nil {
		return
	}
	u, _ := a.kit.look.Uber(string(foe.ID))
	tall := foeHeight(*foe)
	stand := pen{kit: a.kit, alpha: 1}.standing(on, floor, tall, a.now)
	x, y := stand.m.Apply(0, -tall*.55)
	r := remains{blood: hex(u.Blood), middle: look.Point{x, y}, since: a.now}
	r.pieces(stand.sized(tall/look.Tall).to(-look.Feet[0], -look.Feet[1]), on)
	r.bleed()
	a.remains = append(a.remains, r)
	on.gone = true
	a.shake += 26
	a.hear("hit_hard")
}

// pieces takes them apart, starting from exactly how they looked.
func (r *remains) pieces(p pen, on *actor) {
	at := on.puppet.Stand(on.pose)
	for _, part := range on.puppet.Parts {
		img := p.kit.picture(partOf(on.puppet, part))
		if img == nil {
			continue
		}
		size := img.Bounds().Size()
		c := chunk{img: img, where: p.moved(at[part.Bone]).to(part.X, part.Y).m}
		c.across = look.Point{float64(size.X) / on.puppet.Scale, float64(size.Y) / on.puppet.Scale}
		if part.Bone == "chest" {
			r.shatter(c)
			continue
		}
		c.corners = []look.Point{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
		r.fling(c)
	}
}

// shatter breaks a picture into rough squares, whose corners aren't quite where they should be.
func (r *remains) shatter(whole chunk) {
	const about = 68.0
	across, down := int(math.Ceil(whole.across[0]/about)), int(math.Ceil(whole.across[1]/about))
	corner := make([][]look.Point, down+1)
	for j := range corner {
		for i := range across + 1 {
			corner[j] = append(corner[j], look.Point{jagged(i, across), jagged(j, down)})
		}
	}
	for j := range down {
		for i := range across {
			c := whole
			c.corners = []look.Point{corner[j][i], corner[j][i+1], corner[j+1][i+1], corner[j+1][i]}
			c.gore = ragged(about * .34)
			r.fling(c)
		}
	}
}

// jagged is how far along a crack is. The edges of the picture stay where they are.
func jagged(i, of int) float64 {
	if i == 0 || i == of {
		return float64(i) / float64(of)
	}
	return (float64(i) + anywhere(-.32, .32)) / float64(of)
}

// ragged is an outline that's never the same twice.
func ragged(size float64) (outline []float64) {
	const points = 9
	for i := range points {
		sin, cos := math.Sincos(2 * math.Pi * (float64(i) + anywhere(-.3, .3)) / points)
		far := size * anywhere(.45, 1.25)
		outline = append(outline, cos*far, sin*far*.8)
	}
	return outline
}

func anywhere(from, to float64) float64 { return from + (to-from)*rand.Float64() }

// fling throws a chunk away from the middle of them, and further from you than towards you.
func (r *remains) fling(c chunk) {
	x, y := c.where.Apply(c.middle())
	out := look.Point{(x - r.middle[0]) / 260, (y - r.middle[1]) / 260}
	c.falling = falling{
		from: look.Point{x, y}, since: r.since, ground: floor + anywhere(-6, 34),
		speed: look.Point{out[0]*anywhere(.5, 1) + anywhere(-.14, .28), out[1]*.45 - anywhere(.12, .56)},
	}
	c.spin = anywhere(-.5, .5)
	r.chunks = append(r.chunks, c)
	for range 4 { // it bleeds on the way
		d := c.falling
		d.speed = look.Point{d.speed[0] * anywhere(.6, 1), d.speed[1] * anywhere(.6, 1.05)}
		d.ground = floor + anywhere(-4, 52)
		r.drops = append(r.drops, drop{d, anywhere(2.5, 6)})
	}
}

// middle is the middle of a chunk, in its own picture.
func (c chunk) middle() (x, y float64) {
	for _, at := range c.corners {
		x += at[0] * c.across[0] / float64(len(c.corners))
		y += at[1] * c.across[1] / float64(len(c.corners))
	}
	return x, y
}

// bleed is everything that comes out at once.
func (r *remains) bleed() {
	const drops = 110
	for range drops {
		sin, cos := math.Sincos(anywhere(0, 2*math.Pi))
		fast := anywhere(.08, .95)
		r.drops = append(r.drops, drop{falling{
			from:  look.Point{r.middle[0] + anywhere(-34, 34), r.middle[1] + anywhere(-50, 50)},
			speed: look.Point{cos*fast + .14, sin*fast - .22}, ground: floor + anywhere(-4, 56), since: r.since,
		}, anywhere(2, 9)})
	}
}

// stained is whatever's on the floor, under everyone and their health.
func (a *app) stained(p pen) {
	for _, r := range a.remains {
		for _, d := range r.drops {
			if d.down(a.now) {
				p.stain(d, darker(r.blood), a.now)
			}
		}
		p.chunks(r, true, a.now)
	}
}

func (p pen) stain(d drop, c color.RGBA, now float64) {
	at, t := d.at(now)
	w := d.size * (1.2 + 1.6*min(1, (now-d.since-t)/120))
	h := w * .32
	p.shape(c, at[0]-w, at[1], at[0]-w*.4, at[1]-h, at[0]+w*.5, at[1]-h*.8, at[0]+w*1.1, at[1], at[0]+w*.4, at[1]+h, at[0]-w*.5, at[1]+h*.8)
}

// scattered is whatever's still in the air.
func (a *app) scattered(p pen) {
	for _, r := range a.remains {
		p.mist(r, a.now)
		p.chunks(r, false, a.now)
		p.airborne(r, a.now)
	}
}

// Draw only drops still in flight. The floor pass draws the rest as stains.
func (p pen) airborne(r remains, now float64) {
	for i, d := range r.drops {
		if !d.down(now) {
			p.drop(d, pick(i%3 == 0, darker(r.blood), r.blood), now)
		}
	}
}

// mist hangs in the air for a moment.
func (p pen) mist(r remains, now float64) {
	t := (now - r.since) / 520
	if t < 1 {
		p.glow(r.middle[0]+60*t, r.middle[1]+30*t, 110+190*t, 100+130*t, r.blood, .85*(1-t))
	}
}

// drop is longer the faster it's going.
func (p pen) drop(d drop, c color.RGBA, now float64) {
	at, t := d.at(now)
	vx, vy := d.speed[0], d.speed[1]+gravity*t
	long := d.size * (1 + 2.6*math.Hypot(vx, vy))
	q := p.to(at[0], at[1]).turned(math.Atan2(vy, vx) * 180 / math.Pi)
	q.shape(c, -long, 0, 0, -d.size*.6, d.size*.8, 0, 0, d.size*.6)
}

// chunks draws the ones that are on the floor, or the ones that aren't yet.
func (p pen) chunks(r remains, down bool, now float64) {
	for _, c := range r.chunks {
		if c.down(now) == down {
			p.chunk(c, darker(r.blood), now)
		}
	}
}

func (p pen) chunk(c chunk, blood color.RGBA, now float64) {
	at, t := c.at(now)
	q := p.to(at[0], at[1]).turned(c.spin * t)
	if len(c.gore) > 0 {
		q.shape(blood, c.gore...)
	}
	q = q.to(-c.from[0], -c.from[1])
	q.m = concat(c.where, q.m)
	q.torn(c.img, c.across, c.corners)
}

// torn draws only the inside of an outline. The corners go from 0 to 1 across the picture.
func (p pen) torn(img *ebiten.Image, across look.Point, corners []look.Point) {
	size := img.Bounds().Size()
	img = p.kit.sized(img, across[0]*p.grain()/float64(size.X))
	in := img.Bounds()
	tint := p.scale(white)
	var points []ebiten.Vertex
	var order []uint32
	for i, c := range corners {
		x, y := p.m.Apply(c[0]*across[0], c[1]*across[1])
		points = append(points, ebiten.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX: float32(float64(in.Min.X) + c[0]*float64(in.Dx())), SrcY: float32(float64(in.Min.Y) + c[1]*float64(in.Dy())),
			ColorR: tint.R(), ColorG: tint.G(), ColorB: tint.B(), ColorA: tint.A(),
		})
		if i >= 2 {
			order = append(order, 0, uint32(i-1), uint32(i))
		}
	}
	p.on.DrawTriangles32(points, order, img, &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha, Filter: ebiten.FilterLinear})
}

func concat(first, then ebiten.GeoM) ebiten.GeoM {
	first.Concat(then)
	return first
}

func darker(c color.RGBA) color.RGBA { return color.RGBA{c.R / 3 * 2, c.G / 3 * 2, c.B / 3 * 2, c.A} }
