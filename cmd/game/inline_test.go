package main

import (
	"bytes"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// Each word may have many parts, but the icon and its punctuation must
// wrap together, even if all that fits on the previous line is the icon.
func TestPlaceholderWrapping(t *testing.T) {
	a := newTestApp(t)
	d := sim.Description{{Text: "Fire "}, {Image: "coins/burning", Text: "flame"}, {Text: ",  now\n"}, {Text: "2×4", Icon: sim.SignDamaging, Boosted: true}, {Text: "!"}}
	for _, size := range []float64{15, 20, 26} {
		width := a.kit.width(label, size, "Fire") + size*1.23
		layout := a.kit.descriptionLayout(d, size, width)
		if len(layout.lines) < 3 {
			t.Fatal(layout)
		}
		line := layout.lines[1].words
		check.ErrorIf(t, len(line) != 2 || line[0].Image != "coins/burning" || line[1].Text != "," || line[1].gap != 0, "icon and comma at %g: %+v", size, line)
		end := layout.lines[len(layout.lines)-1].words
		check.ErrorIf(t, len(end) != 2 || !end[0].Boosted || end[1].Text != "!", "damage at %g: %+v", size, end)
		wide := a.kit.descriptionLayout(d, size, 1000)
		check.ErrorIf(t, len(wide.lines) != 2 || wide.lines[0].words[3].gap != size*.44, "spacing or newline at %g: %+v", size, wide)
	}
	f := face{Frame: string(sim.Attack), Art: "cards/jab", Name: "Test", Words: d, Priced: true}
	for _, scale := range []float64{.25, 1, 1.5} {
		check.ErrorIf(t, a.kit.cardImage(f, scale) == nil, "missing card at %g", scale)
	}
	before := f.key(nil)
	d[1].Image = "symbols/damage"
	check.ErrorIf(t, bytes.Equal(before, f.key(nil)), "different images shared a cache key")
}
