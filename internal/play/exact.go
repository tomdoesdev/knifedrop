package play

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	"knifedrop/engine"
)

// Exact writes a choice as the one line that can only mean that choice. Logs
// keep it, and players can copy it.
func Exact(c engine.Command) string {
	all := []string{pair("at", c.Number), pair(c.Action, subject(c))}
	spec := verbs[c.Action]
	if spec.takes("dice") {
		all = append(all, pair("dice", hashes(c.Roll, c.Extra[0], c.Extra[1])))
	}
	if spec.takes("place") {
		all = append(all, pair("place", spot{c.Place.Container, c.Place.X + 1, c.Place.Y + 1, c.Place.Turn}))
	}
	if spec.number != "" {
		all = append(all, pair(spec.number, c.Branch))
	}
	if c.Target != 0 && spec.subject != pairSubject {
		all = append(all, pair("on", hash(c.Target)))
	}
	if c.Modify != 0 {
		all = append(all, pair("modify", hash(c.Modify)))
	}
	return "{" + strings.Join(all, ",") + "}"
}

func subject(c engine.Command) any {
	switch verbs[c.Action].subject {
	case bareSubject:
		return true
	case rewardSubject:
		return c.Branch
	case pairSubject:
		return hashes(c.Source, c.Target)
	case redrawSubject:
		return hashes(c.Redraw[:]...)
	case rollSubject:
		return hash(c.Roll)
	}
	return hash(c.Source)
}

func pair(word string, x any) string {
	text, err := json.Marshal(x)
	if err != nil {
		panic(err) // only numbers, text and lists of them come here
	}
	return fmt.Sprintf("%q:%s", word, text)
}

func hash(id engine.ID) string { return fmt.Sprintf("#%d", id) }

func hashes(ids ...engine.ID) []string {
	out := []string{}
	for _, id := range ids {
		if id != 0 {
			out = append(out, hash(id))
		}
	}
	return out
}
