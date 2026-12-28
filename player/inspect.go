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
		all = append(all, "It must be in the back ranks to do this")
	}
	if e.Breaks > 0 {
		all = append(all, fmt.Sprintf("To break this move, do %d more damage with hits. Then it never lands", e.Breaks))
	}
	if e.Delays > 0 {
		all = append(all, "You delayed it, so it will do more damage")
	}
	if e.Guards != "" {
		all = append(all, "It will guard the "+e.Guards)
	}
	if text := e.Shelter.Describe(); text != "" {
		all = append(all, text)
	}
	if e.Leaves != "" {
		all = append(all, "If you defeat it, "+e.Leaves)
	}
	return all
}
