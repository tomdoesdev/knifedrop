package words

import (
	"fmt"
	"strings"

	"knifedrop/engine/player"
)

// Outcome says what would happen to one enemy, and what happens too late to
// stop its move. It's empty when nothing would.
func Outcome(o player.Outcome) string {
	var parts []string
	add := func(happens bool, text string) {
		if happens {
			parts = append(parts, text)
		}
	}
	add(o.Loss > 0, fmt.Sprintf("loses %d health", o.Loss))
	add(o.Loss < 0, fmt.Sprintf("recovers %d health", -o.Loss))
	add(o.Kill, "dies")
	add(o.Interrupted, "interrupted")
	add(o.Delay > 0, fmt.Sprintf("delayed by %d", o.Delay))
	add(o.Break, "move breaks")
	add(o.Waits > 0, fmt.Sprintf("next move may be delayed by %d", o.Waits))
	add(o.Moves > 0, fmt.Sprintf("moves to rank %d", o.Moves))
	add(o.Stays, "stays at its rank")
	more := pick(o.Loss > 0, " more", "")
	add(o.Later > 0 && !o.Falls, fmt.Sprintf("loses %d%s by your next turn", o.Later, more))
	add(o.Later < 0, fmt.Sprintf("recovers %d by your next turn", -o.Later))
	add(o.Falls, "dies by your next turn")
	add(o.Ends > 0, fmt.Sprintf("moves to rank %d by your next turn", o.Ends))
	if len(parts) == 0 {
		return ""
	}
	return upper(strings.Join(parts, " · "))
}

// Incoming is what ending the turn costs. Something that nobody has seen can
// still change a known number, so say so instead of hiding it.
func Incoming(f player.Forecast) string {
	if f.Uncertain {
		return "Incoming unknown"
	}
	text := fmt.Sprintf("%d incoming", f.Incoming)
	if f.Incoming < 0 {
		text = fmt.Sprintf("Recover %d health", -f.Incoming)
	}
	if f.Lethal {
		text += " · Lethal"
	}
	return text + unsure(f)
}

// Kept names the dice that you already know you'll have for your next turn. It's
// empty without any.
func Kept(f player.Forecast) string {
	var all []string
	for _, r := range f.Kept() {
		all = append(all, Face(r))
	}
	if f.Uncertain || len(all) == 0 {
		return ""
	}
	return strings.Join(all, ", ") + unsure(f)
}

func unsure(f player.Forecast) string {
	return pick(f.Open, " · Hidden cards, dice or moves could change this", "")
}

// Shield is the block that someone has. The lasting kind is named apart,
// because it's still there next turn.
func Shield(block, lasting int) string {
	var parts []string
	if block > 0 {
		parts = append(parts, fmt.Sprintf("%d block", block))
	}
	if lasting > 0 {
		parts = append(parts, fmt.Sprintf("%d lasting block", lasting))
	}
	return strings.Join(parts, " · ")
}
