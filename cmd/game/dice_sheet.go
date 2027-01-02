package main

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
)

// Each die in a sheet has the same places inside its cell, whatever its size.
const (
	dieWide, dieTall = 290., 436.
	tileSize         = 62.
	tilePitch        = 88.
)

// DieCell shows one of your dice and its six faces. The sheet says what you can
// choose: the whole die, each of its faces, or nothing.
func (a *screens) dieCell(p pen, c dialog.Cell) {
	d, choose := a.view.Dice[c.Index], c.Node.Binding()
	p = p.sized(min(c.W/dieWide, c.H/dieTall))
	hot, live := a.dieArea(p, choose, d)
	if !live {
		p = p.shaded(.5)
	}
	p.notched(-dieWide/2, -dieTall/2, dieWide, dieTall, 13, pick(hot, candle, ridge))
	p.notched(-dieWide/2+4, -dieTall/2+4, dieWide-8, dieTall-8, 11, blend(ink, bone, pick(hot, .12, .05)))
	p.fitted(label, 21, -125, -192, 115, bone, left, fmt.Sprintf("Die %d", c.Index+1))
	p.fitted(label, 21, 125, -192, 115, bone, right, a.dieStatus(d))
	d, up := a.dieShown(d)
	p.glow(0, -98, 140, 110, bone, pick(hot, .22, .09))
	p.roll(0, -98, 90, up, atRest(up.Face), pick(hot, candle, ink))
	p.fitted(bold, 28, 0, -5, 262, cream, middle, dieTitle(d))
	for i, face := range d.Faces {
		q, rim := p.toTile(i), ridge
		if choose.Target == dialog.Face {
			q, rim = a.faceLook(q, d.ID, i+1)
		}
		q.faceTile(face, rim)
	}
}

func (p pen) toTile(i int) pen { return p.to(tilePitch*float64(i%3-1), 66+tilePitch*float64(i/3)) }

// DieArea is where you can point at a die or its faces. It says if you're there,
// and if the die has anything to choose. It goes before any drawing, because the
// whole die shows what you point at.
func (a *screens) dieArea(p pen, choose dialog.Binding, d engine.Die) (hot, live bool) {
	if choose.Target == dialog.Face {
		live = a.faceAreas(p, d.ID)
	} else {
		z := a.dieTarget(choose, d)
		a.panelArea(p, z.kind, z.id, -dieWide/2, -dieTall/2, dieWide, dieTall)
		hot, live = a.highlighted(z.kind, z.id), choose.Kind == "" || z.kind == choose.Kind
	}
	_, aimed := a.aimedOn(d.ID)
	return hot || aimed, live
}

// A die that you can't choose still explains itself.
func (a *screens) dieTarget(choose dialog.Binding, d engine.Die) zone {
	z := zone{kind: choose.Kind, id: d.ID}
	if choose.Kind == "spot" {
		z.id = a.spotOn(d.ID, 0)
	}
	if choose.Kind == "" || !a.enabled(z) {
		return zone{kind: "inspectDie", id: d.ID}
	}
	return z
}

// DieShown is how a die would be after what you're about to choose, and the
// face of it to put on top.
func (a *screens) dieShown(d engine.Die) (engine.Die, engine.Roll) {
	if c, ok := a.aimedOn(d.ID); ok {
		d = a.view.Active.Carving.Put(d, c.Branch)
		return d, d.Faces[max(1, c.Branch)-1]
	}
	if rolls := a.rollsOf(d.ID); len(rolls) > 0 {
		return d, rolls[0]
	}
	return d, d.Faces[0]
}

func (a *screens) rollsOf(die engine.ID) (out []engine.Roll) {
	if a.view.Combat == nil {
		return nil
	}
	for _, r := range a.view.Combat.Rolls {
		if r.Die == die {
			out = append(out, r)
		}
	}
	return out
}

// DieStatus says where a die is in this fight. Outside one there's nothing to say.
func (a *screens) dieStatus(d engine.Die) string {
	rolls := a.rollsOf(d.ID)
	switch {
	case slices.ContainsFunc(rolls, func(r engine.Roll) bool { return r.Held }):
		return "Held"
	case len(rolls) > 0:
		return "In tray"
	case d.Resting:
		return "Sits out"
	case d.Spent:
		return "Spent"
	}
	return ""
}

func dieTitle(d engine.Die) string {
	return cmp.Or(d.Name, "Die") + pick(d.Binding == "", "", " · "+d.Binding)
}

// FaceTile is one side of a die, drawn flat with what's carved into it.
func (p pen) faceTile(s engine.Roll, rim color.RGBA) {
	_, tone := p.kit.looks.mark(s.MarkID)
	if s.MarkID == "" {
		tone = bone
	}
	p.notched(-tileSize/2, -tileSize/2, tileSize, tileSize, 9, rim)
	p.notched(-tileSize/2+3, -tileSize/2+3, tileSize-6, tileSize-6, 7, ink)
	p.pips(0, 0, 44, s.Value, tone)
	p.markBadge(s, 0, 32, 27)
	p.enchantBadge(s, 30, -30, 27)
}

// FocusedDie is the one in a sheet that you point at.
func (a *screens) focusedDie() (engine.Die, bool) {
	z := a.focused()
	i := slices.IndexFunc(a.view.Dice, func(d engine.Die) bool { return d.ID == z.id })
	if i < 0 || z.kind != "inspectDie" && z.kind != "borrow" {
		return engine.Die{}, false
	}
	return a.view.Dice[i], true
}

func (a *screens) dieText() string {
	d, ok := a.focusedDie()
	if !ok {
		return ""
	}
	if len(d.Explains) == 0 {
		return dieTitle(d) + "\nNo effects of its own."
	}
	var lines []string
	for _, c := range d.Explains {
		lines = append(lines, engine.DescribeCondition(c)+": "+engine.Sentences(c.Effects))
	}
	return strings.Join(lines, "\n")
}
