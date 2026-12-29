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
	m.inOrder("what it said", got, want.Said)
}

// Omitted lists skip the check. An explicit empty list requires
// silence, including when checking just one half of the log.
func (m *mismatches) inOrder(what string, got, want []string) {
	if want != nil && len(want) == 0 && len(got) > 0 {
		m.add(what, got, "nothing")
		return
	}
	left := got
	for _, text := range want {
		i := slices.IndexFunc(left, func(line string) bool { return strings.Contains(line, text) })
		if i < 0 {
			m.add(what, got, text)
			return
		}
		left = left[i+1:]
	}
}

// log checks both halves of what you could look back on.
func (m *mismatches) log(r *sim.Run, want *ExpectLog) {
	if want == nil {
		return
	}
	log := player.Look(r).Log
	m.inOrder("what happened to you", linesIn(log.ToYou), want.ToYou)
	m.inOrder("what you did", linesIn(log.ByYou), want.ByYou)
}

func linesIn(rounds []player.LogRound) []string {
	var all []string
	for _, r := range rounds {
		all = append(all, r.Lines...)
	}
	return all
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

// after checks what you're told would still hit you, once you'd used each card.
func (m *mismatches) after(r *sim.Run, want map[sim.CardID]ExpectAfter) {
	if want == nil {
		return
	}
	hand := player.Look(r).Hand
	for _, id := range slices.Sorted(maps.Keys(want)) {
		what, each := "after "+string(id), want[id]
		then := afterUsing(hand, id, each.At)
		if each.Next != nil && (then.Next == nil || *then.Next != *each.Next) {
			m.add(what+", exertion next turn", then.Next, *each.Next)
		}
		m.stillComing(what, then.Turn, each)
	}
}

func (m *mismatches) stillComing(what string, turn *sim.TurnPreview, want ExpectAfter) {
	switch {
	case want.Loses == nil && want.Coming == nil:
		return
	case turn == nil:
		m.add(what, "nothing", want)
		return
	}
	same(m, what+", health you'd lose", turn.Loses, want.Loses)
	if want.Coming != nil && !slices.Equal(turn.Coming, want.Coming) {
		m.add(what+", damage coming each turn", turn.Coming, want.Coming)
	}
}

// afterUsing is what you're told a card in your hand would mean for you.
func afterUsing(hand []player.Card, id sim.CardID, at *sim.Rank) sim.Aftermath {
	i := slices.IndexFunc(hand, func(c player.Card) bool { return c.ID == id })
	if i < 0 {
		return sim.Aftermath{}
	}
	if at == nil {
		return hand[i].Then
	}
	aims := hand[i].Targets
	if i := slices.IndexFunc(aims, func(t player.Target) bool { return t.At == *at }); i >= 0 {
		return aims[i].Then
	}
	return sim.Aftermath{}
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
