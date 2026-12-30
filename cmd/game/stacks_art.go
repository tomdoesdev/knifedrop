package main

import (
	"cmp"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// A Lua art key can replace the whole illustration. Otherwise the same
// room, actors and prop art work for an entirely new encounter.
type stackPaint struct {
	edge, ribbon color.RGBA
	background   string
}

func paintFor(c player.StackCard) stackPaint {
	switch {
	case c.Elite || c.Kind == sim.KeeperCard:
		return stackPaint{stackPurple, eliteRibbon, "stacks/back/elite"}
	case c.Kind == sim.Monsters:
		return stackPaint{rose, fightRibbon, "stacks/back/fight"}
	case c.Merchant:
		return stackPaint{candle, shopRibbon, "stacks/back/event"}
	case c.Kind == sim.Prize:
		return stackPaint{aqua, prizeRibbon, "stacks/back/treasure"}
	default:
		return stackPaint{coinGood, eventRibbon, "stacks/back/event"}
	}
}

func paintingOf(c player.StackCard) string {
	return "stacks/" + cmp.Or(c.Art, string(c.ID))
}

// Preload only art published in this frame, including remembered cards
// so reading the same reminder never stalls on a fresh image decode.
func (k *kit) soonStacks(s *player.Stacks) {
	if len(s.Piles) > 0 {
		k.prepare("stacks/table")
	}
	for _, pile := range s.Piles {
		k.prepare("stacks/piles/" + pile.Art)
		k.prepareStack(pile.Top)
		k.prepareStack(pile.Below)
	}
	k.prepareStack(s.Keeper)
	for _, t := range s.Tools {
		k.prepare("stacks/gear/" + t.Art)
	}
}

func (k *kit) prepareStack(c *player.StackCard) {
	if c == nil {
		return
	}
	k.prepare(paintingOf(*c), paintFor(*c).background)
	k.prepare(k.roomArt(c.RowCard)...)
}

// The foreground is clipped to the portrait with a sub-image so a tall
// weapon or a modded puppet can never cover the next pile's controls.
func (p pen) portrait(w, h float64) pen {
	x, y := p.m.Apply(0, 0)
	u, v := p.m.Apply(w, h)
	clip := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(u)), int(math.Ceil(v)))
	p.on = p.on.SubImage(clip).(*ebiten.Image)
	return p
}

func (a *runUI) illustration(p pen, c player.StackCard) {
	const width, height = 480., 360.
	if img := a.kit.picture(paintingOf(c)); img != nil {
		p.picture(img, 0, 0, width, height)
		return
	}
	q := p.portrait(width, height)
	q.picture(a.kit.picture(paintFor(c).background), 0, 0, width, height)
	if len(c.Who) > 0 {
		a.stackParty(q, c)
		return
	}
	img := a.kit.picture(pick(c.Kind == sim.Stopping, "stops/", "board/") + string(c.ID))
	if img == nil {
		q.symbol(rowSign(c.RowCard), 240, 197, 150, cream)
		return
	}
	h := pick(c.Kind == sim.Stopping, 285., 320.)
	w := h * float64(img.Bounds().Dx()) / float64(img.Bounds().Dy())
	q.picture(img, (width-w)/2, 348-h, w, h)
}

// Bring the front rank closer to the viewer and keep the others in a
// little shadow. Everyone uses their normal breathing pose and still mode.
func (a *runUI) stackParty(p pen, c player.StackCard) {
	n := len(c.Who)
	for i := n - 1; i >= 0; i-- {
		id := string(c.Who[i])
		who := a.kit.puppet(id)
		x := 240 + (float64(i)-float64(n-1)/2)*418/float64(n)
		size := pick(i == 0, 360., 300.)
		h := min(size*look.Tall/max(who.Head(), 250.), 445.)
		x, floor, h := inPortrait(who, x, i, n, h)
		q := p.shaded(pick(i == 0, 0., .16))
		if floor < 360 {
			q.to(x, floor).stretched(1, .12).dot(0, 0, 132, faint(ink, .55))
		}
		q.puppet(who, a.breathing(id, c.Num*7+i), x, floor, h)
	}
}

// A hound's head can be a full body length left of its feet. Bring
// those heads inside the frame and stagger packs so each face is visible.
func inPortrait(who *look.Puppet, x float64, i, n int, h float64) (float64, float64, float64) {
	if _, fourLegged := who.Bones["leg_c"]; !fourLegged {
		return x, 392, h
	}
	head := first(who.Parts, func(part look.Part) bool { return part.Bone == "head" })
	if head == nil {
		return x, 392, h
	}
	h = min(h, 332)
	x = max(x, (look.Feet[0]-head.X)*h/look.Tall+5)
	if i == 0 {
		return x, 351, h
	}
	// Raise the middle rank to separate the silhouettes of small animals.
	floor := max(pick(i == 1 && n > 2, 228., 320.), 58+who.Head()*h/look.Tall)
	return x + 45, floor, h
}

// Tilt only the backs. The upright face stays aligned with its hit zones.
func (p pen) backs(n int) {
	for i := min(n-1, 3); i > 0; i-- {
		j := float64(i)
		q := p.to(250, 333+12*j).turned(pick(i%2 == 0, -3., 2.)).to(-250, -333)
		q.notched(-5, -5, 510, 676, 28, ink)
		q.notched(0, 0, 500, 666, 24, ridge)
		q.notched(3, 3, 494, 660, 21, trayFloor)
		q.notched(10, 10, 480, 646, 17, boneBlack)
		q.notched(13, 13, 474, 640, 14, cardFace)
		for k := -2; k <= 2; k++ {
			q.diamond(250+float64(k)*42, 638, 9, boneBlack)
		}
	}
}
