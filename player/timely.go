package player

import "slices"

// A card is timely when something that's true right now makes this the moment for it. Every client
// makes those stand out, so there should only ever be a few:
//
//   - it's the next one in a chain you've started
//   - a chain earned you it, so it's gone when your turn ends
//   - you have what it asks for
func (c Card) timely(fleeting bool) bool {
	return c.Playable && !c.Deadly() && (c.Ready || c.Continues || fleeting)
}

// Deadly is whether playing it would be the end of you, however you aim it.
func (c Card) Deadly() bool {
	if len(c.Targets) == 0 {
		return c.Then.Dies
	}
	return !slices.ContainsFunc(c.Targets, func(t Target) bool { return !t.Then.Dies })
}
