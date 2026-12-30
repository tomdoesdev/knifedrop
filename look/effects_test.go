package look_test

import (
	"slices"
	"strings"
	"testing"
)

// The position works independently of the split. The loader must also
// request the cutting shader even when no ordinary effect names it.
func TestOverheadEffects(t *testing.T) {
	const start = `effect { id = "marker", overhead = true, colour = "#ffbb44", takes = 800, size = 48, `
	for _, fields := range []string{`picture = "badge"`, `shader = "rings"`, `full = 2, picture = "badge"`, `full = 1, shader = "rings"`} {
		if _, err := loadMoves(start + fields + "}"); err != nil {
			t.Errorf("%s: %v", fields, err)
		}
	}
	l, err := loadMoves(start + `full = 1, picture = "badge", split = "break" }`)
	if err != nil || !slices.Contains(l.Shaders(), "break") {
		t.Fatalf("missing split shader, load error %v", err)
	}
}

// A travelling or body-bound effect cannot also follow the head.
func TestOverheadRejectsConflictingPositions(t *testing.T) {
	const start = `effect { id = "marker", overhead = true, colour = "#ffffff", takes = 800, size = 48, `
	for _, fields := range []string{
		`shader = "s", high = true`, `shader = "s", low = true`, `shader = "s", goes = true`,
		`shader = "s", skin = true`, `shader = "s", falls = 12`, `picture = "p", full = 1, hovers = "over"`,
		`picture = "p", split = "break"`, `full = 1, shader = "s", split = "break"`,
	} {
		if _, err := loadMoves(start + fields + "}"); err == nil || !strings.Contains(err.Error(), "overhead") {
			t.Errorf("expected an overhead error for %s, got %v", fields, err)
		}
	}
}

// An effect that lasts can be on someone's own picture, and have a picture as well.
func TestWhatAnEffectCanHave(t *testing.T) {
	const good = `effect { id = "a", shader = "s", colour = "#ffffff", takes = 1, size = 1 }`
	for _, more := range []string{"skin = true", "full = 1, skin = true", `full = 1, skin = true, picture = "p"`, `full = 1, picture = "p", hovers = "low", colours = { "#ffffff" }`} {
		if _, err := loadMoves(strings.Replace(good, "size = 1", "size = 1, "+more, 1)); err != nil {
			t.Errorf("%s: %v", more, err)
		}
	}
}

// Layers may be declared in either order, but every path from an impact
// must end and every layer must work on the same single person.
func TestEffectLayers(t *testing.T) {
	const burst = `effect { id = "burst", shader = "s", colour = "#ffffff", takes = 100, size = 50, with = "flash" }`
	if _, err := loadMoves(burst + words); err != nil {
		t.Fatal(err)
	}
	for layer, want := range map[string]string{
		"missing": `needs an effect called "missing"`,
		"bolt":    "from one person to another",
		"fire":    "as long as an aura lasts",
		"burst":   "loop",
	} {
		if _, err := loadMoves(words + strings.Replace(burst, "flash", layer, 1)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("with %s, expected %q, got %v", layer, want, err)
		}
	}
	loop := strings.Replace(burst, `id = "burst"`, `id = "flash"`, 1)
	loop = strings.Replace(loop, `with = "flash"`, `with = "burst"`, 1)
	if _, err := loadMoves(burst + loop); err == nil || !strings.Contains(err.Error(), "loop") {
		t.Errorf("two layers refer to one another, got %v", err)
	}
}

func TestMistakesInEffectsSayWhatIsWrong(t *testing.T) {
	const good = `effect { id = "a", shader = "s", colour = "#ffffff", takes = 1, size = 1 }
`
	if _, err := loadMoves(good); err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{
		good + good: `two of "a"`,
		strings.Replace(good, `"#ffffff"`, `"white"`, 1):                                                                "isn't a colour",
		strings.Replace(good, "size = 1", `size = 1, bright = "white"`, 1):                                              "isn't a colour",
		strings.Replace(good, "takes = 1", "takes = 0", 1):                                                              "more than 0",
		strings.Replace(good, "size = 1", "sise = 1", 1):                                                                "sise",
		strings.Replace(good, "size = 1", "size = 1, sparks = { count = 2 }", 1):                                        "sparks need",
		strings.Replace(good, "size = 1", "size = 1, drips = { count = 2, size = 1}", 1):                                "can drip",
		strings.Replace(good, "size = 1", `size = 1, picture = "p"`, 1):                                                 "can have a shader and a picture",
		strings.Replace(good, `shader = "s"`, `picture = "p", goes = true`, 1):                                          "with a picture",
		strings.Replace(good, "size = 1", "size = 1, goes = true, skin = true", 1):                                      "effect with skin",
		strings.Replace(good, "size = 1", "size = 1, tied = true", 1):                                                   "from or tied",
		strings.Replace(good, "size = 1", `size = 1, from = "palm"`, 1):                                                 "from or tied",
		strings.Replace(good, "size = 1", `size = 1, goes = true, with = "a"`, 1):                                       "around one person",
		strings.Replace(good, "size = 1", `size = 1, full = 1, with = "a"`, 1):                                          "around one person",
		strings.Replace(good, "size = 1", "size = 1, full = 1, goes = true", 1):                                         "can't go anywhere",
		strings.Replace(good, "size = 1", `size = 1, crosses = 1`, 1):                                                   "hovers should be",
		strings.Replace(good, "size = 1", `size = 1, full = 1, hovers = "low"`, 1):                                      "can hover",
		strings.Replace(good, "size = 1", `size = 1, full = 1, picture = "p", hovers = "above"`, 1):                     "hovers should be",
		strings.Replace(good, "size = 1", `size = 1, full = 1, picture = "p", hovers = "high", colours = { "red" }`, 1): "isn't a colour",
	} {
		if _, err := loadMoves(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\nshould say %q, and not %v", text, want, err)
		}
	}
}
