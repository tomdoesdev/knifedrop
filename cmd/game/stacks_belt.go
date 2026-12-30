package main

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"knifedrop/player"
	"knifedrop/sim"
)

// Keep progress visible during fights and rewards, even when the next
// cards remain concealed until the current choice has settled.
func progress(r *player.Row) string {
	if s := r.Stacks; s != nil {
		return fmt.Sprintf("%d of %d fights won", s.Wins, s.Goal)
	}
	return whichGrid(r)
}

func (a *runUI) stackProgress(p pen, s *player.Stacks) {
	if a.view.Row.Keeper {
		p.write(label, 27, 205, 32, candle, left, "Final fight")
		p.symbol(sim.SignCollar, 427, 32, 35, bone)
		p.write(label, 25, 462, 32, bone, left, fmt.Sprintf("Collars found · %d", a.view.Row.Collars))
		a.zone(zone{id: "progress", x: 181, y: 6, w: 612, h: 54, tip: saying("Keeper", "Collars make the Keeper easier to hurt.")})
	} else {
		a.toCamp(p, s)
	}
	if !a.fighting() {
		p.symbol("heart", 1260, 32, 36, rose)
		p.write(bold, 29, 1292, 32, cream, left, fmt.Sprintf("%d/%d", a.view.Health, a.view.MaxHealth))
		a.zone(zone{id: "vitals", x: 1238, y: 6, w: 208, h: 54, tip: func() *tip { return a.aboutYou() }})
	}
}

// The goal belongs to the level, and an intercepted level has no Camp.
func (a *runUI) toCamp(p pen, s *player.Stacks) {
	p.write(label, 27, 205, 32, pale, left, fmt.Sprintf("%d/%d wins", s.Wins, s.Goal))
	step := min(38., 260./float64(s.Goal))
	for i := range s.Goal {
		x := 365. + step*float64(i)
		p.diamond(x, 32, min(13, step*.4), boneBlack)
		p.diamond(x, 32, min(10, step*.31), pick(i < s.Wins, lamp, ink))
	}
	p.symbol(sim.SignCamping, 680, 32, 35, bone)
	p.write(label, 25, 712, 32, bone, left, "Camp")
	a.zone(zone{id: "progress", x: 181, y: 6, w: 612, h: 54, tip: saying(progress(a.view.Row), "All victories count. At full threat, the Keeper comes before Camp.")})
}

// The belt uses the current loadout. No equipment slots are occupied by
// exploration items, and an empty loadout leaves just the normal gear.
func (a *stackScene) belt(p pen) {
	p.box(0, 917, wide, 163, faint(ink, .93))
	p.box(0, 917, wide, 3, ridge)
	a.equipmentButton(p, 942)
	tools := a.view.Row.Stacks.Tools
	start := wide - 20 - float64(len(tools))*401
	for i, t := range tools {
		a.itemButton(p, start+float64(i)*401, i, t)
	}
	a.instructions(p, start)
}

func (a *stackScene) instructions(p pen, end float64) {
	if t := a.equipment(); t != nil {
		p.fitted(bold, 32, 310, 971, end-520, candle, left, "Choose a stack for "+t.Name)
		p.fitted(label, 24, 310, 1020, end-520, bone, left, t.Text)
		a.smallButton(p, "cancel", end-108, 995, "Cancel", a.clearSelection, saying("Cancel", "Or press Esc"))
		return
	}
	title, hint := "Choose a stack", "1–3  Choose   ·   Arrows  Focus   ·   E  Equipment"
	switch {
	case a.view.Row.Stacks.Wins+1 == a.view.Row.Stacks.Goal:
		title = "Last fight on this level"
		hint = "After rewards, all remaining shops and rooms expire."
	case a.now < a.until:
		title = a.message
	case a.focus != 0:
		if p := a.view.Row.Stacks.Piles[a.focus-1]; p.Top != nil {
			hint = stackKeys(p)
			title = p.Top.Name
			if len(p.Top.Why) > 0 {
				title = p.Top.Why[0]
			}
		}
	}
	x := (260 + end) / 2
	p.fitted(bold, 32, x, 971, end-330, candle, middle, title)
	p.fitted(label, 24, x, 1020, end-330, bone, middle, hint)
}

// Only advertise the shortcuts that work on this particular face.
func stackKeys(p player.Stack) string {
	hint := "Enter  " + p.Top.Action
	if p.Pass != nil {
		hint += "   ·   X  Pass"
	}
	if p.Below != nil {
		hint += "   ·   R  Review"
	}
	return hint
}

// Keep the same visual language on the belt and its targets, including
// a built-in symbol when the item has no custom illustration.
type toolStyle struct {
	verb, icon string
	key        ebiten.Key
	tint       color.RGBA
}

func styleFor(t player.Tool) toolStyle {
	switch t.Effect {
	case "peek":
		return toolStyle{"Look beneath", "find", ebiten.KeyL, candle}
	case "swap":
		return toolStyle{"Swap top two", "swap", ebiten.KeyH, coinGood}
	}
	return toolStyle{t.Name, "tool", ebiten.KeyT, bone}
}

// A spent item stays in place as a reminder. An invalid target does not
// spend a charge and the player can still switch to the other item.
func (a *stackScene) itemButton(p pen, x float64, i int, t player.Tool) {
	z := zone{id: stackZone("tool", i+1), x: x, y: 942, w: 382, h: 102}
	q := p.to(x, z.y)
	style := styleFor(t)
	k := style.tint
	if readyTool(t) {
		z.do = func() { a.aim(i + 1) }
	} else {
		q = q.faded(.58)
	}
	selected := a.tool == i+1
	q.notched(-4, -4, z.w+8, z.h+8, 17, pick(selected || a.hot(z.id), k, ridge))
	q.notched(0, 0, z.w, z.h, 13, pick(selected, slate, stackInk))
	if img := a.kit.picture("stacks/gear/" + t.Art); img != nil {
		q.picture(img, 4, 3, 96, 96)
	} else {
		q.symbol(style.icon, 52, 52, 62, k)
	}
	q.fitted(bold, 31, 108, 32, 185, k, left, t.Name)
	count := pick(t.Left == 0, "Used", fmt.Sprintf("%d/%d", t.Left, t.Max))
	q.fitted(label, 24, 358, 32, 70, bone, right, count)
	key := toolKey(a.view.Row.Stacks.Tools, i)
	q.fitted(label, 23, 108, 72, 250, bone, left, key.String()+"  ·  "+style.verb)
	z.tip = saying(t.Name, t.Text, "Recharges each level.")
	a.zone(z)
}

// Reusing the encounter body leaves all interactive controls behind
// the panel. Reviewing a known card never sends a second command.
type peekPanel struct {
	*runUI
	above string
	card  player.StackCard
}

func (a *peekPanel) panelKeys() { a.onEnter("return") }

func (a *peekPanel) draw(p pen) {
	a.veil(p, faint(ink, .89))
	p.glow(960, 482, 562, 554, lamp, .33)
	p.fitted(bold, 43, 960, 99, 1120, candle, middle, "Beneath "+a.above)
	q := p.to(710, 164)
	a.encounter(q, a.card, candle)
	q.fitted(label, 25, 250, 616, 440, bone, middle, "Still beneath the top card")
	a.zone(zone{id: "peek", x: 710, y: 164, w: 500, h: 666, tip: stackTip(a.card)})
	a.bigButton(p, "return", 960, 935, sim.SignStarting, "Back to table", true, a.pop)
}

// The Keeper is a mandatory single encounter. The approach exposes the
// regular loadout and imbuing controls but has no travel or tool actions.
type keeperScene struct{ roomScene }

func (a *keeperScene) keys() {
	if !a.onEnter("go") && a.pressed(ebiten.KeyE) {
		a.press1("gear")
	}
}

func (a *keeperScene) draw(p pen) {
	a.hall(p)
	a.veil(p, faint(ink, .4))
	a.standAt(p, walkAt)
	a.atTop(p, a.bar)
	p.notched(780, 102, 1040, 754, 24, faint(ink, .87))
	s := a.view.Row.Stacks
	c := *s.Keeper
	p.fitted(bold, 52, 1300, 165, 960, candle, middle, c.Name)
	a.illustration(p.to(1012, 220).sized(1.2), c)
	p.fitted(label, 29, 1300, 704, 930, cream, middle, c.Summary)
	p.fitted(label, 27, 1300, 766, 936, bone, middle, "Ready your equipment and imbue your cards before the final fight.")
	p.fitted(label, 25, 1300, 810, 936, candle, middle, "E  Equipment   ·   I  Your cards   ·   Enter  Fight")
	a.gearButton(p)
	a.bigButton(p, "imbue", 610, 990+a.spare(), sim.SignImbuing, "Your cards", a.hud.imbue, a.openOwn)
	a.bigButton(p, "go", 1300, 990+a.spare(), "fang", "Fight", true, func() { a.do(*s.Fight) })
	a.zone(zone{id: "keeper", x: 780, y: 102, w: 1040, h: 754, tip: stackTip(c)})
}

func (a *keeperScene) tick() { a.walkIn(walkAt) }
