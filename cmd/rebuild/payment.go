package main

import (
	"fmt"
	"knifedrop/engine"
	"strings"
)

// The tray can directly express a simple payment. Never silently pick
// the rest of a combination or the target of an enchantment.
func simple(c engine.Command, s selection, target engine.ID) bool {
	return matches(c, s.card, s.roll) && c.Roll == s.roll && c.Modify == 0 && c.Extra[0] == 0 && c.Target == target
}
func (a *screens) needsChoice() bool {
	for _, c := range a.choices {
		if a.complex(c) {
			return true
		}
	}
	return false
}
func (a *screens) complex(c engine.Command) bool {
	if !matches(c, a.aim.card, a.aim.roll) {
		return false
	}
	return (c.Roll == 0 || a.aim.roll != 0) && (c.Modify != 0 || c.Extra[0] != 0)
}

func stakes(f engine.Forecast) string {
	if f.Uncertain {
		return "Incoming unknown"
	}
	return fmt.Sprintf("%d incoming%s", f.Incoming, pick(f.Lethal, " · Lethal", ""))
}

// List complete, legal choices keyed by the original command index. The
// player can change the first roll or cancel without spending anything.
func (a *screens) payments(p pen) {
	p.fitted(bold, 58, 960, 92, 1420, bone, middle, "Choose a payment and target")
	p.fitted(label, 27, 960, 164, 1600, candle, middle, "Dice are numbered from left to right. Choose a row to play.")
	b := a.view.Combat
	n := 0
	for i, c := range a.choices {
		if !a.complex(c) {
			continue
		}
		if n/6 == a.page {
			y := 243 + float64(n%6)*116
			f := a.forecast(c)
			a.link(p, "exact", engine.ID(i), 960, y, 1450, paymentLabel(b, c))
			p.fitted(label, 25, 960, y+62, 1400, candle, middle, targetOutcome(f, "cast")+"   ·   "+stakes(f))
		}
		n++
	}
	a.pager(p, n, 6, 977)
}

// Use positions and marks for legibility. Click handling retains the
// exact original command even when two dice have identical faces.
func paymentLabel(b *engine.Combat, c engine.Command) string {
	var parts []string
	for i, d := range b.Rolls {
		if c.Pays(d.ID) {
			parts = append(parts, fmt.Sprintf("Die %d  (%s)", i+1, strings.TrimSpace(fmt.Sprintf("%s %d", d.Mark, d.Value))))
		}
	}
	return strings.Join(parts, "   +   ") + targetLabel(b, c)
}
func targetLabel(b *engine.Combat, c engine.Command) string {
	text := ""
	for i, d := range b.Rolls {
		if d.ID == c.Modify {
			text += fmt.Sprintf("   ·   Enchant die %d", i+1)
		}
	}
	for i, e := range b.Foes {
		if e.ID == c.Target {
			text += fmt.Sprintf("    →    %s   ·   rank %d", e.Name, i+1)
		}
	}
	return text
}
