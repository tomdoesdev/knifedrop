package main

import (
	"math"
	"slices"
)

// room is a stone hall. Sounds bounce around between eight walls, losing a little each time.
type room struct {
	walls  [8]wave
	at     [8]int
	muffle [8]float64
	keeps  [8]float64
	dull   float64
}

var wallsApart = [8]int{1123, 1327, 1559, 1801, 2053, 2311, 2687, 3109}

// newRoom has echoes that take about this many seconds to go. size is 1 for a hall, less for a
// smaller room, and more for somewhere you can't see the other end of. dull is how much the walls soak up the high notes, from 0 to 1.
func newRoom(size, seconds, dull float64) *room {
	r := &room{dull: dull}
	for i, n := range wallsApart {
		far := int(float64(n) * size)
		r.walls[i] = make(wave, far)
		r.keeps[i] = math.Pow(10, -3*float64(far)/(seconds*rate))
	}
	return r
}

func (r *room) step(in float64) (left, right float64) {
	var out [8]float64
	sum := 0.0
	for i := range r.walls {
		v := r.walls[i][r.at[i]]
		r.muffle[i] += (v - r.muffle[i]) * (1 - r.dull)
		out[i] = r.muffle[i] * r.keeps[i]
		sum += out[i]
	}
	for i := range r.walls {
		r.walls[i][r.at[i]] = in + out[i] - sum/4 // each wall sends some to all the others
		r.at[i] = (r.at[i] + 1) % len(r.walls[i])
	}
	return out[0] - out[2] + out[4] - out[6], out[1] - out[3] + out[5] - out[7]
}

// echoes is only what comes back off the walls.
func (r *room) echoes(w wave, after float64) (left, right wave) {
	in := append(slices.Clone(w), make(wave, samples(after))...).smeared()
	left, right = make(wave, len(in)), make(wave, len(in))
	for i, v := range in {
		left[i], right[i] = r.step(v * .35)
	}
	return left, right
}

// smeared blurs a sound before it gets to the walls. In a big room they're a long way apart, and
// without this, you'd hear every echo by itself.
func (w wave) smeared() wave {
	const again = .6
	for _, far := range []int{142, 107, 379, 277} {
		waiting := make(wave, far)
		for i, v := range w {
			was := waiting[i%far]
			waiting[i%far] = v - again*was
			w[i] = was + again*waiting[i%far]
		}
	}
	return w
}

// place is somewhere to hear an effect. size is as it is for a room, and wet is how much of it you hear.
type place struct{ size, seconds, wet float64 }

// Where everything happens. The further in it is, the more of the dark comes back at you.
var (
	near    = place{.8, .7, .12}  // in your hands
	dungeon = place{1.2, 1.7, .3} // in the same room
	vault   = place{1.8, 3, .4}   // filling it
	abyss   = place{2.3, 4.4, .5} // there isn't a room
)

// around is a sound in the middle, with the place it's in on both sides.
func (p place) around(w wave) (left, right wave) {
	left, right = newRoom(p.size, p.seconds, .5).echoes(slices.Clone(w).high(steady(110)), p.seconds*.8)
	return left.times(p.wet).plus(0, w, 1), right.times(p.wet).plus(0, w, 1)
}

// inside is a small sound as you'd hear it in a room, from one side only.
func (w wave) inside(size, seconds, wet float64) wave {
	left, right := newRoom(size, seconds, .35).echoes(append(wave{}, w...).high(steady(160)), seconds*.8)
	return left.times(wet).plus(0, right, wet).plus(0, w, 1)
}
