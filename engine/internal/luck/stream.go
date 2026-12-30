package luck

// SplitMix64 makes each stream a plain value in the checkpoint. The algorithm
// and stream assignment are part of the recording version.
type Stream uint64

func (s *Stream) Next() uint64 {
	*s += 0x9e3779b97f4a7c15
	x := uint64(*s)
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// Draw never appears in a player view. Recording the purpose and bound
// distinguishes a changed shuffle from a changed number of rolls.
type Draw struct {
	Purpose       string
	Bound, Result int
}

type Tape []Draw

// Source binds a checkpoint stream to a transaction without storing any
// pointers, recorders or live generators in the save.
type Source struct {
	Stream  *Stream
	Purpose string
	Tape    *Tape
}

func (s Source) Index(n int) int {
	value := int(s.Stream.Next() % uint64(n))
	if s.Tape != nil {
		*s.Tape = append(*s.Tape, Draw{s.Purpose, n, value})
	}
	return value
}

func Shuffle[T any](s Source, all []T) {
	for i := len(all) - 1; i > 0; i-- {
		j := s.Index(i + 1)
		all[i], all[j] = all[j], all[i]
	}
}
