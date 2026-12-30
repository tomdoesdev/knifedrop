// Command compose builds the game's sounds from recordings and synthesized effects and music.
//
// Nothing here runs while you're playing. It fills assets/sound, and the game plays whatever's
// there. docs/sound.md says how it's meant to sound, and how to change it.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

func main() {
	log.SetFlags(0)
	to := flag.String("to", "assets/sound", "the folder to fill")
	only := flag.String("only", "", "only the ones with this in their names, such as music/fight or people/")
	flag.Parse()
	if err := run(*to, *only); err != nil {
		log.Fatal(err)
	}
}

func run(to, only string) error {
	loops := map[string]int{}
	jobs := wanted(nil, "lantern", only, func() error { return saveLantern(to) })
	for _, e := range effects() {
		jobs = wanted(jobs, e.name, only, func() error { return e.save(to) })
	}
	for _, s := range tunes() {
		if !s.once {
			loops[s.name] = samples(s.seconds())
		}
		jobs = wanted(jobs, s.file(), only, func() error { return s.save(to) })
	}
	b, err := json.MarshalIndent(loops, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(atOnce(jobs), write(filepath.Join(to, "music", "loops.json"), append(b, '\n')))
}

// Warm Flare is already mixed. Copy it unchanged and retire the two old takes
// because the game rotates through every numbered file it finds.
func saveLantern(to string) error {
	b, err := os.ReadFile("tools/compose/recordings/lantern.wav")
	if err != nil {
		return err
	}
	if err := write(filepath.Join(to, "lantern.wav"), b); err != nil {
		return err
	}
	for _, old := range []string{"lantern-2.wav", "lantern-3.wav"} {
		if err := os.Remove(filepath.Join(to, old)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func wanted(jobs []func() error, name, only string, job func() error) []func() error {
	if !strings.Contains(name, only) {
		return jobs
	}
	return append(jobs, job)
}

// atOnce does as many of them together as the computer has room for. None of them share anything.
func atOnce(jobs []func() error) error {
	wrong := make([]error, len(jobs))
	room := make(chan struct{}, runtime.NumCPU())
	var busy sync.WaitGroup
	for i, job := range jobs {
		busy.Go(func() {
			room <- struct{}{}
			wrong[i] = job()
			<-room
		})
	}
	busy.Wait()
	return errors.Join(wrong...)
}

// save writes every take. The first is called hit.wav, and then it's hit-2.wav.
func (e effect) save(to string) error {
	for n := range e.takes {
		name := e.name
		if n > 0 {
			name = fmt.Sprintf("%s-%d", e.name, n+1)
		}
		left, right := e.finished(n)
		fmt.Printf("%-26s %5.2fs\n", name, left.seconds())
		if err := write(filepath.Join(to, name+".wav"), wavFile(left, right)); err != nil {
			return err
		}
	}
	return nil
}

// finished is what you hear, wherever it is, and as loud as it should be.
func (e effect) finished(take int) (left, right wave) {
	seed := uint64(take)
	for _, c := range e.name {
		seed = seed*31 + uint64(c)
	}
	left, right = e.where.around(e.make(rand.New(rand.NewPCG(seed, 1))).high(steady(30)))
	k := fromDecibels(e.loud - middle(left, right).loudness(.05))
	left, right = left.times(k).tamed(), right.times(k).tamed()
	n := middle(left, right).lasts()
	return left[:n].eased(), right[:n].eased()
}

// middle is both sides together.
func middle(left, right wave) wave { return slices.Clone(left).plus(0, right, 1).times(.5) }

// lasts is how many samples there are before it's too quiet to hear next to the rest.
func (w wave) lasts() int {
	n, quiet := min(len(w), samples(4.9)), slicesMax(w)*.006
	for n > samples(.03) && math.Abs(w[n-1]) < quiet {
		n--
	}
	return n
}

func (s *score) file() string { return "music/" + s.name }

func (s *score) save(to string) error {
	left, right := s.recorded()
	fmt.Printf("%-26s %5.1fs\n", s.file(), s.seconds())
	return squash(filepath.Join(to, s.file()+".mp3"), wavFile(left, right))
}

// squash makes an MP3. It's the only part that needs another program.
func squash(name string, wav []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	c := exec.Command("ffmpeg", "-loglevel", "error", "-y", "-i", "-", "-c:a", "libmp3lame", "-q:a", "4", "-id3v2_version", "0", "-write_xing", "0", name)
	c.Stdin, c.Stderr = bytes.NewReader(wav), os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("making music needs ffmpeg: %w", err)
	}
	return nil
}

func write(name string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	return os.WriteFile(name, b, 0o644)
}

// wavFile is one side or two, as a file that anything can play.
func wavFile(sides ...wave) []byte {
	const deep = 2 // bytes in each sample
	size := len(sides[0]) * len(sides) * deep
	b := make([]byte, 0, 44+size)
	b = append(b, "RIFF"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(36+size))
	b = append(b, "WAVEfmt "...)
	b = binary.LittleEndian.AppendUint32(b, 16)
	b = binary.LittleEndian.AppendUint16(b, 1)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(sides)))
	b = binary.LittleEndian.AppendUint32(b, rate)
	b = binary.LittleEndian.AppendUint32(b, uint32(rate*len(sides)*deep))
	b = binary.LittleEndian.AppendUint16(b, uint16(len(sides)*deep))
	b = binary.LittleEndian.AppendUint16(b, 8*deep)
	b = append(b, "data"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(size))
	for i := range sides[0] {
		for _, w := range sides {
			b = binary.LittleEndian.AppendUint16(b, uint16(int16(math.Round(w[i]*32767))))
		}
	}
	return b
}
