package main

import (
	"cmp"
	"fmt"
	"image/color"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// All face geometry is local to a 500 x 666 card. Review and approach
// reuse the same layout without registering the actions of a live pile.
const faceWidth, faceHeight = 500., 666.

func (a *stackScene) draw(p pen) {
	a.backdrop(p, "stacks/table", 0)
	a.everywhere("stone", a.clearSelection)
	for i, pile := range a.view.Row.Stacks.Piles {
		a.stack(p, i, pile)
	}
	a.atBottom(p, a.belt)
	a.topBar(p)
}

func (a *stackScene) stack(p pen, i int, pile player.Stack) {
	x := wide/2 + float64(i-1)*554
	y := 146.
	if a.focus == i+1 && !a.prefs.Still {
		y -= 7
	}
	a.pileLabel(p, x, i, pile)
	if pile.Top == nil {
		p.write(label, 31, x, 500, fog, middle, "Empty")
		return
	}
	z := zone{id: stackZone("stack", i+1), x: x - faceWidth/2, y: y, w: faceWidth, h: faceHeight}
	q := p.to(z.x, z.y)
	q.backs(pile.Depth)
	if !a.prefs.Still {
		q = q.to(0, -max(0, a.revealed[i]-a.now)*.12)
	}
	if a.selected() {
		a.target(q, z, i, *pile.Top)
	} else {
		a.face(q, z, i, pile)
	}
	if pile.Below != nil {
		a.reminder(p, x, i, *pile.Below)
	}
}

// The stack heading belongs to the pile even when its cards change places.
func (a *stackScene) pileLabel(p pen, x float64, i int, pile player.Stack) {
	y := 105.
	k := pick(a.focus == i+1, candle, bone)
	name := cmp.Or(pile.Name, "Stack")
	w := min(294., a.kit.width(bold, 32, name))
	for _, dir := range []float64{-1, 1} {
		p.to(x, y).stretched(dir, 1).box(w/2+62, -1, 128-w/4, 2, ridge)
	}
	if img := a.kit.picture("stacks/piles/" + pile.Art); img != nil {
		p.tinted(img, x-w/2-45, y-20, 40, 40, k)
	}
	p.fitted(bold, 32, x, y-1, w, k, middle, name)
	p.notched(x+w/2+13, y-17, 35, 34, 6, slate)
	p.write(label, 22, x+w/2+30, y, k, middle, fmt.Sprint(i+1))
}

// An entire highlighted target routes to the item. Even a click at the
// former Pass button can never give up a room during targeting.
func (a *stackScene) target(p pen, z zone, i int, c player.StackCard) {
	t := a.equipment()
	cmd := t.Targets[i]
	lit := cmd != nil
	style := styleFor(*t)
	k := pick(lit, style.tint, slate)
	a.encounter(p.shaded(pick(lit, 0., .48)), c, k)
	p.stackAction(pick(lit, style.verb, "Unavailable"), k, pick(lit, ink, bone), style.icon, lit && i+1 == a.focus)
	z.do = a.action(i, cmd)
	a.zone(z)
}

func (a *stackScene) face(p pen, z zone, i int, pile player.Stack) {
	c := *pile.Top
	tone := paintFor(c)
	lit := i+1 == a.focus
	a.encounter(p, c, pick(lit, cream, tone.edge))
	p.stackAction(c.Action, tone.ribbon, cream, rowSign(c.RowCard), lit)
	z.do = a.action(i, pile.Use)
	z.tip = stackTip(c)
	a.zone(z)
	if pile.Pass == nil {
		return
	}
	pass := zone{id: stackZone("pass", i+1), x: z.x + 350, y: z.y + 24, w: 126, h: 51}
	pass.do = a.action(i, pile.Pass)
	pass.tip = saying("Pass "+c.Name, "Give up this card for the run and uncover the next one.")
	p.notched(350, 24, 126, 51, 9, pick(a.hot(pass.id), rose, pale))
	p.notched(352, 26, 122, 47, 7, pick(a.hot(pass.id), fightRibbon, ink))
	p.symbol("no", 377, 50, 23, cream)
	p.write(label, 26, 433, 50, cream, middle, "Pass")
	a.zone(pass)
}

// Keep opening effects available at native text size, even for a mixed
// team with a long list of Lua auras.
func stackTip(c player.StackCard) func() *tip {
	return func() *tip {
		t := says(c.Name, c.Text, c.Reward)
		t.prose(c.Why...)
		t.prose(c.Warning)
		return t
	}
}

func (a *runUI) encounter(p pen, c player.StackCard, edge color.RGBA) {
	tone := paintFor(c)
	p.notched(-5, -5, 510, 676, 25, ink)
	p.notched(0, 0, 500, 666, 20, edge)
	p.notched(4, 4, 492, 658, 17, stackInk)
	a.illustration(p.to(10, 10), c)
	p.notched(23, 24, 174, 51, 8, faint(ink, .92))
	p.symbol(rowSign(c.RowCard), 52, 50, 32, tone.edge)
	p.fitted(label, 23, 80, 50, 103, tone.edge, left, strings.ToUpper(c.Label))
	if c.Kind == sim.Monsters {
		p.notched(324, 24, 152, 51, 8, faint(ink, .92))
		p.fitted(label, 24, 400, 50, 137, cream, middle, fmt.Sprintf("Danger %d", c.Danger))
	}
	p.box(10, 370, 480, 78, tone.ribbon)
	p.box(10, 370, 480, 2, tone.edge)
	p.box(10, 447, 480, 2, tone.edge)
	p.fitted(bold, 41, 250, 408, 416, cream, middle, c.Name)
	p.diamond(36, 410, 7, tone.edge)
	p.diamond(464, 410, 7, tone.edge)
	p.encounterText(c)
}

// Display the price at the moment it is paid. A shop that has already
// received its first payment can be used freely for the rest of this level.
func threatLine(c player.StackCard) string {
	switch {
	case c.Merchant && c.Threat > 0:
		return fmt.Sprintf("+%d threat on first purchase", c.Threat)
	case c.Merchant:
		return "No further threat"
	case c.Kind == sim.Monsters:
		return fmt.Sprintf("+%d threat on victory", c.Threat)
	case c.Threat > 0:
		return fmt.Sprintf("+%d threat", c.Threat)
	default:
		return "No threat"
	}
}

func (p pen) encounterText(c player.StackCard) {
	if c.Kind == sim.KeeperCard {
		p.fitted(label, 27, 250, 486, 442, bone, middle, c.Summary)
		p.write(plain, 26, 250, 536, stackPurple, middle, "Defeat the Keeper to escape")
		return
	}
	if c.Reward != "" {
		p.fitted(label, 25, 250, 477, 449, cream, middle, c.Summary)
		p.fitted(label, 24, 250, 507, 449, candle, middle, c.Reward)
	} else {
		p.fittedParagraph(25, 250, 462, 440, 62, cream, c.Summary)
	}
	charge := threatLine(c)
	width := min(395., p.kit.width(label, 25, charge))
	y := pick(c.Warning != "", 537., 549.)
	p.symbol(sim.SignThreat, 250-width/2-20, y, 28, stackPurple)
	p.fitted(label, 25, 250+17, y, width, stackPurple, middle, charge)
	p.fitted(label, 23, 250, 565, 452, rose, middle, c.Warning)
}

func (p pen) stackAction(name string, bg, fg color.RGBA, sign string, lit bool) {
	line := min(348., p.kit.width(bold, 34, name))
	if lit {
		p.notched(18, 579, 464, 70, 15, cream)
	}
	p.notched(21, 582, 458, 64, 13, bg)
	p.symbol(sign, 250-line/2-20, 614, 33, fg)
	p.fitted(bold, 34, 250+24, 612, line, fg, middle, name)
}

// Known cards move by physical copy. A displaced top can be reviewed
// after a blind swap even if the player still owns a Lantern charge.
func (a *stackScene) reminder(p pen, x float64, i int, c player.StackCard) {
	z := zone{id: stackZone("below", i+1), x: x - 215, y: 844, w: 430, h: 58}
	if !a.selected() {
		z.do = func() { a.review(i) }
		z.tip = saying("Review "+c.Name, "Or press R while this stack is selected")
	}
	k := pick(a.hot(z.id), cream, candle)
	p.notched(z.x, z.y, z.w, z.h, 12, k)
	p.notched(z.x+3, z.y+3, z.w-6, z.h-6, 10, ink)
	p.symbol(rowSign(c.RowCard), x-177, 873, 30, k)
	p.fitted(label, 26, x+20, 873, 331, k, middle, "Below · "+c.Name)
	a.zone(z)
}
