package main

// Vertical space belongs to a single window. All hit tests and artwork
// in a frame read the same geometry, including during a display change.
type screenLayout struct {
	pixelWidth int
	extra      float64
}

const (
	abilityX      = 223.
	abilityHeight = 254.
	bottomMargin  = 24.
)

// Invalidate old screen-space poses on a resize instead of animating the
// hand across other controls on its way to the new baseline.
func (a *screens) fitScreen(width, height int) {
	a.pixelWidth = width
	extra := max(0., float64(height)*wide/float64(width)-high)
	if a.extra != extra {
		a.fan = handFan{}
		a.pages = detailPages{}
		a.extra = extra
	}
}

func (l screenLayout) bottom() float64     { return high + l.extra - bottomMargin }
func (l screenLayout) abilityY() float64   { return l.bottom() - abilityHeight }
func (l screenLayout) diceY() float64      { return l.abilityY() - 121 }
func (l screenLayout) buttonDrop() float64 { return l.bottom() - 979 }
func (l screenLayout) fieldDrop() float64  { return l.extra + 32 }
func (l screenLayout) artHeight() float64  { return min(l.fieldDrop()*.53, 101.) }
func (l screenLayout) clockDrop() float64  { return l.fieldDrop() - l.artHeight() }

// Split extra room between the actors and countdown, keeping even the
// most distant intent marker below the header.
func (l screenLayout) countdownRows() [4]float64 {
	gap := l.clockDrop()
	return [4]float64{197 + gap, 165 + .74*gap, 134 + .49*gap, 103 + .24*gap}
}
