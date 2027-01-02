package play

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"knifedrop/engine"
)

// Told says what a move did, in the order it happened.
func told(v engine.View, c engine.Command, steps []engine.Step) string {
	before := visible(v)
	return strings.Join(append([]string{before.headline(c)}, before.tell(steps)...), "\n")
}

func (before labels) tell(steps []engine.Step) (out []string) {
	for _, s := range steps {
		after := visible(s.Then)
		if text := before.happened(s, after); text != "" {
			out = append(out, "  "+text)
		}
		before = after
	}
	return out
}

// Faulty lists the effects that the game left out. This is the one thing here
// that a player can't see, because an effect that's broken would otherwise
// look like one that does nothing.
func faulty(all []engine.Skip) (out []string) {
	for _, s := range all {
		out = append(out, "  Left out by mistake: "+s.String())
	}
	return out
}

// Quiet events only matter to the animation. The reply shows their result.
var quiet = []string{"paid", "countdown", "turn", "strike", "ability", "redraw", "reveal", "kept", "hold", "release"}

// Phrases name who did it, who it happened to and how much.
var phrases = map[string]string{
	"hit": "%[1]s hits %[2]s for %[3]d", "hurt": "%[1]s hits %[2]s for %[3]d", "lose": "%[1]s takes %[3]d health from %[2]s",
	"block": "%[1]s gives %[2]s %[3]d block", "lasting": "%[1]s gives %[2]s %[3]d lasting block",
	"heal": "%[1]s gives %[2]s %[3]d health back", "break": "%[1]s breaks the move of %[2]s",
	"interrupt": "%[1]s interrupts %[2]s", "delay": "%[1]s delays %[2]s by %[3]d", "wait": "%[1]s may delay the next move of %[2]s by %[3]d", "guard": "%[1]s protects %[2]s by %[3]d%%",
	"unguard": "%[1]s stops protecting %[2]s", "summon": "%[1]s calls %[2]s", "roll": "%[1]s rolls %[2]s",
	"borrow": "%[1]s shows %[2]s",
	"grow":   "%[1]s becomes %[2]s", "split": "%[1]s splits off %[2]s", "draw": "%[1]s draws %[3]d",
	"charge": "%[1]s is charged to %[3]d", "cover": "%[1]s makes it %[2]s", "act": "%[1]s uses %[4]s",
	"plan": "%[1]s changes its plan", "shift": "%[1]s moves %[2]s to rank %[3]d", "stay": "%[1]s can’t move %[2]s",
	"aura": "%[1]s gives %[2]s %[4]s, now %[3]d", "cleanse": "%[4]s ends for %[2]s",
}

func (before labels) happened(s engine.Step, after labels) string {
	if slices.Contains(quiet, s.Kind) {
		return ""
	}
	from := before.among(s.Source, after)
	if s.Kind == "later" { // cards and dice have their own words
		return from + ": " + engine.Happened(s.Event)
	}
	say, ok := phrases[s.Kind]
	if !ok {
		say = s.Kind + ": %[1]s, %[2]s, %[3]d"
	}
	text := fmt.Sprintf(say+"%[5]s", from, before.reached(s, after), s.Amount, s.Name, sum(before.v, s.Parts))
	return strings.TrimSpace(text)
}

// Reached is who or what a step happened to. A die that changed goes by what it
// became, and not by what it was.
func (before labels) reached(s engine.Step, after labels) string {
	if slices.Contains([]string{"cover", "grow"}, s.Kind) {
		return after.among(s.Target, before)
	}
	return before.among(s.Target, after)
}

// Sum shows where a number comes from, if that's more than one thing.
func sum(v engine.View, parts engine.Sum) string {
	if len(parts) < 2 || slices.ContainsFunc(parts, func(x engine.Part) bool { return unseen(v, x) }) {
		return ""
	}
	var out []string
	for _, x := range parts {
		out = append(out, fmt.Sprintf("%s %+d", x.Reason, x.Amount))
	}
	return " (" + strings.Join(out, ", ") + ")"
}

// Unseen is a change that the engine puts down to a person instead of to
// something of theirs. It can come from a hidden aura, which a player never
// hears about, so the whole sum stays out.
func unseen(v engine.View, x engine.Part) bool {
	if !slices.Contains([]string{"power", "incoming", "stop"}, x.Reason) {
		return false
	}
	return x.Source == 0 || v.Combat != nil && slices.ContainsFunc(v.Combat.Foes, func(e engine.Enemy) bool { return e.ID == x.Source })
}

// Among looks for a name before and after the step, because the step can be
// what brought someone or sent them away.
func (l labels) among(id engine.ID, other labels) string {
	return cmp.Or(l.name[id], other.name[id], "something")
}

// Foretold is a forecast in the same words as the window.
func foretold(v engine.View, c engine.Command, f engine.Forecast) string {
	title := visible(v).headline(c)
	out := []string{"If you " + strings.ToLower(title[:1]) + title[1:]}
	if v.Combat == nil {
		return out[0] + fmt.Sprintf(": %d/%d health · %s · threat %d", f.HP, f.MaxHP, engine.Count(f.Coins, "coin"), f.Threat)
	}
	if f.UnknownTarget {
		out = append(out, "  Nobody can tell what happens")
	}
	out = append(out, outcomes(v, f)...)
	out = append(out, "  Then end your turn: "+engine.Incoming(f))
	if text := engine.Kept(f); text != "" {
		out = append(out, "  Dice you’ll have then: "+text)
	}
	return strings.Join(out, "\n")
}

func outcomes(v engine.View, f engine.Forecast) (out []string) {
	for i, e := range v.Combat.Foes {
		if text := engine.DescribeOutcome(f.Foe(e.ID)); text != "" {
			out = append(out, fmt.Sprintf("  %d %s · %s", i+1, e.Name, text))
		}
		o := f.Foe(e.ID)
		if o.Releases {
			out = append(out, fmt.Sprintf("  %d %s · stops protecting", i+1, e.Name))
		} else if o.GuardEnds && !f.Open && !f.Uncertain {
			out = append(out, fmt.Sprintf("  %d %s · guard ends by next turn", i+1, e.Name))
		}
	}
	return out
}
