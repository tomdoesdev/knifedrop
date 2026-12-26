package player

import "fmt"

// about is what else there is to know about what an enemy's doing: when it lands, and what
// you've done or could do about it. Its plan already says what it is.
func about(e Enemy) []string {
	all := []string{}
	switch {
	case e.Lands == 1:
		all = append(all, "Lands when you end your turn")
	case e.Lands > 1:
		all = append(all, fmt.Sprintf("Lands in %d turns, counting this one", e.Lands))
	}
	if e.FromBack {
		all = append(all, "It has to be at the back to do this")
	}
	if e.Breaks > 0 {
		all = append(all, fmt.Sprintf("%d more damage from hits breaks it, so it never lands", e.Breaks))
	}
	if e.Delays > 0 {
		all = append(all, "You've delayed it, so it hits harder")
	}
	if text := e.Shelter.Describe(); text != "" {
		all = append(all, text)
	}
	if e.Leaves != "" {
		all = append(all, "If it dies, "+e.Leaves)
	}
	return all
}
