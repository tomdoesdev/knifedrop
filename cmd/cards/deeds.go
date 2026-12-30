package main

import "knifedrop/sim"

// The builder chooses the wording and which Lua calls it can edit. The
// simulation supplies their syntax. Scripts and other calls stay in Lua.
type deedKind struct {
	Label string    `json:"label"`
	Asks  string    `json:"asks"` // what the choice of ways is called, if there's more than one
	Ways  []deedWay `json:"ways"`
}

// deedWay is one word in a card's Lua.
type deedWay struct {
	sim.ActionSpec
	Name  string `json:"name"`
	Label string `json:"label"`
	Says  string `json:"says"` // how a card usually says it
}

func way(name, label, says string) deedWay {
	spec, ok := sim.DescribeAction(name)
	if !ok {
		panic("unknown Lua action " + name)
	}
	return deedWay{spec, name, label, says}
}

var deedKinds = []deedKind{
	{"Deal damage", "Who to", []deedWay{
		way("damage", "The target", "Deal {damage}."),
		way("sweep", "The target and both sides", "Deal {damage} to the target and the enemies next to it."),
		way("damage_ranks", "Ranks you choose", "Deal {damage} to {ranks}."),
		way("damage_all", "Every enemy", "Deal {damage} to all enemies."),
	}},
	{"Give an aura", "Who to", []deedWay{
		way("apply", "The target", "Apply {aura}."),
		way("apply_ranks", "Ranks you choose", "Apply {aura} to {ranks}."),
		way("apply_all", "Every enemy", "Apply {aura} to all enemies."),
		way("gain", "You", "Gain {aura}."),
	}},
	// The movement editor shows one set of controls for these calls. Keep
	// the original spellings readable so untouched drafts round-trip.
	{"Move or swap enemies", "Movement", []deedWay{
		way("push", "Push back", "Push it back {push}."),
		way("pull", "Pull forward", "Pull it forward {pull}."),
		way("swap", "Swap ranks", "Swap {pair}."),
		way("push_one", "Back 1 rank", "Push it back 1 rank."),
		way("pull_one", "Forward 1 rank", "Pull it forward 1 rank."),
		way("drag", "To rank 1", "Pull it to rank 1."),
		way("step_past", "Swap with the front enemy", "Swap the target with the front enemy."),
	}},
	{"Draw cards", "Which", []deedWay{
		way("draw", "Ordinary cards", "Draw {draw}."),
		way("draw_bonus", "Bonus cards", "Draw {bonus}."),
		way("set_up", "A bonus card, cheaper if it’s an attack", "Draw {bonus}. If it’s an attack, it costs {discount} less."),
	}},
	only("add_to_hand", "Create cards", "Create a card."),
	only("delay", "Delay a move", "Delay the target’s move."),
	only("roll", "Roll more dice", "Roll {roll}."),
	only("roll_fewer", "Roll fewer dice next turn", "Roll fewer dice next turn."),
	only("enchant", "Enchant your dice", "Enchant your dice."),
	only("tire", "Add exertion", "Add exertion."),
	only("block", "Gain block", "Gain {block}."),
	only("heal", "Heal", "Heal {heal}."),
	only("recover", "Recover exertion", "Recover {recover}."),
	only("threat", "Add threat", "Add threat."),
	only("cure", "Cure an effect", "Remove the effect."),
	only("end_turn", "End your turn", "End your turn."),

	// Reactions share the same controls. The hook selector decides when these apply.
	only("stop", "Stop the action", "Stop the action."),
	only("hurt", "Damage the status holder", "Damage the status holder."),
	only("mend", "Heal the status holder", "Heal the status holder."),
	only("leech", "Leech health", "Recover up to the damage dealt."),
	only("counter", "Counterattack", "Counterattack for {damage}."),
	only("damage_next", "Hit the next enemy", "Deal {damage} to the next enemy."),
	only("get_up", "Revive on death", "Return after death."),
	only("at_everyone", "Repeat against the line", "Repeat this attack against every enemy."),
	only("shuffle_in", "Shuffle in negative cards", "Shuffle negative cards into the deck."),
	only("add_card", "Add a negative card", "Put a negative card in the discard pile."),
	only("start_chains", "Start chains", "Start your chains."),
	only("restart_chain", "Restart a chain", "Start this chain again."),
	only("break_chains", "Break chains", "Break your chains."),
	only("keep_line", "Keep the line", "Keep placed cards for the next fight."),
	only("leave_standing", "Keep standing cards", "Keep cards still standing."),
	only("carry_over", "Keep break progress", "Carry damage toward breaking the next attack."),
	only("others_act", "Activate other placements", "Activate the other placed cards."),
	only("use_up", "Spend one stack", "Spend one stack."),
	only("damage_behind", "Hit everyone behind", "Deal {damage} to everyone behind."),
	only("damage_beside", "Share hit with neighbours", "Share part of the hit with neighbours."),
	only("spill", "Carry over excess damage", "Carry excess damage to the next enemy."),
}

// only is something that happens in one way.
func only(name, label, says string) deedKind {
	return deedKind{Label: label, Ways: []deedWay{way(name, label, says)}}
}

// Only actions offered by the builder may be emitted as Lua.
var waysByName = func() map[string]deedWay {
	ways := map[string]deedWay{}
	for _, kind := range deedKinds {
		for _, w := range kind.Ways {
			ways[w.Name] = w
		}
	}
	return ways
}()

// The editor can represent literals. The simulation checks their meaning.
func takes(kind string, value any) bool {
	_, number := value.(float64)
	_, text := value.(string)
	switch kind {
	case "number", "rank":
		return number
	case "term":
		return number || text
	case "aura", "card", "effect", "negative_card", "damage_type", "enchantment":
		return text
	}
	return false
}

// Optional trailing settings, including the movement exception, have no
// positional field. Their validity is checked when the game loads the draft.
func (w deedWay) param(i int) sim.ActionArg {
	if i >= len(w.Args) {
		return sim.ActionArg{}
	}
	return w.Args[i]
}

// fits is whether the form has somewhere to put everything a deed was given.
func (w deedWay) fits(args []any) bool {
	args = withoutOptions(args)
	if n := len(args); w.Movement && n > 0 && args[n-1] == "allow_immobilized" {
		args = args[:n-1]
	}
	for i, value := range args {
		if !takes(w.param(i).Kind, value) {
			return false
		}
	}
	return len(args) == len(w.Args) || w.param(len(args)).Optional
}
