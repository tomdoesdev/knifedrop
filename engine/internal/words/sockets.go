package words

import (
	"fmt"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine/player"
)

// A socket describes one printed requirement. Only the run can offer
// a legal command. Seated is for placing those rolls on the right badges.
type Socket struct {
	rule        core.Socket
	Label, Hint string
	Same        bool // it needs the same number as the others like it
	Charge      bool // Contributions stay manual even when the next one completes the card.
}

// Seated checks dice against the sockets they're on. An empty roll leaves its
// socket open.
func Seated(slots []Socket, dice [3]player.Roll) bool {
	var rules []core.Socket
	for _, s := range slots {
		rules = append(rules, s.rule)
	}
	var on [3]core.Shown
	for i, d := range dice {
		on[i] = core.Shown{Value: d.Value, Mark: d.MarkID}
	}
	return core.Seated(rules, on)
}

func Sockets(c player.Card) []Socket {
	cost, _ := core.ParseCost(c.Cost)
	if cost.Charge > 0 {
		return []Socket{{rule: cost.Sockets[0], Charge: true, Label: fmt.Sprintf("%d/%d", c.Charged, cost.Charge), Hint: "Charge · Each die adds its value to this card."}}
	}
	out := make([]Socket, len(cost.Sockets))
	for i, rule := range cost.Sockets {
		out[i] = describeSocket(rule)
	}
	return out
}

// An ability has one validated socket. It selects the die to change.
func AbilitySocket(a player.Ability) Socket {
	cost, ok := core.ParseCost(a.Cost)
	if !ok || len(cost.Sockets) != 1 {
		return Socket{}
	}
	return describeSocket(cost.Sockets[0])
}

func describeSocket(rule core.Socket) Socket {
	s := Socket{rule: rule}
	switch {
	case rule.Same:
		s.Same, s.Label, s.Hint = true, "Same", "Needs dice that all show the same number."
	case rule.Mark != "":
		s.Label = rule.Mark
		s.Hint = "Requires a die marked " + rule.Mark + "."
	case rule.Parity == "even":
		s.Label, s.Hint = "Even", "Accepts a 2, 4 or 6."
	case rule.Parity == "odd":
		s.Label, s.Hint = "Odd", "Accepts a 1, 3 or 5."
	case rule.Low == rule.High:
		s.Label, s.Hint = fmt.Sprint(rule.Low), fmt.Sprintf("Requires a die showing %d.", rule.Low)
	default:
		s.Label = fmt.Sprintf("%d–%d", rule.Low, rule.High)
		s.Hint = fmt.Sprintf("Accepts any die from %d to %d.", rule.Low, rule.High)
	}
	return s
}

// Price is the cost in a sentence, where there's no room for a badge.
func Price(p *core.Pack, c player.Card) string {
	cost, _ := core.ParseCost(c.Cost)
	if cost.Charge > 0 {
		return fmt.Sprintf("charge %d", cost.Charge)
	}
	text := Cost(c)
	for _, s := range cost.Sockets {
		if s.Mark != "" {
			text = strings.Replace(text, s.Mark, p.Marks[s.Mark].Name, 1)
		}
	}
	return text
}

// The terminal reads the same labels that appear on the graphical card.
func Cost(c player.Card) string {
	parts := []string{}
	for _, s := range Sockets(c) {
		parts = append(parts, s.Label)
	}
	if len(parts) == 0 {
		return "0"
	}
	return strings.Join(parts, " + ")
}
