package main

// Vertical space belongs to a single window. All hit tests and artwork
// in a frame read the same geometry, including during a display change.
type combatLayout struct{ extra float64 }

const (
	abilityX      = 223.
	abilityHeight = 254.
	bottomMargin  = 24.
)

// Invalidate old screen-space poses on a resize instead of animating the
// hand across other controls on its way to the new baseline.
func (a *screens) fitCombat(height float64) {
	extra := max(0., height-high)
	if a.extra != extra {
		a.fan = handFan{}
		a.extra = extra
	}
}

func (l combatLayout) bottom() float64     { return high + l.extra - bottomMargin }
func (l combatLayout) abilityY() float64   { return l.bottom() - abilityHeight }
func (l combatLayout) diceY() float64      { return l.abilityY() - 107 }
func (l combatLayout) buttonDrop() float64 { return l.bottom() - 979 }
func (l combatLayout) fieldDrop() float64  { return l.extra + 32 }
func (l combatLayout) artHeight() float64  { return min(l.fieldDrop()*.53, 101.) }
func (l combatLayout) clockDrop() float64  { return l.fieldDrop() - l.artHeight() }

// Split extra room between the actors and countdown, keeping even the
// most distant intent marker below the header.
func (l combatLayout) countdownRows() [4]float64 {
	gap := l.clockDrop()
	return [4]float64{197 + gap, 165 + .74*gap, 134 + .49*gap, 103 + .24*gap}
}
