package main

import (
	"math"

	"knifedrop/look"
)

// An effect that lasts can have a picture. It's a halo: it stays behind someone's head, however they move.

// halo comes down onto their head, and turns. When they lose it, it goes back up.
func (a *playfield) halo(p pen, who *actor, tall float64, each ailment) {
	const lifts, turns = 70, .006 // how high it starts, and how many degrees it turns in a millisecond
	img := p.kit.picture("effects/" + each.Picture)
	if img == nil {
		return
	}
	on, wide := p.standing(who, floor, tall, a.now).crowned(who, tall, each.Size)
	if !a.prefs.Still {
		on = on.to(0, (each.is-1)*lifts).turned(a.now * turns)
	}
	on.faded(each.is).picture(img, -wide/2, -wide/2, wide, wide)
}

// crowned is where a halo goes: the middle of someone's head, in the steps of their drawing, and how
// wide it is there. It isn't as big for its head on someone with a very big one, or it'd reach whoever's next to them.
func (p pen) crowned(who *actor, tall, most float64) (pen, float64) {
	const fits = 1.025 // how much wider it is than how wide and tall their head is, added together
	head := p.kit.head(who.puppet)
	wide := min(most, fits*(head.right-head.left+head.bottom-head.top))
	middle := min((head.top+head.bottom)/2, look.Feet[1]-wide/2) // some heads are nearly on the floor
	at := p.kit.bones
	who.puppet.StandInto(at, who.pose)
	q := p.sized(tall/look.Tall).to(-look.Feet[0], -look.Feet[1]).moved(at[head.bone])
	return q.to((head.left+head.right)/2, middle), wide
}

// box is where some parts of someone are in their drawing.
type box struct {
	bone                     string
	left, top, right, bottom float64
}

// head is someone's head, or their chest if they haven't got one.
func (k *kit) head(who *look.Puppet) box {
	if head := k.around(who, "head"); head.left < head.right {
		return head
	}
	return k.around(who, "chest")
}

// around is a box that fits round everything that's pinned to a bone.
func (k *kit) around(who *look.Puppet, bone string) box {
	b := box{bone, math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	names := k.partNames(who)
	for i, part := range who.Parts {
		img := k.picture(names[i])
		if part.Bone != bone || img == nil {
			continue
		}
		size := img.Bounds().Size()
		b.left, b.top = min(b.left, part.X), min(b.top, part.Y)
		b.right, b.bottom = max(b.right, part.X+float64(size.X)/who.Scale), max(b.bottom, part.Y+float64(size.Y)/who.Scale)
	}
	return b
}
