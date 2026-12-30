package look_test

import (
	"strings"
	"testing"
)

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
