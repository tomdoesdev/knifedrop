package words

import (
	"fmt"
	"knifedrop/engine/player"
)

// Both clients show the applicable price and the condition for the other.
func Terms(v player.View) string {
	switch v.Active.Kind {
	case "shop":
		return fmt.Sprintf("Price %s · You have %d", Count(v.Active.Price, "coin"), v.Coins)
	case "bargain":
		alt := fmt.Sprintf("%d maximum health", v.Active.MaxCost)
		if v.Threat == v.MaxThreat {
			return "Threat full. Lose " + alt + " to take the reward, or leave."
		}
		return "+1 threat. In new fights, " + v.NextDanger + ". At maximum threat, lose " + alt + " instead."
	}
	return ""
}

func Count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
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
		text += fmt.Sprintf(" · guarding rank %d (%d%%)", e.ProtectedRank, e.Protection)
	}
	return text
}
