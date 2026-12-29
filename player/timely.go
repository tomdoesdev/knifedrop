package player

import "slices"

// A card is timely when something that's true right now makes this the moment for it. Every client
// makes those stand out, so there should only ever be a few:
//
//   - it's the next one in a chain you've started
//   - a chain earned you it, so it's gone when your turn ends
//   - it would get you fleet-footed again
//   - you have what it asks for
//
// The first three never are if playing it would overexert you, because that ends your turn. Then
// you'd lose what the chain earns, or be flat-footed anyway. But if you have what it asks for, you'd
// get that twice.
func (c Card) timely(fleeting bool) bool {
	return c.Playable && !c.Deadly() && (c.Ready || !c.Overexerts && (c.Continues || fleeting || c.Steadies()))
}

// Steadies is whether there's a way to use it that gets your footing back.
func (c Card) Steadies() bool {
	return c.Then.Steadies || slices.ContainsFunc(c.Targets, func(t Target) bool { return t.Then.Steadies && !t.Then.Dies })
}

// Deadly is whether playing it would be the end of you, however you aim it.
func (c Card) Deadly() bool {
	if len(c.Targets) == 0 {
		return c.Then.Dies
	}
	return !slices.ContainsFunc(c.Targets, func(t Target) bool { return !t.Then.Dies })
}
