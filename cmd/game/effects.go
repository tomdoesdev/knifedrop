package main

import (
	"cmp"
	"slices"
	"strings"
)

// The batch ends at listen. A skip can finish a fight and enter a new
// room in one update, so only the prefix belongs to the previous scene.
type soundBatch struct {
	cues              []cue
	departed, skipped int
	fade              string
}

func (b *soundBatch) leaveSounds(reason string) {
	b.departed = len(b.cues)
	b.fade = reason
}

// Groups are ordered by priority. Transitions and victory can span
// rooms, and a win takes precedence over the rewards it unlocks.
type soundGroup int

const (
	handling soundGroup = iota
	actionSound
	ignition
	impact
	outcome
	transition
	victory
)

func groupOf(name string) soundGroup {
	switch name {
	case "press", "lift", "put_down", "slide", "card", "discard", "open", "close":
		return handling
	case "lantern":
		return ignition
	case "hit", "hit_hard", "miss", "healed", "block":
		return impact
	case "blocked", "dodge", "hurt", "hurt_hard", "break", "killed", "strike", "overexert":
		return outcome
	case "won":
		return victory
	case "keeper", "fight", "noticed", "remembered", "commit", "path", "rested":
		return transition
	}
	if strings.HasPrefix(name, "types/") {
		return impact
	}
	return actionSound
}

type soundRequest struct {
	name    string
	group   soundGroup
	skipped bool
}

// Counters live on the game thread. Keep reasons instead of an unbounded
// event log so a busy fight can be inspected without recording every frame.
type soundStats struct {
	started        int
	faded, dropped map[string]int
}

// Resolve first: two different cards can fall back to exactly the same punch.
// A stable sort keeps the newest cue first among equally important events.
func (m *effectMixer) requests(b soundBatch) []soundRequest {
	var requests []soundRequest
	seen := make(map[string]bool)
	for i, c := range slices.Backward(b.cues) {
		name := m.lib.find(c)
		r := soundRequest{name, groupOf(name), i < b.skipped}
		if why := b.ignore(r, i, seen[name]); why != "" {
			m.stats.dropped[why]++
			continue
		}
		seen[name] = true
		requests = append(requests, r)
	}
	slices.SortStableFunc(requests, func(a, b soundRequest) int { return cmp.Compare(b.group, a.group) })
	return requests
}

// Keep the result of a skipped fight even when the screen changes in this update.
func (b soundBatch) ignore(r soundRequest, i int, duplicate bool) string {
	switch {
	case r.name == "":
		return "missing"
	case duplicate:
		return "duplicate"
	case r.skipped && r.group < impact:
		return "skip"
	case !r.skipped && i < b.departed && r.group < transition:
		return b.fade
	}
	return ""
}

// play admits a batch at one audio position. Only a sound that really
// starts can take a turn in its rotation or ask the music to make way.
func (m *effectMixer) play(b soundBatch, volume float64) bool {
	requests := m.requests(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changeVolume(volume)
	if b.fade != "" {
		m.leave(b.fade)
	}
	starts, result, hush := 0, false, false
	for _, r := range requests {
		if why := m.admit(r, starts, result); why != "" {
			m.stats.dropped[why]++
			continue
		}
		starts++
		result = result || r.skipped
		hush = hush || hushes[r.name]
	}
	return hush
}

// A skipped sequence has room for one result. Its old wind-ups and card
// rustles would otherwise all arrive on the same beat as the final blow.
func (m *effectMixer) admit(r soundRequest, starts int, result bool) string {
	switch {
	case m.target == 0:
		return "muted"
	case r.skipped && result:
		return "skip"
	case starts >= mostAtOnce:
		return "tick limit"
	case m.frame < m.next[r.name]:
		return "repeat"
	}
	slot := m.slot(r.group)
	if slot == nil {
		return "capacity"
	}
	takes := m.lib.effects[r.name]
	n := m.turns[r.name]
	slot.start(r, takes[n%len(takes)])
	m.turns[r.name]++
	m.stats.started++
	if r.group == handling {
		m.next[r.name] = m.frame + soundRate/20 // merge taps or rustles within 50 ms
	}
	return ""
}

// Reserve the last two places for impacts and outcomes. Fading voices
// still occupy their slots. Never queue a rejected sound for a later beat.
func (m *effectMixer) slot(group soundGroup) *effectVoice {
	if group == ignition {
		if old := m.replaceFlame(); old != nil {
			return old
		}
	}
	limit := maxEffects
	if group < impact {
		limit -= 2
	}
	if len(m.active) < limit {
		m.active = append(m.active, effectVoice{})
		return &m.active[len(m.active)-1]
	}
	return m.retire(group)
}

// Prefer a dying tail, then a quiet sound in the lowest priority group.
// A routine request never evicts another live sound of equal importance.
func (m *effectMixer) retire(group soundGroup) *effectVoice {
	quiet := &m.active[0]
	for i := 1; i < len(m.active); i++ {
		v := &m.active[i]
		if v.lessThan(quiet) {
			quiet = v
		}
	}
	if quiet.fade == 0 && (quiet.group > group || quiet.group == group && group < impact) {
		return nil
	}
	m.stats.faded["capacity"]++
	return quiet
}

// There can be one current flame and one release. A third hover replaces
// the older release in place, leaving the most recent flame its full fade.
func (m *effectMixer) replaceFlame() *effectVoice {
	var old *effectVoice
	for i := range m.active {
		v := &m.active[i]
		if v.group != ignition {
			continue
		}
		if v.fade > 0 {
			old = v
		} else {
			m.fade(v, "hover")
		}
	}
	return old
}

// Scene changes retire only sounds owned by the departing scene. Music
// and transition cues deliberately span that boundary.
func (m *effectMixer) leave(reason string) {
	clear(m.next)
	for i := range m.active {
		v := &m.active[i]
		if v.group < transition {
			m.fade(v, reason)
		}
	}
}

func (m *effectMixer) fade(v *effectVoice, reason string) {
	if v.fade == 0 {
		v.fade = fadeFrames
		m.stats.faded[reason]++
	}
}
