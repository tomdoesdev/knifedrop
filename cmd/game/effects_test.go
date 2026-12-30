package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"slices"
	"testing"
	"time"

	"knifedrop/internal/check"
)

// Constant PCM makes the gain at any one sample observable without a
// sound device. Different takes use opposite signs to expose rotation.
func testEffects(names ...string) *effectMixer {
	lib := &library{effects: make(map[string][][]byte)}
	for _, name := range names {
		lib.effects[name] = [][]byte{flatSound(1024), flatSound(-1024)}
	}
	return newEffectMixer(lib)
}

func flatSound(level int16) []byte {
	frame := binary.LittleEndian.AppendUint16(nil, uint16(level))
	return bytes.Repeat(frame, soundRate*2)
}

func soundsAtOnce(names ...string) soundBatch {
	var b soundBatch
	for _, name := range names {
		b.cues = append(b.cues, cue{name})
	}
	return b
}

// A pull is the only clock in these tests. It also exercises the same
// sample conversion, gain and retirement path as the real audio callback.
func (m *effectMixer) pull(t *testing.T, frames int) []byte {
	t.Helper()
	buf := make([]byte, frames*8)
	n, err := io.ReadFull(m, buf)
	check.NoError(t, err)
	check.FatalIf(t, n != len(buf), "only filled %d of %d bytes", n, len(buf))
	return buf
}

func sampleAt(buf []byte, i int) float64 {
	return float64(math.Float32frombits(binary.LittleEndian.Uint32(buf[i*8:])))
}

// Oto fills each player to its target between device pulls. A pull consumes
// only what's queued and pads a shortfall with silence. Reading the mixer
// directly with a device-sized slice misses that failure completely.
func TestEffectPlayerKeepsUpWithDevice(t *testing.T) {
	t.Chdir("../..")
	lib := newLibrary(t)
	for _, tc := range []struct {
		platform string
		frames   int
		cue      string
	}{
		{"darwin", 1536, "lantern"},
		{"darwin", 4 * 1536, "press"}, // a full queue after a stall
		{"windows", 2205, "lantern"},
		{"linux", 4410, "press"},
	} {
		t.Run(tc.platform+"/"+tc.cue, func(t *testing.T) {
			m := newEffectMixer(lib)
			idle := m.bufferSize()
			check.FatalIf(t, idle > 40*time.Millisecond, "first hover would wait behind %v of silence", idle)
			m.play(soundsAtOnce(tc.cue), 1)
			got := deviceOutput(t, m, tc.frames)
			want := newEffectMixer(lib)
			want.play(soundsAtOnce(tc.cue), 1)
			check.ErrorIf(t, !bytes.Equal(got, want.pull(t, len(got)/8)), "device output differs from uninterrupted playback")
			check.ErrorIf(t, m.bufferSize() != idle, "continued to buffer silence after the last effect")
		})
	}
}

// The refill worker requests the whole target even when a previous pull
// left some audio queued. Limit excess read-ahead so new hovers stay timely.
func deviceOutput(t *testing.T, m *effectMixer, frames int) []byte {
	t.Helper()
	target := int(m.bufferSize() * soundRate / time.Second)
	buf := make([]byte, target*8)
	var queued, out []byte
	for len(out) < soundRate*8/3 {
		for len(queued) < len(buf) {
			n, err := m.Read(buf)
			check.NoError(t, err)
			check.FatalIf(t, n == 0 || n%8 != 0, "invalid stereo read of %d bytes", n)
			queued = append(queued, buf[:n]...)
		}
		check.FatalIf(t, len(queued) < frames*8, "player supplied %d of %d frames", len(queued)/8, frames)
		check.FatalIf(t, len(queued)/8 > target+soundRate/100, "more than 10 ms of excess read-ahead")
		out = append(out, queued[:frames*8]...)
		queued = queued[frames*8:]
	}
	return out
}

func (m *effectMixer) names() []string {
	var names []string
	for _, v := range m.active {
		names = append(names, v.name)
	}
	return names
}

// Resolve before deduplication and the start limit. Late housekeeping
// cannot displace a player's reaction, even if its fallback was requested first.
func TestEffectAdmission(t *testing.T) {
	m := testEffects("hurt", "blocked", "dodge", "hit", "swing", "card", "press")
	b := soundsAtOnce("hurt", "dodge", "blocked", "swing", "press", "card")
	b.cues = append(b.cues, cue{"cards/a", "hit"}, cue{"cards/b", "hit"}, cue{"missing"})
	m.play(b, 1)
	want := []string{"blocked", "dodge", "hurt", "hit", "swing"}
	check.ErrorIf(t, !slices.Equal(m.names(), want), "started %v, want %v", m.names(), want)
	d := m.stats.dropped
	check.ErrorIf(t, d["duplicate"] != 1 || d["missing"] != 1 || d["tick limit"] != 2, "dropped %v", d)
	check.ErrorIf(t, m.turns["card"] != 0 || m.stats.started != mostAtOnce, "rotated %v", m.turns)
}

// Duck only after admission, including when a high-priority request
// loses to five even more important events on the same tick.
func TestDuckOnAcceptedStartsOnly(t *testing.T) {
	m := testEffects("break", "blocked", "dodge", "killed", "overexert", "hurt")
	b := soundsAtOnce("break", "blocked", "dodge", "killed", "overexert", "hurt")
	check.ErrorIf(t, m.play(b, 1) || m.turns["break"] != 0, "a rejected break ducked the score or advanced its take")
	check.ErrorIf(t, !m.play(soundsAtOnce("break"), 1), "an audible break did not duck the score")
}

func TestRepeatWindowAndReaping(t *testing.T) {
	m := testEffects("card", "press")
	b := soundsAtOnce("card", "press")
	m.play(b, 1)
	m.pull(t, soundRate/20-1)
	m.play(b, 1)
	check.ErrorIf(t, m.stats.dropped["repeat"] != 2 || m.turns["card"] != 1, "got %+v", m.stats)
	m.pull(t, 1)
	m.play(b, 1)
	check.ErrorIf(t, m.stats.started != 4, "a new tap was still suppressed at 50 ms")
	check.ErrorIf(t, sampleAt(m.pull(t, 1), 0) != 0, "the two takes should cancel")
	m.pull(t, soundRate-1)
	check.ErrorIf(t, len(m.active) != 0, "finished voices remain %v", m.names())
}

func TestVolumeAndMuteDuringAnEffect(t *testing.T) {
	m := testEffects("hit", "break")
	m.play(soundsAtOnce("hit"), 1)
	m.pull(t, 20)
	m.play(soundBatch{}, .5)
	buf := m.pull(t, gainFrames+1)
	check.ErrorIf(t, sampleAt(buf, 0) <= sampleAt(buf, 100) || sampleAt(buf, gainFrames) != 1.0/64, "volume didn't ramp down to half")
	check.ErrorIf(t, m.play(soundsAtOnce("break"), 0), "muted request ducked the music")
	buf = m.pull(t, gainFrames+1)
	check.ErrorIf(t, sampleAt(buf, 0) == 0 || sampleAt(buf, gainFrames) != 0, "mute didn't fade to silence")
	m.play(soundBatch{}, 1)
	check.ErrorIf(t, len(m.active) != 0 || m.turns["break"] != 0 || m.stats.dropped["muted"] != 1, "unmuting restored stale audio")
}

// Rapid hovers replace an older release without cutting its waveform.
func TestFlameCrossfade(t *testing.T) {
	m := testEffects("lantern")
	b := soundsAtOnce("lantern")
	m.play(b, 1)
	m.pull(t, soundRate/60)
	m.play(b, 1)
	buf := m.pull(t, fadeFrames/2+1)
	check.ErrorIf(t, sampleAt(buf, 0) != 0 || sampleAt(buf, fadeFrames/2) != -1.0/64, "expected a linear fade under the new take")
	m.pull(t, fadeFrames/2-1)
	check.ErrorIf(t, len(m.active) != 1, "the old flame should end at 40 ms")
	for range 60 {
		m.play(b, 1)
		m.pull(t, soundRate/60)
		check.FatalIf(t, len(m.active) != 2 || (m.active[0].fade == 0) == (m.active[1].fade == 0), "expected one current flame and one fading")
	}
	check.ErrorIf(t, m.stats.started != 62 || m.stats.faded["hover"] != 61, "lost a hover: %+v", m.stats)
}

func TestEffectsAtCapacity(t *testing.T) {
	ordinary := []string{"card", "press", "lift", "slide", "discard", "move", "swing", "cast", "shot", "steps"}
	m := testEffects(append(ordinary, "open", "dodge", "blocked", "hurt_hard", "break")...)
	m.lib.effects["lift"][0] = flatSound(64)
	m.play(soundsAtOnce(ordinary[:5]...), 1)
	m.play(soundsAtOnce(ordinary[5:]...), 1)
	m.pull(t, soundRate/20)
	m.play(soundsAtOnce("open"), 1)
	check.ErrorIf(t, len(m.active) != 10 || m.stats.dropped["capacity"] != 1, "used reserved slots for a panel")
	m.play(soundsAtOnce("blocked", "dodge"), 1)
	check.FatalIf(t, len(m.active) != maxEffects, "missing an impact at capacity")
	m.pull(t, 100)
	m.play(soundsAtOnce("hurt_hard"), 1)
	check.ErrorIf(t, slices.Contains(m.names(), "lift") || !slices.Contains(m.names(), "hurt_hard"), "expected to replace the quietest tap, got %v", m.names())
	m.leave("scene")
	m.play(soundsAtOnce("break"), 1)
	check.ErrorIf(t, len(m.active) != 12 || !slices.Contains(m.names(), "break"), "fades overflowed the budget or hid the break")
	m.pull(t, fadeFrames)
	check.ErrorIf(t, !slices.Equal(m.names(), []string{"break"}), "unexpected survivors %v", m.names())
}

// The score is disabled here so listen exercises real game routing with
// only the device-free stream attached.
func (a *app) testSpeaker(t *testing.T) *effectMixer {
	t.Helper()
	lib := newLibrary(t)
	m := newEffectMixer(lib)
	a.speaker = &speaker{library: lib, fx: m}
	a.prefs.Music = 0
	a.listen()
	return m
}

func TestSceneSoundBoundary(t *testing.T) {
	a := newTestApp(t)
	m := a.testSpeaker(t)
	a.hear("steps")
	a.hear("won")
	a.listen()
	a.hear("swing")
	a.showScene(a.lockUp())
	a.hear("lantern")
	a.listen()
	m.pull(t, fadeFrames)
	check.ErrorIf(t, !slices.Equal(m.names(), []string{"won", "lantern"}), "after changing rooms: %v", m.names())
	check.ErrorIf(t, m.stats.dropped["scene"] != 1 || m.stats.faded["scene"] != 1, "scene boundary: %+v", m.stats)
}

func TestSkipHearsTheResult(t *testing.T) {
	a := fighting(t, `"hand":["debug_hit"],"exertion":8,"auras":{"debug_fleet_footed":1},"enemies":[{"id":"debug_giant_rat","at":"r1","step":1}]`)
	m := a.testSpeaker(t)
	a.hear("swing")
	a.listen()
	check.NoError(t, a.line(`{"end":true}`, false))
	a.hurry()
	a.listen()
	m.pull(t, fadeFrames)
	check.ErrorIf(t, !slices.Equal(m.names(), []string{"hurt"}), "skipping revealed %v", m.names())
	check.ErrorIf(t, m.stats.faded["skip"] != 1 || m.stats.dropped["skip"] == 0, "skip: %+v", m.stats)
}

// The audio clock can be much faster or slower than the animation clock.
// Replacing a slot mid-wave must start from its previous output sample.
func TestRapidFlamesStayContinuous(t *testing.T) {
	m := testEffects("lantern")
	b := soundsAtOnce("lantern")
	m.play(b, 1)
	m.pull(t, soundRate/60)
	m.play(b, 1)
	previous := sampleAt(m.pull(t, soundRate/60), soundRate/60-1)
	m.play(b, 1)
	start := sampleAt(m.pull(t, 1), 0)
	check.ErrorIf(t, math.Abs(start-previous) > .0001, "third hover jumped from %v to %v", previous, start)
	m.pull(t, fadeFrames)
	check.FatalIf(t, len(m.active) != 1 || m.active[0].gain >= 1, "rapid retriggers should ease down")
	m.play(b, 1)
	m.pull(t, fadeFrames)
	check.ErrorIf(t, len(m.active) != 1 || m.active[0].gain != 1, "ordinary hover didn't return to normal gain")
}

// Check the entire output, including the stereo samples in the quiet
// tail, to catch unintentional gain or resampling in the playback path.
func TestWarmFlareIsUnchangedInTheMix(t *testing.T) {
	t.Chdir("../..")
	m := newEffectMixer(newLibrary(t))
	m.play(soundsAtOnce("lantern"), 1)
	pcm := m.lib.effects["lantern"][0]
	out := m.pull(t, len(pcm)/4)
	for i := 0; i < len(pcm); i += 2 {
		want := float32(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768
		if got := math.Float32frombits(binary.LittleEndian.Uint32(out[2*i:])); got != want {
			t.Fatalf("lantern sample %d: %f, want %f", i/2, got, want)
		}
	}
	check.ErrorIf(t, len(m.active) != 0, "the effect outlived the recording")
}

// A skipped fight can award a reward after victory. Resolve the entire
// batch before choosing which of these simultaneous cues should be heard.
func TestSkippingIsntDeafening(t *testing.T) {
	m := testEffects("swing", "hit", "hurt", "killed", "won", "remembered", "press")
	b := soundsAtOnce("swing", "hit", "hit", "hurt", "killed", "won", "remembered")
	b.skipped = len(b.cues)
	b.leaveSounds("scene")
	b.cues = append(b.cues, cue{"press"})
	check.ErrorIf(t, m.play(b, 1), "dropped reward ducked the music")
	check.ErrorIf(t, !slices.Equal(m.names(), []string{"won", "press"}), "skipping played %v", m.names())
}

func TestSkipEscapeFadesFootsteps(t *testing.T) {
	c := chosen(t, 0)
	m := c.testSpeaker(t)
	c.chamber().breakOut()
	c.chamber().moveEscape()
	c.listen()
	check.FatalIf(t, !slices.Contains(m.names(), "steps"), "no footsteps before skip")
	c.skipEscape()
	c.chamber().playOut()
	c.listen()
	m.pull(t, fadeFrames)
	check.ErrorIf(t, len(m.active) != 0 || m.turns["gate"] != 0, "escape continued after skip: %v", m.names())
}

// Stress the same read path the device uses, even when the effects
// are deliberately louder than the game's own files.
func TestEffectsMixHasHeadroom(t *testing.T) {
	m := testEffects("blocked", "hurt", "hit", "swing", "card")
	for name := range m.lib.effects {
		m.lib.effects[name] = [][]byte{flatSound(31000)}
	}
	m.play(soundsAtOnce("blocked", "hurt", "hit", "swing", "card"), 1)
	peak := sampleAt(m.pull(t, 1), 0)
	check.ErrorIf(t, peak <= .55 || peak > .8, "hot mix reached %v", peak)
}

// Exercise the same division of work as the device and the game thread.
// Either ordering is valid. Once both finish, a final second must drain it all.
func TestEffectsDuringAudioReads(t *testing.T) {
	m := testEffects("lantern", "swing", "hurt", "press")
	b := soundsAtOnce("lantern", "swing", "hurt", "press")
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 200 {
			m.play(b, volume(i%4))
		}
	}()
	for range 200 {
		m.pull(t, soundRate/100)
	}
	<-done
	m.pull(t, soundRate)
	check.ErrorIf(t, len(m.active) != 0, "voices survived past the end of their clips")
}
