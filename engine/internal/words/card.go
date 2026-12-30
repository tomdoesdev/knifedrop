package words

import (
	"fmt"
	core "knifedrop/content"
	"knifedrop/engine/player"
	"strings"
)

// A compact badge is backed by full authored conditions on the face.
func Cost(c player.Card) string {
	if k := strings.Count(c.Cost, " and "); k > 0 {
		return fmt.Sprintf("×%d", k+1)
	}
	if amount, ok := strings.CutPrefix(c.Cost, "charge:"); ok {
		return fmt.Sprintf("%d/%s", c.Charged, amount)
	}
	if name, ok := map[string]string{"any": "1–6", "high": "4–6", "odd": "Odd", "even": "Even", "free": "0"}[c.Cost]; ok {
		return name
	}
	return c.Cost
}
func Card(c player.Card) []string {
	lines := requirements(c)
	add := func(n int, format string) {
		if n > 0 {
			lines = append(lines, fmt.Sprintf(format, n))
		}
	}
	add(c.Block, "Block %d")
	add(c.Damage, "Deal %d damage")
	if c.Mark != "" {
		lines = append(lines, fmt.Sprintf("+%d with %s", c.Bonus, c.Mark))
	}
	add(c.Delay, "Delay %d")
	if c.Interrupt {
		lines = append(lines, "Interrupt cast")
	}
	if c.Dispel {
		lines = append(lines, "Disrupt guard")
	}
	add(c.ExtraDice, "+%d combat dice")
	if c.Reveals {
		lines = append(lines, "Keep one of three")
	}
	add(c.ThenBlock, "Then block %d")
	return append(lines, c.Effects...)
}
func requirements(c player.Card) []string {
	var out []string
	if strings.Contains(c.Cost, " and ") {
		out = append(out, c.Cost)
	}
	if c.Enchant != "" {
		out = append(out, "Enchant · "+c.Enchant)
	}
	if len(c.Ranks) > 0 {
		out = append(out, fmt.Sprint("Ranks ", c.Ranks))
	}
	if c.RankBonus > 0 {
		out = append(out, fmt.Sprintf("+%d at %v", c.RankBonus, c.BonusRanks))
	}
	return out
}

// Keep signs aligned with the effect lines. Scripts whose operation is
// only known at execution time deliberately have no predictive symbol.
func Signs(effects []core.Effect) []string {
	var signs []string
	for _, e := range effects {
		signs = append(signs, core.ActionOf(e.Op).Sign)
	}
	return signs
}

// A script can depend on the hit. Never present a guessed outcome.
func Effects(p *core.Pack, effects []core.Effect) []string {
	var out []string
	for _, e := range effects {
		what := e.Script
		if what == "" {
			what = fmt.Sprintf("%s %d %s", core.ActionOf(e.Op).Label, e.Amount, p.Auras[e.Condition].Name)
		}
		out = append(out, strings.TrimSpace(core.HookOf(e.When).When+" · "+what))
	}
	return out
}
