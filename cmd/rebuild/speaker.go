package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

// soundRate is how many samples a second every file in assets/sound has.
const soundRate = 44100

// soundBytes is how many bytes there are in a second, with 2 for each sample and 2 sides.
const soundBytes = soundRate * 4

// library is every sound there is.
type library struct {
	effects map[string][][]byte // by name, with every take of each
	tunes   map[string]record
}

// record is a piece of music, still squashed. loops is how many samples it is before it starts
// again, or 0 if it's only played once.
type record struct {
	file  []byte
	loops int64
}

func readSounds(files fs.FS) (*library, error) {
	lib := &library{effects: map[string][][]byte{}, tunes: map[string]record{}}
	loops := map[string]int64{}
	b, err := fs.ReadFile(files, "music/loops.json")
	if err == nil {
		err = json.Unmarshal(b, &loops)
	}
	if err != nil {
		return nil, fmt.Errorf("music/loops.json: %w", err)
	}
	return lib, fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return lib.read(files, name, loops)
	})
}

// read keeps one file. Effects are ready to play, and music is unpacked as it goes, because all of
// it at once would be enormous.
func (lib *library) read(files fs.FS, name string, loops map[string]int64) error {
	b, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	id := strings.TrimSuffix(name, path.Ext(name))
	switch path.Ext(name) {
	case ".mp3":
		id = path.Base(id)
		lib.tunes[id] = record{b, loops[id]}
	case ".wav":
		take, err := unpack(b)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		id, _, _ = strings.Cut(id, "-") // hit-2 is another take of hit
		lib.effects[id] = append(lib.effects[id], take)
	}
	return nil
}

func unpack(file []byte) ([]byte, error) {
	s, err := wav.DecodeWithoutResampling(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	if s.SampleRate() != soundRate {
		return nil, fmt.Errorf("it has %d samples a second, and should have %d", s.SampleRate(), soundRate)
	}
	return io.ReadAll(s)
}

// find is the first of them that there's a sound for, or nothing.
func (lib *library) find(c cue) string {
	for _, name := range c {
		if len(lib.effects[name]) > 0 {
			return name
		}
	}
	return ""
}

// loopsFrom is how far in a loop starts, in bytes. Squashing music puts a little silence at the
// front, and this is after that. The file has a second more than it needs at the end, which is the
// start again, so it still joins up.
const loopsFrom = soundBytes / 2

// stream is a tune that's ready to play, going round if it should.
func (r record) stream() (io.Reader, error) {
	s, err := r.unsquashed()
	if err != nil || r.loops == 0 {
		return s, err
	}
	return audio.NewInfiniteLoopWithIntro(s, loopsFrom, r.loops*4), nil
}

func (r record) unsquashed() (io.ReadSeeker, error) {
	s, err := mp3.DecodeWithoutResampling(bytes.NewReader(r.file))
	return runUp{s}, err
}

// runUp is squashed music that you can jump around in. Each piece of it needs some of what came
// just before, so the first moment after a jump is only noise. This jumps to a bit earlier, and
// throws that away.
type runUp struct{ *mp3.Stream }

func (s runUp) Seek(offset int64, whence int) (int64, error) {
	const early = soundBytes / 4
	if whence != io.SeekStart || offset < early {
		return s.Stream.Seek(offset, whence)
	}
	if _, err := s.Stream.Seek(offset-early, io.SeekStart); err != nil {
		return 0, err
	}
	n, err := io.CopyN(io.Discard, s.Stream, early)
	return offset - early + n, err
}

// speaker is what plays them. Without one, the game's silent, and nothing else is any different.
type speaker struct {
	*library
	out     *audio.Context
	fx      *effectMixer
	stream  *audio.Player // one continuous stream for all effects
	buffer  time.Duration
	playing map[string]*playing
	hush    float64 // how much the music's making way for something, from 0 to 1
	settles float64 // how many seconds dread takes to rise all the way
}

// playing is a tune that's been started. It stops when nobody can hear it, and carries on from
// there, so you don't hear the same few bars at the start of every fight.
type playing struct {
	*audio.Player
	level float64
}

func newSpeaker(files fs.FS, settles float64) (*speaker, error) {
	lib, err := readSounds(files)
	if err != nil {
		return nil, fmt.Errorf("the game's sounds can't be read: %w", err)
	}
	s := &speaker{library: lib, out: audio.NewContext(soundRate), fx: newEffectMixer(lib), playing: map[string]*playing{}, settles: settles}
	s.stream, err = s.out.NewPlayerF32(s.fx)
	if err != nil {
		return nil, err
	}
	s.bufferEffects()
	return s, nil
}

// Oto fills short device pulls with silence. After a stall macOS can ask
// for all four 1,536-frame blocks before the music and effects worker runs.
// Queue one block of idle silence so the next hover has less to wait behind.
func (m *effectMixer) bufferSize() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.active) == 0 {
		return 35 * time.Millisecond
	}
	return 140 * time.Millisecond
}

// Only change the refill target at the edges of activity. Oto lets queued
// tails drain when the target shrinks, so ending a sound can't truncate it.
func (s *speaker) bufferEffects() {
	if s.stream == nil {
		return
	}
	if size := s.fx.bufferSize(); size != s.buffer {
		s.stream.SetBufferSize(size)
		s.buffer = size
	}
}

// hushes is what's worth turning the music down for.
var hushes = map[string]bool{"break": true, "keeper": true, "noticed": true, "strike": true, "hurt_hard": true, "remembered": true}

const tick = 1.0 / ebiten.DefaultTPS

// score moves the music towards one tune and whatever's over the top of it, and away from every
// other. mix is how loud they should be.
func (s *speaker) score(tune string, mix map[string]float64, volume float64) error {
	s.hush *= 1 - tick/.45
	var wrong error
	if volume > 0 {
		wrong = s.startAll(mix)
	}
	for name, p := range s.playing {
		in, out := comesIn, goesOut
		if name != tune && mix[name] > 0 {
			in, out = s.settles, s.settles // it's dread, so it creeps
		}
		p.toward(mix[name], volume*(1-.65*s.hush), in, out)
	}
	s.forget()
	return wrong
}

// forget is for tunes that only play once, so next time, they start from the beginning.
func (s *speaker) forget() {
	for name, p := range s.playing {
		if p.level == 0 && s.tunes[name].loops == 0 {
			delete(s.playing, name)
			p.PauseAndStopReading()
		}
	}
}

// startAll starts whatever isn't playing yet.
func (s *speaker) startAll(mix map[string]float64) error {
	var wrong error
	for name := range mix {
		if s.playing[name] == nil {
			wrong = errors.Join(wrong, s.start(name))
		}
	}
	return wrong
}

func (s *speaker) start(tune string) error {
	r, ok := s.tunes[tune]
	if !ok {
		return nil
	}
	music, err := r.stream()
	if err != nil {
		return fmt.Errorf("music/%s: %w", tune, err)
	}
	p, err := s.out.NewPlayer(music)
	if err == nil {
		s.playing[tune] = &playing{Player: p}
	}
	return err
}

// How long a tune takes to come in, and to go, in seconds.
const comesIn, goesOut float64 = .7, 1.1

func (p *playing) toward(goal, volume, in, out float64) {
	switch {
	case volume == 0:
		p.level = 0 // so it comes in gently when you turn it back up
	case p.level < goal:
		p.level = min(goal, p.level+tick/in)
	case p.level > goal:
		p.level = max(goal, p.level-tick/out)
	}
	p.SetVolume(p.level * p.level * volume)
	switch {
	case p.level == 0:
		p.Pause()
	case !p.IsPlaying() && p.level < 1: // once it's all the way up, it's only stopped if it's finished
		p.Play()
	}
}
