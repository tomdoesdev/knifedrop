package words

import (
	"strings"

	core "knifedrop/content"
)

// Plans says when an enemy changes what it does, but never to what. Now is the
// plan that it follows, and stays is the last one that it can't go back past.
// Both are 0 for its usual moves. What can't happen any more is left out.
func Plans(p *core.Pack, e core.Enemy, now, stays int) []string {
	var out []string
	for i, x := range e.Plans[stays:] {
		text := strings.TrimSuffix(change(p, x), ".")
		if stays+i+1 == now {
			text += " (changed)"
		}
		out = append(out, text)
	}
	return out
}

func change(p *core.Pack, x core.Plan) string {
	if x.Text != "" {
		return x.Text
	}
	when := condition(p, x.Only, "", true)
	if place, ok := strings.CutPrefix(when, "it’s at "); ok && !strings.Contains(place, " and ") {
		return "At " + place + ", it changes its plan"
	}
	return "If " + when + ", it changes its plan"
}
