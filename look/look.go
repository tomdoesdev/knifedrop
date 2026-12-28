// Package look is how the game looks: which colour each symbol is, how people are put
// together, and how they move. It's only files and arithmetic, so it can be tested without
// drawing anything. No rule can depend on it.
package look

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"maps"
	"strings"
)

// Look is everything in assets/look that isn't a picture.
type Look struct {
	Files fs.FS

	tones map[string]Tone
	means map[string]string
	*moving

	You, Foe Moves
}

// Tone is a colour with a meaning, once for dark stone and once for bone paper.
type Tone struct{ Dark, Paper color.RGBA }

// On is the one to use.
func (t Tone) On(paper bool) color.RGBA {
	if paper {
		return t.Paper
	}
	return t.Dark
}

// Load reads it all.
func Load(files fs.FS) (*Look, error) {
	var from struct {
		Tones map[string][2]string `json:"tones"`
		Means map[string][]string  `json:"means"`
	}
	l := &Look{Files: files, tones: map[string]Tone{}, means: map[string]string{}}
	if err := l.read("look.json", &from); err != nil {
		return nil, err
	}
	if err := l.mix(from.Tones); err != nil {
		return nil, fmt.Errorf("look.json: %w", err)
	}
	for tone, all := range from.Means {
		for _, means := range all {
			l.means[means] = tone
		}
	}
	var err error
	if l.moving, err = readMoves(files, "moves"); err != nil {
		return nil, err
	}
	l.You.Clips = l.clips
	if err := errors.Join(l.read("people/foe.json", &l.Foe), l.Foe.add(l.poses["foe"], l.foeClips)); err != nil {
		return nil, err
	}
	return l, l.checkClips()
}

// add is for what's written in Lua, on top of what came with the drawings.
func (m *Moves) add(poses map[string]Turns, clips map[string]Clip) error {
	all := Moves{Poses: map[string]Turns{}, Clips: map[string]Clip{}}
	maps.Copy(all.Poses, m.Poses)
	maps.Copy(all.Clips, m.Clips)
	*m = all
	var wrong []error
	for id, pose := range poses {
		wrong = append(wrong, once(m.Poses, id, pose))
	}
	for id, clip := range clips {
		wrong = append(wrong, once(m.Clips, id, clip))
	}
	return errors.Join(wrong...)
}

func (l *Look) mix(tones map[string][2]string) error {
	for name, pair := range tones {
		tone, err := toneOf(pair)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		l.tones[name] = tone
	}
	return nil
}

func (l *Look) read(name string, into any) error {
	b, err := fs.ReadFile(l.Files, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func toneOf(pair [2]string) (Tone, error) {
	dark, err := Hex(pair[0])
	if err != nil {
		return Tone{}, err
	}
	paper, err := Hex(pair[1])
	return Tone{Dark: dark, Paper: paper}, err
}

// Hex reads a colour such as #ff5a45, or #ff5a4580 if you can see through it.
func Hex(s string) (color.RGBA, error) {
	c := color.NRGBA{A: 255}
	n, err := fmt.Sscanf(s, "#%02x%02x%02x%02x", &c.R, &c.G, &c.B, &c.A)
	if n < 3 {
		return color.RGBA{}, fmt.Errorf("%q isn't a colour: %w", s, err)
	}
	return color.RGBAModel.Convert(c).(color.RGBA), nil
}

// Tone is the colour of something a sign can mean. The same thing is always the same colour.
func (l *Look) Tone(means string) Tone {
	if tone, ok := l.means[means]; ok {
		return l.tones[tone]
	}
	return l.tones["plain"]
}

// NoPicture is for any card that hasn't been drawn yet. It's meant to look wrong, so that nobody
// thinks it's done.
const NoPicture = "no-picture"

// Has says whether there's a picture. Every one of them can be missing.
func (l *Look) Has(name string) bool {
	_, err := fs.Stat(l.Files, name)
	if errors.Is(err, fs.ErrNotExist) && strings.HasSuffix(name, ".png") {
		_, err = fs.Stat(l.Files, strings.TrimSuffix(name, ".png")+".rgba")
	}
	return err == nil
}
