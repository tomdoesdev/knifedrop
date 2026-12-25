package headless

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"knifedrop/player"
	"knifedrop/sim"
)

// said checks what the last command told you.
func (m *mismatches) said(events []sim.Event, want Expect) {
	var got []string
	for _, e := range events {
		got = append(got, e.String())
	}
	if want.Quiet && len(got) > 0 {
		m.add("what it said", got, "nothing")
	}
	left := got
	for _, text := range want.Said {
		i := slices.IndexFunc(left, func(line string) bool { return strings.Contains(line, text) })
		if i < 0 {
			m.add("what it said", got, text)
			return
		}
		left = left[i+1:]
	}
}

// timely checks which cards in your hand you're told are good to play now.
func (m *mismatches) timely(r *sim.Run, want []sim.CardID) {
	if want == nil {
		return
	}
	var got []sim.CardID
	for _, c := range player.Look(r).Hand {
		if c.Timely {
			got = append(got, c.ID)
		}
	}
	m.cards("cards that are good to play now", got, want)
}

// shown checks what the player knows, which is what every client draws.
func (want ExpectRun) shown(m *mismatches, r *sim.Run) {
	if want.Choices == nil && want.Ending == "" && want.Hides == nil {
		return
	}
	v := player.Look(r)
	if !strings.Contains(v.Ending, want.Ending) {
		m.add("ending", v.Ending, want.Ending)
	}
	if want.Choices != nil {
		m.choices(v.Choices, want.Choices)
	}
	m.hides(v, want.Hides)
}

// hides checks that nothing you're shown mentions a secret.
func (m *mismatches) hides(v player.View, secrets []string) {
	b, err := json.Marshal([]any{v, v.Choices})
	if err != nil {
		*m = append(*m, err)
	}
	for _, secret := range secrets {
		if strings.Contains(strings.ToLower(string(b)), strings.ToLower(secret)) {
			*m = append(*m, fmt.Errorf("you're shown something about %q: %s", secret, b))
		}
	}
}

func (m *mismatches) choices(all []player.Choice, want map[string]string) {
	got := map[string]string{}
	for _, c := range all {
		got[c.Name] = c.Note
	}
	names := slices.Sorted(maps.Keys(got))
	if wanted := slices.Sorted(maps.Keys(want)); !slices.Equal(names, wanted) {
		m.add("choices", strings.Join(names, ", "), strings.Join(wanted, ", "))
		return
	}
	for _, name := range names {
		if !strings.Contains(got[name], want[name]) {
			m.add(fmt.Sprintf("%q", name), got[name], want[name])
		}
	}
}
