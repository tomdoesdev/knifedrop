package main

import (
	"math"
	"math/rand/v2"
)

// rate is how many samples there are in a second.
const rate = 44100

// wave is a sound, with one number for each sample.
type wave []float64

// shape is something that changes over time, in seconds, such as how loud or how high.
type shape func(t float64) float64

func samples(seconds float64) int { return int(seconds * rate) }

func (w wave) seconds() float64 { return float64(len(w)) / rate }

func made(seconds float64, at shape) wave {
	w := make(wave, samples(seconds))
	for i := range w {
		w[i] = at(float64(i) / rate)
	}
	return w
}

// plus mixes in another sound, starting at some point. It gets longer if it has to.
func (w wave) plus(at float64, other wave, loud float64) wave {
	from := samples(at)
	if short := from + len(other) - len(w); short > 0 {
		w = append(w, make(wave, short)...)
	}
	for i, v := range other {
		w[from+i] += v * loud
	}
	return w
}

func (w wave) shaped(by shape) wave {
	for i := range w {
		w[i] *= by(float64(i) / rate)
	}
	return w
}

func (w wave) times(k float64) wave {
	for i := range w {
		w[i] *= k
	}
	return w
}

// driven pushes it until it starts to growl.
func (w wave) driven(k float64) wave {
	for i := range w {
		w[i] = math.Tanh(w[i]*k) / math.Tanh(k)
	}
	return w
}

// eased lets go gently at the very end. Anything that just stops makes a click.
func (w wave) eased() wave {
	fade := min(.02, w.seconds()/4)
	return w.shaped(func(t float64) float64 { return min(1, (w.seconds()-t)/fade) })
}

// backwards is for a sound that rushes up to something.
func (w wave) backwards() wave {
	for i, j := 0, len(w)-1; i < j; i, j = i+1, j-1 {
		w[i], w[j] = w[j], w[i]
	}
	return w
}

// Shapes.

func steady(v float64) shape { return func(float64) float64 { return v } }

// dies is a quick start, and then it fades. fall is how long it takes to lose about two thirds.
func dies(rise, fall float64) shape {
	return func(t float64) float64 { return min(1, t/rise) * math.Exp(-max(0, t-rise)/fall) }
}

// held stays up until it's let go.
func held(rise, long, fall float64) shape {
	return func(t float64) float64 {
		up := min(1, t/rise)
		return up * up * (3 - 2*up) * math.Exp(-max(0, t-long)/fall)
	}
}

// hump rises to its highest at peak, and is gone by the end.
func hump(peak, all float64) shape {
	return func(t float64) float64 {
		x := pick(t < peak, t/peak, 1-(t-peak)/(all-peak))
		return math.Pow(math.Sin(max(0, x)*math.Pi/2), 2)
	}
}

// slides goes from one to the other, quickly at first.
func slides(from, to, fall float64) shape {
	return func(t float64) float64 { return to + (from-to)*math.Exp(-t/fall) }
}

func pick[T any](yes bool, a, b T) T {
	if yes {
		return a
	}
	return b
}

// Where sounds come from.

func hiss(r *rand.Rand, seconds float64) wave {
	return made(seconds, func(float64) float64 { return r.Float64()*2 - 1 })
}

// pure is a sine wave.
func pure(seconds float64, hz shape) wave {
	at := 0.0
	return made(seconds, func(t float64) float64 {
		at += hz(t) / rate
		return math.Sin(2 * math.Pi * at)
	}).eased()
}

// buzz is a saw wave, with its corners rounded off so that it doesn't whistle.
func buzz(seconds float64, hz shape, start float64) wave {
	at := start
	return made(seconds, func(t float64) float64 {
		step := hz(t) / rate
		at = math.Mod(at+step, 1)
		return 2*at - 1 - corner(at, step)
	})
}

func corner(at, step float64) float64 {
	switch {
	case at < step:
		x := at / step
		return x + x - x*x - 1
	case at > 1-step:
		x := (at - 1) / step
		return x*x + x + x + 1
	}
	return 0
}

// partial is one of the notes that something rings with when it's hit.
type partial struct{ ratio, loud, fall float64 }

// Things you can hit. Metal and bells ring with notes that don't belong together, which is
// what makes them sound like metal.
var (
	blade  = []partial{{1, .8, .22}, {1.006, .5, .2}, {2.76, 1, .16}, {2.79, .5, .15}, {5.4, .7, .09}, {8.93, .45, .05}, {13.3, .25, .03}}
	plate  = []partial{{1, 1, .16}, {1.47, .8, .14}, {2.09, .7, .1}, {2.56, .5, .09}, {3.93, .5, .06}, {5.12, .3, .04}}
	wood   = []partial{{1, 1, .035}, {2.57, .5, .016}, {4.95, .25, .008}}
	church = []partial{{.5, .55, 2.6}, {1, 1, 1.7}, {1.003, .5, 1.6}, {1.19, .7, 1.2}, {1.5, .4, .9}, {2, .7, .8}, {2.52, .3, .5}, {3.01, .25, .35}, {4.17, .2, .2}, {5.43, .12, .12}}
	chime  = []partial{{1, 1, .7}, {1.002, .4, .65}, {2.756, .35, .3}, {5.404, .16, .12}}
)

func struck(seconds, hz float64, of []partial) wave {
	w := make(wave, samples(seconds))
	for n, p := range of {
		if hz*p.ratio > rate*.45 {
			continue
		}
		at := float64(n) * 1.3
		for i := range w {
			t := float64(i) / rate
			w[i] += p.loud * math.Exp(-t/p.fall) * math.Sin(2*math.Pi*hz*p.ratio*t+at)
		}
	}
	return w.shaped(func(t float64) float64 { return min(1, t/.0006) }).eased()
}

// Filters.

// filter lets some of a sound through. It keeps working while where it cuts off is moving.
type filter struct{ a, b float64 }

func (f *filter) step(x, hz, q float64) (low, band, high float64) {
	g := math.Tan(math.Pi * min(hz, rate*.45) / rate)
	k := 1 / q
	n := 1 / (1 + g*(g+k))
	v3 := x - f.b
	v1 := n*f.a + g*n*v3
	v2 := f.b + g*n*f.a + g*g*n*v3
	f.a, f.b = 2*v1-f.a, 2*v2-f.b
	return v2, v1 * k, x - k*v1 - v2
}

func (w wave) filtered(hz shape, q float64, which func(low, band, high float64) float64) wave {
	var f filter
	for i, v := range w {
		w[i] = which(f.step(v, hz(float64(i)/rate), q))
	}
	return w
}

func (w wave) low(hz shape) wave {
	return w.filtered(hz, .7, func(low, _, _ float64) float64 { return low })
}

func (w wave) high(hz shape) wave {
	return w.filtered(hz, .7, func(_, _, high float64) float64 { return high })
}

func (w wave) band(hz shape, q float64) wave {
	return w.filtered(hz, q, func(_, band, _ float64) float64 { return band })
}

// formant is one of the places where a throat, or a wooden box, makes a sound louder.
type formant struct{ hz, q, loud float64 }

var (
	aah  = []formant{{700, 7, 1}, {1150, 9, .55}, {2600, 11, .22}, {3400, 12, .1}}
	ooh  = []formant{{420, 6, 1}, {800, 9, .4}, {2500, 11, .08}}
	eeh  = []formant{{320, 6, 1}, {2100, 12, .4}, {2900, 12, .25}}
	body = []formant{{115, 3, .5}, {230, 3, .5}, {480, 3, .35}, {1100, 2, .25}}
)

// through is how it sounds coming out of something. dry is how much goes straight past.
func (w wave) through(dry float64, all []formant) wave {
	out := append(wave{}, w...).times(dry)
	for _, f := range all {
		out = out.plus(0, append(wave{}, w...).band(steady(f.hz), f.q), f.loud)
	}
	return out
}

// How loud things are.

// loudness is how loud it seems at its loudest, in decibels. It listens for a moment at a
// time, and hardly notices the lowest notes, as people do.
func (w wave) loudness(moment float64) float64 {
	return decibels(slicesMax(w.moments(moment)))
}

// usual is how loud it is most of the time, leaving out the gaps.
func (w wave) usual() float64 {
	all := w.moments(.4)
	quiet, sum, n := slicesMax(all)*.1, 0.0, 0.0
	for _, m := range all {
		if m > quiet {
			sum, n = sum+m*m, n+1
		}
	}
	return decibels(math.Sqrt(sum / max(1, n)))
}

func (w wave) moments(long float64) []float64 {
	heard := append(wave{}, w...).high(steady(120))
	step := samples(long)
	var all []float64
	for from := 0; from < len(heard); from += step {
		sum := 0.0
		for _, v := range heard[from:min(from+step, len(heard))] {
			sum += v * v
		}
		all = append(all, math.Sqrt(sum/float64(step)))
	}
	return all
}

func slicesMax(all []float64) float64 {
	most := 0.0
	for _, v := range all {
		most = max(most, v)
	}
	return most
}

func decibels(v float64) float64 { return 20 * math.Log10(max(v, 1e-9)) }

func fromDecibels(db float64) float64 { return math.Pow(10, db/20) }

// tamed squashes the very loudest parts, so that nothing goes past the edge and crackles.
func (w wave) tamed() wave {
	const knee, most = .7, .97
	for i, v := range w {
		if over := math.Abs(v) - knee; over > 0 {
			w[i] = math.Copysign(knee+(most-knee)*math.Tanh(over/(most-knee)), v)
		}
	}
	return w
}
