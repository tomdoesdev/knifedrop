package fight

// Resolve does one thing that the player chose, with all that follows from it.
func (t *Resolver) Resolve(move interface{ Apply(*Resolver) error }) error {
	return t.action(func() error { return move.Apply(t) })
}

// Commands with no payment cannot accidentally trigger a card bonus or
// inspect unrelated client fields.
type EndTurn struct{}
type Borrow struct{ Die ID }
type Ability struct{ Roll ID }
type Keep struct{ Offer ID }

func (EndTurn) Apply(r *Resolver) error   { return r.EndTurn() }
func (c Borrow) Apply(r *Resolver) error  { return r.borrow(c.Die) }
func (c Ability) Apply(r *Resolver) error { r.ability(c.Roll); return nil }
func (c Keep) Apply(r *Resolver) error    { r.Keep(c.Offer); return nil }
