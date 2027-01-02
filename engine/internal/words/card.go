package words

import (
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine/player"
)

// A card's bonus carries one specific payment condition. Keep its line
// explicit so clients never infer a rule from the wording of an effect.
type Description struct {
	Lines     []string
	BonusLine int // -1 when no marked die grants a bonus
}

func DescribeCard(c player.Card) Description {
	bonus := -1
	lines := requirements(c)
	add := func(n int, format string) {
		if n > 0 {
			lines = append(lines, fmt.Sprintf(format, n))
		}
	}
	add(c.Block, "Block %d")
	add(c.Damage, "Deal %d damage")
	lines = append(lines, blows(c)...)
	if c.Mark != "" {
		bonus = len(lines)
		lines = append(lines, fmt.Sprintf(pick(c.Hits > 1, "+%d to each hit with %s", "+%d with %s"), c.Bonus, c.Mark))
	}
	lines = append(lines, timing(c)...)
	if c.Dispel {
		lines = append(lines, "Dispel guard")
	}
	if c.ExtraDice > 0 {
		lines = append(lines, extraDice(c.ExtraDice, 0, ""))
	}
	add(c.Reveals, "Keep 1 of %d")
	add(c.ThenBlock, "Then block %d")
	lines = append(lines, habits(c)...)
	return Description{Lines: append(lines, c.Effects...), BonusLine: bonus}
}

// Blows say who an attack hits and how often, if that's more than one enemy
// once. They have their own line, because a card shows its damage apart.
func blows(c player.Card) []string {
	switch {
	case c.Everyone && c.Hits > 1:
		return []string{fmt.Sprintf("Hit every enemy %d times", c.Hits)}
	case c.Everyone:
		return []string{"Hit every enemy"}
	case c.Hits > 1:
		return []string{fmt.Sprintf("Hit %d times", c.Hits)}
	}
	return nil
}

// Habits are what the card does with its own place in your hand and piles.
func habits(c player.Card) []string {
	var out []string
	for _, h := range []struct {
		has  bool
		text string
	}{{c.Starts, "Starts in hand"}, {c.Stays, "Stays in hand"}, {c.Once, "Use once a fight"}} {
		if h.has {
			out = append(out, h.text)
		}
	}
	return out
}

// Say how long the dice stay, because that's what they're worth.
func extraDice(n, turns int, name string) string {
	text := pick(n == 1, "Roll 1 extra die", fmt.Sprintf("Roll %d extra dice", n))
	if name != "" {
		text = pick(n == 1, "Roll 1 extra "+name, text+" ("+name+")")
	}
	switch turns {
	case 0:
		return text + " for this fight"
	case 1:
		return text + " for this turn"
	}
	return text + " for " + Count(turns, "turn")
}

// An interrupt leaves nothing to delay, so a card with both does only one.
func timing(c player.Card) []string {
	switch {
	case c.Interrupt && c.Delay > 0:
		return []string{fmt.Sprintf("Interrupt, or delay %d", c.Delay)}
	case c.Interrupt:
		return []string{"Interrupt cast"}
	case c.Delay > 0:
		return []string{fmt.Sprintf("Delay %d", c.Delay)}
	}
	return nil
}

func requirements(c player.Card) []string {
	var out []string
	if c.Cover != "" {
		out = append(out, "Cover a die · "+c.Cover)
	}
	if len(c.Ranks) > 0 {
		out = append(out, "Only "+ranks(c.Ranks))
	}
	if c.RankBonus > 0 {
		out = append(out, fmt.Sprintf(pick(c.Hits > 1, "+%d to each hit at %s", "+%d at %s"), c.RankBonus, ranks(c.BonusRanks)))
	}
	return out
}

// Name a run of ranks by its ends. Rank 1 is closest to the player.
func ranks(list []int) string {
	list = slices.Sorted(slices.Values(list))
	last := len(list) - 1
	if last < 0 {
		return "no rank"
	}
	if last == 0 {
		return fmt.Sprintf("rank %d", list[0])
	}
	if last > 1 && list[last]-list[0] == last {
		return fmt.Sprintf("ranks %d to %d", list[0], list[last])
	}
	var names []string
	for _, r := range list[:last] {
		names = append(names, fmt.Sprint(r))
	}
	return fmt.Sprintf("ranks %s and %d", strings.Join(names, ", "), list[last])
}
