package fight

// Commands with no payment cannot accidentally trigger a card bonus or
// inspect unrelated client fields.
type EndTurn struct{}
type Borrow struct{ Die ID }
type Ability struct{ Roll ID }
type Keep struct{ Offer ID }

func (EndTurn) Apply(r *Resolver) error   { return r.EndTurn() }
func (c Borrow) Apply(r *Resolver) error  { r.borrow(c.Die); return nil }
func (c Ability) Apply(r *Resolver) error { r.ability(c.Roll); return nil }
func (c Keep) Apply(r *Resolver) error    { r.Keep(c.Offer); return nil }
