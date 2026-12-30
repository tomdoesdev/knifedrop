package main

import (
	"encoding/binary"
	"math"
	"slices"
	"sync"
)

const (
	maxEffects = 12
	fadeFrames = soundRate * 40 / 1000
	gainFrames = soundRate * 5 / 1000
)

// One Ebitengine stream owns all effect playback. The audio device advances
// positions and fades in samples, independent of animation speed or pauses
// between updates. Only the game thread selects sounds and updates counters.
type effectMixer struct {
	lib   *library
	turns map[string]int
	next  map[string]int64
	stats soundStats

	mu            sync.Mutex // protects the voices, sample clock and volume shared with Read
	active        []effectVoice
	frame         int64
	level, target float64
	ramp          int
}

func newEffectMixer(lib *library) *effectMixer {
	return &effectMixer{
		lib: lib, turns: make(map[string]int), next: make(map[string]int64),
		active: make([]effectVoice, 0, maxEffects),
		stats:  soundStats{faded: make(map[string]int), dropped: make(map[string]int)},
	}
}

// Each voice consumes an immutable slice of the library's stereo PCM.
// The running level lets the mixer retire quiet tails before loud attacks.
type effectVoice struct {
	name           string
	group          soundGroup
	pcm            []byte
	gain           float64
	fade           int
	strength       float64
	last, residual stereo
	smooth         int
}

type stereo struct{ left, right float64 }

// Reusing a full slot must not cut through a nonzero waveform. Ease the
// previous sample to zero under the new onset without retaining a 13th clip.
func (v *effectVoice) start(r soundRequest, pcm []byte) {
	last := v.last
	// At a third hover inside the release window, the repeated onset
	// becomes a buzz. Ease that stream down without delaying a new lamp.
	gain := 1.0
	if r.group == ignition && v.group == ignition && v.fade > 0 {
		gain = .5
	}
	*v = effectVoice{name: r.name, group: r.group, pcm: pcm, strength: 1, gain: gain}
	if last != (stereo{}) {
		v.last, v.residual, v.smooth = last, last, gainFrames
	}
}

func (v *effectVoice) lessThan(other *effectVoice) bool {
	if (v.fade > 0) != (other.fade > 0) {
		return v.fade > 0
	}
	if v.group != other.group {
		return v.group < other.group
	}
	return v.strength < other.strength
}

// next consumes one stereo frame. Both channels share the envelope so
// a fade never changes where the sound appears to come from.
func (v *effectVoice) next() stereo {
	frame := v.pcm[:4]
	v.pcm = v.pcm[4:]
	gain := v.gain / 32768
	if v.fade > 0 {
		gain *= float64(v.fade) / fadeFrames
		v.fade--
		if v.fade == 0 {
			v.pcm = nil
		}
	}
	x := stereo{
		float64(int16(binary.LittleEndian.Uint16(frame))) * gain,
		float64(int16(binary.LittleEndian.Uint16(frame[2:]))) * gain,
	}
	if v.smooth > 0 {
		k := float64(v.smooth) / gainFrames
		x.left += k * (v.residual.left - x.left)
		x.right += k * (v.residual.right - x.right)
		v.smooth--
	}
	v.strength += .003 * (math.Abs(x.left) + math.Abs(x.right) - v.strength)
	v.last = x
	return x
}

// Volume applies to the whole bus, including sounds already fading.
// Start at the requested gain when silent so a fresh attack is unaltered.
func (m *effectMixer) changeVolume(volume float64) {
	if len(m.active) == 0 {
		m.level, m.ramp = volume, 0
	} else if volume != m.target {
		m.ramp = gainFrames
	}
	m.target = volume
}

// Finish a mute by releasing the voices. Turning the slider back up
// should not revive a half-played sound.
func (m *effectMixer) gain() float64 {
	if m.ramp > 0 {
		m.level += (m.target - m.level) / float64(m.ramp)
		m.ramp--
		if m.ramp == 0 && m.target == 0 {
			clear(m.active)
			m.active = m.active[:0]
		}
	}
	return m.level
}

// Read supplies stereo float32 frames, including silence between cues.
// Oto asks for the entire buffer on each refill, even if it only needs a
// few frames. Short reads bound the extra delay for a new cue to under 6 ms.
func (m *effectMixer) Read(buf []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	const refillFrames = 256
	n := min(len(buf)/8, refillFrames) * 8
	m.frame += int64(n / 8)
	if len(m.active) == 0 {
		clear(buf[:n])
		return n, nil
	}
	for i := 0; i < n; i += 8 {
		x := m.mixFrame()
		binary.LittleEndian.PutUint32(buf[i:], math.Float32bits(float32(x.left)))
		binary.LittleEndian.PutUint32(buf[i+4:], math.Float32bits(float32(x.right)))
	}
	m.active = slices.DeleteFunc(m.active, func(v effectVoice) bool { return len(v.pcm) < 4 })
	return n, nil
}

// Leave room for the separate score. A soft knee only affects peaks
// from loud or overlapping cues, leaving quiet samples (including Warm Flare) intact.
func (m *effectMixer) mixFrame() stereo {
	var sum stereo
	for i := range m.active {
		if len(m.active[i].pcm) >= 4 {
			x := m.active[i].next()
			sum.left += x.left
			sum.right += x.right
		}
	}
	level := m.gain()
	return stereo{softPeak(level * sum.left), softPeak(level * sum.right)}
}

func softPeak(sample float64) float64 {
	const knee, room = .55, .23
	if over := math.Abs(sample) - knee; over > 0 {
		return math.Copysign(knee+room*math.Tanh(over/room), sample)
	}
	return sample
}
