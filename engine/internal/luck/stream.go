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

func (s *Stream) Index(n int) int { return int(s.Next() % uint64(n)) }

func Shuffle[T any](s *Stream, all []T) {
	for i := len(all) - 1; i > 0; i-- {
		j := s.Index(i + 1)
		all[i], all[j] = all[j], all[i]
	}
}
