package main

import (
	"slices"

	"knifedrop/sim"
)

// criticalLayout gives the two effects separate space so the divider stays
// level across the hand, except on a card whose text wouldn't fit. Leave room
// for counters and the tapered shield.
type criticalLayout struct {
	base, extra    descriptionLines
	divider, lower float64
}

func (k *kit) criticalLayout(f face) criticalLayout {
	bottom := 297.0
	if f.Frame == string(sim.Defend) || f.Uses > 0 || f.Hold > 0 {
		bottom = 271
	}
	// Both halves get the same room, unless the top needs more and the bottom can spare it.
	needs := 196 + k.descriptionLayout(f.Words, smallestType, 191).height()
	spares := bottom - 13 - k.descriptionLayout(f.Critical, smallestType, 185).height()
	y := max((185+bottom)/2, min(needs, spares))
	return criticalLayout{
		base:    k.fitDescription(f.Words, 191, y-195),
		extra:   k.fitDescription(f.Critical, 185, bottom-y-12),
		divider: y, lower: (bottom + y + 10) / 2,
	}
}

// criticalCard leaves the normal effect at full strength even when the
// current target won't trigger the effect below the dots.
func (p pen) criticalCard(f face) {
	l := p.kit.criticalLayout(f)
	p.description(l.base, cardWide/2, (185+l.divider-10-l.base.height())/2, middle)
	p.positionDivider(f, l.divider)
	if f.Aim != 0 {
		if slices.Contains(f.Range, sim.Rank(f.Aim-1)) {
			p.notched(14, l.lower-21, 192, 42, 7, hex("#e3d4ff"))
		} else {
			p = p.faded(.42)
		}
	}
	p.description(l.extra, cardWide/2, l.lower-l.extra.height()/2, middle)
}

// positionDivider maps directly to the six floor dots, including empty
// positions. A ring marks the target independently of the purple fill.
func (p pen) positionDivider(f face, y float64) {
	p.box(20, y-1, 25, 2, hex("#a7967d"))
	p.box(175, y-1, 25, 2, hex("#a7967d"))
	for i := range sim.Ranks {
		x := cardWide/2 + (float64(i)-float64(sim.Ranks-1)/2)*21
		if f.Aim == i+1 {
			p.dot(x, y, 10, ink)
			p.dot(x, y, 8, bone)
		}
		if slices.Contains(f.Range, sim.Rank(i)) {
			p.dot(x, y, 6.25, p.kit.colour(sim.SignBonusCard, onPaper))
		} else {
			p.dot(x, y, 5.8, hex("#907f6a"))
			p.dot(x, y, 3.6, bone)
		}
	}
}
