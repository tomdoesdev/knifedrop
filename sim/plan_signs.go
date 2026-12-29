package sim

import "slices"

// PlanSigns is what an enemy's about to do, without words. Plan says the same in words. How
// long it'll be is left out, because that's Lands.
func (f *Fight) PlanSigns(e Enemy) []Signs {
	if e.reeling {
		return []Signs{means(SignReeling)}
	}
	var lines []Signs
	if r, loses := f.losesTurn(e); loses {
		if !r.aura.Hidden {
			lines = append(lines, Signs{r.aura.Sign(f.turnsLost(e), Term{})})
		}
	} else if e.Next().outOfPlace {
		lines = append(lines, means(e.heading()))
	}
	switch {
	case e.At.Waiting():
		return lines
	case f.willMiss(e):
		return []Signs{means(SignMissing)}
	}
	return append(lines, e.move().signs(f.Catalog, f.damageFrom(e, e.move()))...)
}

// heading is which way it has to go before it can do anything.
func (e Enemy) heading() string {
	return pick(e.FromBack() && !e.At.Waiting(), SignRetreats, SignStepping)
}

// signs is the move itself, with what comes of being hurt by it. Then anything that happens
// either way.
func (m Move) signs(cat *Catalog, damage int) []Signs {
	s := signing{content: &cat.content}
	landing := s.linesOf(m.lands)
	if m.Prepares != "" {
		if landing == nil {
			return []Signs{means(SignPreparing)}
		}
		return landing
	}
	hit := Sign{Means: SignShooting, N: damage}
	if m.Front {
		hit.Means = SignDamaging
	}
	return slices.Concat([]Signs{slices.Concat(Signs{hit}, s.inOne(m.hits))}, landing)
}
