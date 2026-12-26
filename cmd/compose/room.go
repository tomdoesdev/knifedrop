package main

import "math"

// room is a stone hall. Sounds bounce around between eight walls, losing a little each time.
type room struct {
	walls  [8]wave
	at     [8]int
	muffle [8]float64
	keeps  [8]float64
	dull   float64
}

var wallsApart = [8]int{1123, 1327, 1559, 1801, 2053, 2311, 2687, 3109}

// newRoom has echoes that take about this many seconds to go. size is 1 for a hall, and less
// for a smaller room. dull is how much the walls soak up the high notes, from 0 to 1.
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
	n := len(w) + samples(after)
	left, right = make(wave, n), make(wave, n)
	for i := range n {
		in := 0.0
		if i < len(w) {
			in = w[i]
		}
		left[i], right[i] = r.step(in * .35)
	}
	return left, right
}

// inside is a small sound as you'd hear it in a room, from one side only.
func (w wave) inside(size, seconds, wet float64) wave {
	left, right := newRoom(size, seconds, .35).echoes(append(wave{}, w...).high(steady(160)), seconds*.8)
	return left.times(wet).plus(0, right, wet).plus(0, w, 1)
}
