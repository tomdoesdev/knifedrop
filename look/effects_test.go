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
