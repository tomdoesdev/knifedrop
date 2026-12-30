package sim

import (
	"cmp"
	"errors"
)

// Formula is a bounded integer calculation. The caller decides which facts
// exist, when to read them and whether the result may be shown to a player.
// Embedding it keeps the editor's JSON fields flat.
type Formula struct {
	Value                            string
	Times, Divide, Add, Minimum, Cap int
	RoundUp                          bool
}

// An action supplies its multiplier positionally. Rules and live words
// name it in the table. Only a rule requires all three scale fields.
func (d *definition) formula(times int) Formula {
	return Formula{Value: d.text("value"), Times: times, Divide: cmp.Or(d.number("divide", 1), 1),
		RoundUp: d.flag("round_up"), Add: d.number("add", -10000), Minimum: d.number("minimum", 0), Cap: cmp.Or(d.number("cap", 1), 10000)}
}

func (r Formula) bounds() error {
	if r.Times < 1 || r.Times > 1000 || r.Divide < 1 || r.Divide > 1000 {
		return errors.New("multiply and divide by 1 to 1000")
	}
	if r.Add < -10000 || r.Add > 10000 || r.Minimum < 0 || r.Cap < r.Minimum || r.Cap > 10000 || r.Cap == 0 {
		return errors.New("use a positive cap up to 10000 and a minimum between zero and the cap")
	}
	return nil
}

// A value beyond this bound already reaches the maximum possible cap
// even at the largest divisor and negative offset. Bound before multiplying.
func amountInput(n int) int { return min(20000000, max(0, n)) }

func (r Formula) resolve(f *Fight, m moment, when When, action string) int {
	n := amountInput(f.ruleValue(r.Value, m))
	result := r.calculate(n)
	f.explain(m, when, "amount", "%s (%d) × %d ÷ %d, offset %+d, range %d–%d → %d %s", r.Value, n, r.Times, r.Divide, r.Add, r.Minimum, r.Cap, result, action)
	return result
}

// Display formulas use the same rounding and limits without logging
// a gameplay calculation or invoking any effect hooks.
func (r Formula) calculate(n int) int {
	q := int64(n) * int64(r.Times)
	if r.RoundUp {
		q += int64(r.Divide - 1)
	}
	return int(max(int64(r.Minimum), min(int64(r.Cap), q/int64(r.Divide)+int64(r.Add))))
}
