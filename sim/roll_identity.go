package sim

// RollIdentity is private replay evidence. Equal values do not identify
// the same physical die or even the same carved face.
type RollIdentity struct{ Roll, Owner, Face int }

func (f *Fight) RollIdentities() []RollIdentity {
	out := make([]RollIdentity, len(f.Dice))
	for i, d := range f.Dice {
		out[i] = RollIdentity{d.Num, d.own, d.up}
	}
	return out
}
