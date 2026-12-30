package main

import (
	"image/color"
	"math"
	"slices"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Someone who's on fire looks like it, for as long as they are. assets/look/moves/auras.lua says
// which auras you can see like this, and how.

// ailment is an aura that you can see on someone.
type ailment struct {
	look.Effect
	aura      sim.AuraID
	by        sim.Subject // the enemy who gave it to them, if one did
	is, goal  float64     // how strong it looks, from 0 to 1, and how strong it's going to
	since     float64     // when they last got some of it
	stacks    int
	place     float64    // how many others hover in the same spot before it, on its way there when one goes
	tint      color.RGBA // the colour of a picture that hovers, on its way to the one for this many stacks
	crossings []crossing // the ones on their way here from someone else
}

// strength is how strong some stacks of an aura look. Even one is easy to see.
func strength(e look.Effect, stacks int) float64 {
	return .4 + .6*min(1, float64(max(1, stacks))/float64(e.Full))
}

// suffer is everything that someone has now. Whatever isn't there any more fades away.
func (a *app) suffer(who *actor, auras []player.Aura) {
	for i := range who.ails {
		who.ails[i].goal = 0
	}
	for _, each := range auras {
		a.afflict(who, each)
	}
}

// Reconcile the overlay without restarting it. Only an explicit gain should
// reset its animation when a new view contains the same aura.
func (a *app) afflict(who *actor, has player.Aura) *ailment {
	effect, ok := a.kit.look.Wears(string(has.ID))
	if !ok {
		return nil
	}
	i := slices.IndexFunc(who.ails, func(o ailment) bool { return o.aura == has.ID })
	if i < 0 {
		i = len(who.ails)
		who.ails = append(who.ails, ailment{Effect: effect, aura: has.ID, since: a.now})
	}
	visible := &who.ails[i]
	visible.goal, visible.by, visible.stacks = strength(effect, has.Stacks), has.By, has.Stacks
	if i == len(who.ails)-1 && visible.is == 0 {
		visible.tint = visible.hue()
	}
	return visible
}

// catches is someone getting an aura, before the screen's caught up with everything else.
func (a *app) catches(who sim.Subject, has player.Aura) {
	on := a.people[who]
	if on == nil || on.died != 0 || a.next == nil {
		return
	}
	if visible := a.afflict(on, has); visible != nil {
		visible.since = a.now
		a.crosses(on, visible)
	}
	if by := has.By; by != sim.You && a.people[by] != nil && a.guards(*a.next, by) {
		a.people[by].settle("guard", a.now)
	}
}

// Fade the matching overlay, even if several auras share a display name.
func (a *app) loses(e sim.Event) {
	if on := a.people[e.Who]; on != nil {
		if visible := first(on.ails, func(o ailment) bool { return o.aura == e.Aura }); visible != nil {
			visible.fades(a.waits(*visible))
		}
	}
}

// fades is losing it, unless it has somewhere to go.
func (o *ailment) fades(waits bool) {
	if !waits {
		o.goal = 0
	}
}

func auraByID(auras []player.Aura, id sim.AuraID) *player.Aura {
	return first(auras, func(a player.Aura) bool { return a.ID == id })
}

func aurasIn(v player.View, who sim.Subject) []player.Aura {
	if foe := enemyIn(v, who); foe != nil {
		return foe.Auras
	}
	return pick(who == sim.You, v.Auras, nil)
}

// links joins everyone to whoever's giving them something, behind them all.
func (a *playfield) links(p pen) {
	for _, who := range a.people {
		for _, each := range who.ails {
			if from := a.people[each.by]; each.by != sim.You && from != nil && from != who && each.Link.Shader != "" {
				l := each.Link
				p.faded(each.is).cast(look.Effect{Shader: l.Shader, Colour: l.Colour, Size: l.Size * bigger}, beam{
					from: from.chest(foeTall), to: who.chest(foeTall), t: a.steps(l.Takes), seed: float64(each.by), much: each.is,
				})
			}
		}
	}
}

// guards is whether an enemy's keeping up something that you can see a link to.
func (a *app) guards(v player.View, who sim.Subject) bool {
	return slices.ContainsFunc(v.Enemies, func(e player.Enemy) bool {
		return slices.ContainsFunc(e.Auras, func(each player.Aura) bool {
			effect, ok := a.kit.look.Wears(string(each.ID))
			return ok && effect.Link.Shader != "" && each.By == who
		})
	})
}

// ail moves how strong each one looks towards how strong it is.
func (a *actor) ail(dt float64) {
	for i := range a.ails {
		each := &a.ails[i]
		if len(each.crossings) > 0 {
			each.arrive(dt)
			continue
		}
		each.is += (each.goal - each.is) * min(1, dt/160)
		each.tint = blend(each.tint, each.hue(), min(1, dt/160))
		each.place += (float64(a.before(i)) - each.place) * min(1, dt/160)
	}
	a.ails = slices.DeleteFunc(a.ails, func(o ailment) bool { return o.goal == 0 && o.is < .02 })
}

// ailing draws someone, with whatever's wrong with them behind them and in front.
func (a *playfield) ailing(p pen, who *actor, tall float64) {
	a.ailments(p, who, tall, false)
	p.actor(who, floor, tall, a.now)
	a.skins(p, who, tall)
	a.ailments(p, who, tall, true)
}

func (a *playfield) ailments(p pen, who *actor, tall float64, front bool) {
	var edge float64 // outer edge of the previous marker, including its opening animation
	for i, each := range who.ails {
		if each.Overhead {
			if front {
				edge = a.overheadAura(p, who, tall, each, edge)
			}
			continue
		}
		seed := who.came/997 + float64(i)*7 + who.goal/ranksApart // so nobody burns in time with anyone else
		a.bodyAura(p, who, tall, each, seed, front)
	}
}

// Body effects wrap around the puppet. Their shaders may need both
// passes, while each picture or drop belongs to just one side.
func (a *playfield) bodyAura(p pen, who *actor, tall float64, each ailment, seed float64, front bool) {
	if each.Shader != "" {
		a.shaded(p.standing(who, floor, tall, a.now), who, tall, each, seed, front)
	}
	if front {
		a.dripping(p, who, tall, each, seed)
	} else if each.Picture != "" {
		a.pictured(p, who, tall, each)
	}
}

// pictured is the picture of one, if it has one.
func (a *playfield) pictured(p pen, who *actor, tall float64, each ailment) {
	if each.Hovers != "" {
		a.hovering(p, who, tall, each)
		return
	}
	a.halo(p, who, tall, each)
}

// shaded is the shader's part of one, from the middle of someone's feet.
func (a *playfield) shaded(p pen, who *actor, tall float64, each ailment, seed float64, front bool) {
	switch {
	case !each.Skin:
		p.sized(tall/drawnFor).ailment(each, who.top(drawnFor), a.steps(each.Takes), seed, front)
	case front:
		t := pick(a.prefs.Still, 1, (a.now-each.since)/each.Takes) // from when they got it, so that it can start with something
		p.faded(each.is).skin(flare{Effect: each.Effect, seed: seed, flip: who.puppet.Faces != "right"}, who, tall, t)
	}
}

// steps is how far something that lasts has got. It starts again after a long time, so the shader
// never has to count too high.
func (a *playfield) steps(takes float64) float64 {
	if a.prefs.Still {
		return 0
	}
	return math.Mod(a.now/takes, 512)
}

// ailment draws in a box that stands on the floor, from the middle of someone's feet, or one that's
// around the top of their head.
func (p pen) ailment(each ailment, top, t, seed float64, front bool) {
	half, middle := each.Size/2, 14-each.Size/2
	if each.High {
		middle = each.Size*aboveMiddle - top
	}
	p.faded(each.is*2.5).cast(each.Effect, beam{
		from: look.Point{-half, middle}, to: look.Point{half, middle}, t: t, seed: seed, much: each.is, part: pick(front, before, behind),
	})
}

// dripping is drops that run down someone, fall off, and dry on the floor. Where each one is only
// depends on when it is, so there's nothing to keep.
func (a *playfield) dripping(p pen, who *actor, tall float64, each ailment, seed float64) {
	from := bleeds(who.puppet)
	if each.Drips.Count == 0 || len(from) == 0 {
		return
	}
	body := pen{alpha: 1, kit: a.kit}.standing(who, floor, tall, a.now).sized(tall/look.Tall).to(-look.Feet[0], -look.Feet[1])
	at := who.puppet.Stand(who.pose)
	many := int(math.Ceil(float64(each.Drips.Count) * each.is))
	for i := range many {
		turn, t := math.Modf(a.steps(each.Takes) + chance(seed, i))
		luck := func(n int) float64 { return chance(seed+turn*3.7, i*5+n) }
		part := from[int(luck(1)*float64(len(from)))]
		img := a.kit.picture(partOf(who.puppet, part))
		if img == nil {
			continue
		}
		size := img.Bounds().Size()
		x := part.X + float64(size.X)/who.puppet.Scale*(.3+.4*luck(2))
		y := part.Y + float64(size.Y)/who.puppet.Scale*(.3+.35*luck(3))
		on := body.moved(at[part.Bone])
		sx, sy := on.m.Apply(x, y)
		p.faded(each.is*2).drip(look.Point{sx, sy}, t*each.Takes, each, .6+.4*luck(4))
	}
}

// bleeds is the parts of someone that a drop can start from: their body and head, or all of them if
// they aren't made like that.
func bleeds(who *look.Puppet) []look.Part {
	from := slices.DeleteFunc(slices.Clone(who.Parts), func(part look.Part) bool { return part.Bone != "chest" && part.Bone != "head" })
	return pick(len(from) == 0, who.Parts, from)
}

// chance is a number from 0 to 1 that's always the same for the same two.
func chance(seed float64, n int) float64 {
	_, part := math.Modf(math.Abs(math.Sin(seed*12.9898+float64(n)*78.233) * 43758.5453))
	return part
}

// drip is one drop, this long after it started.
func (p pen) drip(from look.Point, since float64, each ailment, size float64) {
	const runs, along = .42, 26.0 // how much of its time it spends on them, and how far it gets
	size *= each.Drips.Size * bigger
	c := hex(each.Colour)
	on := each.Takes * runs
	if since < on {
		t := since / on
		far := along * t * t
		p.shape(darker(c), from[0]-size*.28, from[1], from[0]+size*.28, from[1], from[0]+size*.4, from[1]+far, from[0]-size*.4, from[1]+far)
		p.bead(from[0], from[1]+far, size*min(1, t*4), c)
		return
	}
	d := drop{falling{from: look.Point{from[0], from[1] + along}, ground: floor + 6 + 20*size/each.Drips.Size, since: on}, size}
	if !d.down(since) {
		at, _ := d.at(since)
		p.bead(at[0], at[1], size, c)
		return
	}
	left := (each.Takes - since) / (each.Takes - on - d.lands())
	p.faded(left*2).stain(d, darker(c), since)
}

// bead is a drop with a point at the top.
func (p pen) bead(x, y, size float64, c color.RGBA) {
	p.shape(c, x, y-size*1.7, x+size*.62, y-size*.3, x+size*.7, y+size*.3, x+size*.35, y+size*.8, x-size*.35, y+size*.8, x-size*.7, y+size*.3, x-size*.62, y-size*.3)
}
