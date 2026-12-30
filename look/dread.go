package look

import (
	"errors"
	"fmt"
	"math"

	"knifedrop/internal/luafile"
)

// Dread is how the music gets worse as the Keeper gets closer. It goes over whatever's playing, and
// it's in assets/look/moves/dread.lua.
type Dread struct {
	Layers  []Layer            `json:"layers"`
	Sinks   Sinks              `json:"sinks"`   // the tune, making room
	Places  map[string]float64 `json:"places"`  // how much of it you hear over each tune. Any others have none
	Settles float64            `json:"settles"` // seconds, for a layer to go from nothing to all the way up
}

// Layer is one piece of music that goes over the others.
type Layer struct {
	Tune string  `json:"tune"`
	Loud float64 `json:"loud"` // when it's all the way up, from 0 to 1
	Swell
}

// Sinks is how much quieter the tune underneath gets.
type Sinks struct {
	By float64 `json:"by"`
	Swell
}

// Swell is something that rises with each point of threat, from nothing to all the way up.
type Swell struct {
	From float64 `json:"from"`
	Full float64 `json:"full"`
}

func (s Swell) at(threat float64) float64 {
	return max(0, min(1, (threat-s.From)/(s.Full-s.From)))
}

// Dread is what you hear when the Keeper's close.
func (l *Look) Dread() Dread { return l.moving.dread }

// Mix is how loud each piece of music should be, from 0 to 1. Anything that isn't in it is silent.
// The layers come in quickly and then slow down. Otherwise you'd miss the first few points of threat.
func (d Dread) Mix(tune string, threat float64) map[string]float64 {
	mix := map[string]float64{tune: 1}
	here := d.Places[tune]
	if here == 0 {
		return mix
	}
	mix[tune] = 1 - d.Sinks.By*d.Sinks.at(threat)
	for _, l := range d.Layers {
		if loud := here * l.Loud * math.Sqrt(l.at(threat)); loud > 0 {
			mix[l.Tune] = loud
		}
	}
	return mix
}

func (m *moving) dreads(b []byte) error {
	if err := luafile.Strictly(b, &m.dread); err != nil {
		return err
	}
	return m.dread.check()
}

func (d Dread) check() error {
	if d.Settles <= 0 {
		return errors.New("settles has to be more than 0")
	}
	wrong := []error{d.Sinks.check("sinks", d.Sinks.By)}
	for _, l := range d.Layers {
		wrong = append(wrong, l.check(l.Tune, l.Loud))
	}
	for tune, loud := range d.Places {
		wrong = append(wrong, portion(tune, loud))
	}
	return errors.Join(wrong...)
}

func (s Swell) check(name string, loud float64) error {
	if s.Full <= s.From {
		return fmt.Errorf("%q: full has to be more than from", name)
	}
	return portion(name, loud)
}

func portion(name string, v float64) error {
	if v < 0 || v > 1 {
		return fmt.Errorf("%q: %v isn't from 0 to 1", name, v)
	}
	return nil
}
