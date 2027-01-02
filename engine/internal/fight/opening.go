package fight

import (
	"fmt"
	"slices"

	core "knifedrop/content"
)

// An Opening replaces the luck of a fight's start, for a scene. It's in place
// before anything answers the first turn, so nothing is left over from a hand
// or a roll that never was.
type Opening struct {
	Hand, Draw []string // cards by key, from the top of the pile
	Faces      []int    // the side that each die lands on, from 1
	HP         []int    // for each enemy. Zero is an empty place in the line
}

// Stack puts the cards you named on top of the pile. They have to be there,
// because a scene decides what you own somewhere else.
func (t *Resolver) stack(pile []copyID) error {
	o := t.Opening
	for i, key := range slices.Concat(o.Hand, o.Draw) {
		at := slices.IndexFunc(pile[i:], func(x copyID) bool { return x.Key == key })
		if at < 0 {
			return fmt.Errorf("the deck has no %q left to draw", key)
		}
		x := pile[i+at]
		copy(pile[i+1:i+at+1], pile[i:i+at])
		pile[i] = x
	}
	return t.complete(pile[len(o.Hand):])
}

// Complete refuses a hand that could never come up.
func (t *Resolver) complete(rest []copyID) error {
	if len(t.Opening.Hand) == 0 {
		return nil
	}
	if i := slices.IndexFunc(rest, func(x copyID) bool { return t.late(x) == 0 }); i >= 0 {
		return fmt.Errorf("%q always starts in your hand, so the hand needs it", rest[i].Key)
	}
	return nil
}

// Wounded gives each enemy the health that the scene asks for.
func (t *Resolver) wounded(foes []foe) {
	for i, hp := range t.Opening.HP {
		foes[i].HP = hp
		if hp == 0 {
			foes[i].Auras = nil // as for anyone who dies
		}
	}
}

// Side is where the next die lands. Luck is used up either way, so a scene
// that only names a hand rolls the same as one that names nothing.
func (t *Resolver) side() int {
	up := t.Rolls.Index(core.Faces) + 1
	if faces := t.Opening.Faces; len(faces) > 0 {
		up, t.Opening.Faces = faces[0], faces[1:]
	}
	return up
}
