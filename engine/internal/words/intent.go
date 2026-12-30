package words

import (
	"fmt"
	"knifedrop/engine/player"
)

// Both clients show the applicable price and the condition for the other.
func Terms(v player.View) string {
	switch v.Active.Kind {
	case "shop":
		return fmt.Sprintf("Price %d coins · You have %d", v.Active.Price, v.Coins)
	case "bargain":
		alt := fmt.Sprintf("−%d maximum health", v.Active.MaxCost)
		if v.Threat == v.MaxThreat {
			return "Threat full. Pay " + alt + " instead of +1 threat, or leave."
		}
		return "+1 threat. Future encounters only. " + v.NextDanger + ". At maximum, pay " + alt + "."
	}
	return ""
}

func Intent(e player.Enemy) string {
	text := e.Intent
	switch {
	case e.GuardRank > 0:
		text += fmt.Sprintf(" · protect rank %d by %d%%", e.GuardRank, e.PlannedProtection)
	case e.Heal > 0:
		text += fmt.Sprintf(" · heal %d", e.Heal)
	case e.Summon != "":
		text += " · summon " + e.Summon
	}
	if e.Guarding != 0 {
		text += fmt.Sprintf(" · guarding #%d (%d%%)", e.Guarding, e.Protection)
	}
	return text
}
