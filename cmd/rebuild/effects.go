package main

import (
	"cmp"
	"slices"
)

const mostAtOnce = 5

// A skip or a scene change can happen between cues in the same update.
// Keep new sounds even when the old scene didn't queue any this frame.
type soundBatch struct {
	cues     []string
	departed int
	leaving  bool
}

func (b *soundBatch) leaveSounds() {
	b.departed = len(b.cues)
	b.leaving = true
}

// Higher groups take priority when several effects arrive together.
// Only transition sounds carry across a scene change.
type soundGroup int

const (
	handling soundGroup = iota
	actionSound
	ignition
	impact
	outcome
	transition
)

func groupOf(name string) soundGroup {
	switch name {
	case "press", "lift", "slide", "card", "discard", "open":
		return handling
	case "lantern":
		return ignition
	case "block":
		return impact
	case "hurt", "break", "strike":
		return outcome
	case "remembered", "rested":
		return transition
	}
	return actionSound
}

type soundRequest struct {
	name  string
	group soundGroup
}

// Keep the latest copy of each sound. A stable sort preserves that order
// among effects of equal priority.
func (m *effectMixer) requests(b soundBatch) []soundRequest {
	var requests []soundRequest
	seen := make(map[string]bool)
	for i, name := range slices.Backward(b.cues) {
		group := groupOf(name)
		if seen[name] || len(m.lib.effects[name]) == 0 || (i < b.departed && group < transition) {
			continue
		}
		seen[name] = true
		requests = append(requests, soundRequest{name, group})
	}
	slices.SortStableFunc(requests, func(a, b soundRequest) int { return cmp.Compare(b.group, a.group) })
	return requests
}

// Admit a batch at one audio position. Only sounds that start can advance
// their rotation or ask the music to make way.
func (m *effectMixer) play(b soundBatch, volume float64) bool {
	requests := m.requests(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changeVolume(volume)
	if b.leaving {
		m.leave()
	}
	starts, hush := 0, false
	for _, r := range requests {
		if !m.admit(r) {
			continue
		}
		hush = hush || hushes[r.name]
		starts++
		if starts == mostAtOnce {
			break
		}
	}
	return hush
}

// Rotate takes for sounds that fit and merge taps or rustles within 50 ms.
func (m *effectMixer) admit(r soundRequest) bool {
	if m.target == 0 || m.frame < m.next[r.name] {
		return false
	}
	slot := m.slot(r.group)
	if slot == nil {
		return false
	}
	takes := m.lib.effects[r.name]
	n := m.turns[r.name]
	slot.start(r.group, takes[n%len(takes)])
	m.turns[r.name]++
	if r.group == handling {
		m.next[r.name] = m.frame + soundRate/20
	}
	return true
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
	return quiet
}

// There can be one current flame and one release. A third cue replaces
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
			v.fadeOut()
		}
	}
	return old
}

// Scene changes retire only sounds owned by the departing scene. Music
// and transition cues deliberately span that boundary.
func (m *effectMixer) leave() {
	clear(m.next)
	for i := range m.active {
		v := &m.active[i]
		if v.group < transition {
			v.fadeOut()
		}
	}
}

// Repeated scene changes mustn't restart a fade that's already underway.
func (v *effectVoice) fadeOut() {
	if v.fade == 0 {
		v.fade = fadeFrames
	}
}
