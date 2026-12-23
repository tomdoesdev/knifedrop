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

// shown checks what the player knows, which is what every client draws.
func (want ExpectRun) shown(m *mismatches, r *sim.Run) {
	if want.At == nil && want.Choices == nil && want.Sees == nil && want.Items == nil && want.Keeper == nil &&
		want.Weight == nil && want.NextLevel == nil && want.Ending == "" && want.Hides == nil {
		return
	}
	v := player.Look(r)
	same(m, "weight", v.Weight, want.Weight)
	same(m, "next level", v.NextLevel, want.NextLevel)
	if !strings.Contains(v.Ending, want.Ending) {
		m.add("ending", v.Ending, want.Ending)
	}
	if want.Choices != nil {
		m.choices(v.Choices, want.Choices)
	}
	b, err := json.Marshal([]any{v, v.Choices})
	if err != nil {
		*m = append(*m, err)
	}
	for _, secret := range want.Hides {
		if strings.Contains(strings.ToLower(string(b)), strings.ToLower(secret)) {
			*m = append(*m, fmt.Errorf("you're shown something about %q: %s", secret, b))
		}
	}
	if want.At == nil && want.Sees == nil && want.Items == nil && want.Keeper == nil {
		return
	}
	if v.Place == nil {
		m.add("where you are", "nowhere to explore", "a dungeon")
		return
	}
	same(m, "where you are", v.Place.At, want.At)
	want.sees(m, v.Place)
	if k := want.Keeper; k != nil && v.Place.Keeper == nil {
		m.add("the Keeper", "nothing", "to be hunted")
	} else if k != nil {
		same(m, "steps the Keeper is away", v.Place.Keeper.Steps, k.Steps)
		same(m, "rounds the Keeper is away", v.Place.Keeper.Rounds, k.Rounds)
		same(m, "turns the Keeper is behind", v.Place.Keeper.Behind, k.Behind)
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

func (want ExpectRun) sees(m *mismatches, p *player.Place) {
	if want.Items != nil {
		var got []string
		for _, l := range p.Items {
			got = append(got, l.ID)
		}
		slices.Sort(got)
		if wanted := slices.Sorted(slices.Values(want.Items)); !slices.Equal(got, wanted) {
			m.add("items you know of", got, wanted)
		}
	}
	if want.Sees == nil {
		return
	}
	if len(p.Packs) != len(want.Sees) {
		m.add("packs you know of", len(p.Packs), len(want.Sees))
		return
	}
	for i, pack := range p.Packs {
		what, w := fmt.Sprintf("pack %d", i+1), want.Sees[i]
		var who []sim.EnemyID
		for _, e := range pack.Who {
			who = append(who, e.ID)
		}
		if !slices.Equal(who, w.Who) {
			m.add(what, who, w.Who)
		}
		same(m, "mood of "+what, pack.Mood, unlessEmpty(w.Mood))
		same(m, "how close "+what+" lets you get", pack.Notices, w.Notices)
		if pack.Memory != w.Memory {
			m.add("whether you only remember "+what, pack.Memory, w.Memory)
		}
	}
}
