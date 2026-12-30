package player

// A sum records the same signed contributions the rule actually spends.
// Zero source is reserved for rules such as the remaining health limit.
type Part struct {
	Source ID
	Reason string
	Amount int
}
type Sum []Part

// Keep a zero base so the log can explain fully prevented damage.
func Base(id ID, reason string, n int) Sum { return Sum{{id, reason, n}} }
func (s *Sum) Add(id ID, reason string, n int) {
	if n != 0 {
		*s = append(*s, Part{id, reason, n})
	}
}
func (s Sum) Total() int {
	n := 0
	for _, p := range s {
		n += p.Amount
	}
	return n
}

// A cap is itself a visible adjustment, including on lethal hits.
func (s *Sum) Limit(n int, reason string) { s.Add(0, reason, min(0, n-s.Total())) }
