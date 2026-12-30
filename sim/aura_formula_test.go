package sim

import (
	"slices"
	"testing"

	"knifedrop/internal/check"
)

// A failed check must leave the turn limit available. The live word,
// action and triggered calculation all round before applying the offset.
func TestSharedCalculation(t *testing.T) {
	cat := withContent(t, `
		placeholder{id="debug_answer",name="Answer",fallback="?",value="health",times=2,divide=3,round_up=true,add=-1,minimum=1,cap=6}
		card{id="debug_amount",name="Amount",cost="1-6",description="Gain {debug_answer}.",
		  on_use={block(2,{value="health",divide=3,round_up=true,add=-1,minimum=1,cap=6,check={value="target_health",op=">",number=0}})}}
		effect{id="debug_reward",name="Reward",text="Gain block",aura={},once_a_turn=true,
		  rule={when="on_play",action="block",value="health",times=2,divide=3,round_up=true,add=-1,minimum=1,cap=6,
		    check={value="block",op=">",number=0}}}`)
	f := cat.workshopFight("debug_reward")
	f.Health = 7
	var steps []RuleStep
	f.TraceRules(&steps)
	f.happens(You, onPlay, moment{})
	check.FatalIf(t, f.Block != 0, "failed condition paid")
	k := cat.cards["debug_amount"]
	check.FatalIf(t, !k.Targeted || !k.dynamic || cat.placeholders["debug_answer"].number(f, moment{}) != "4", "inconsistent preview")
	k.Play(f, 0)
	check.FatalIf(t, f.Block != 4, "action amount %d", f.Block)
	f.happens(You, onPlay, moment{})
	f.happens(You, onPlay, moment{})
	check.FatalIf(t, f.Block != 8, "wrong turn limit or amount: %d", f.Block)
	check.ErrorIf(t, !slices.ContainsFunc(steps, func(s RuleStep) bool { return s.Stage == "condition" && s.When == onPlay }), "missing rule check")
	check.ErrorIf(t, countWhere(steps, func(s RuleStep) bool { return s.Stage == "amount" }) != 2, "steps: %+v", steps)
}

func TestComparisonValidation(t *testing.T) {
	const card = `card{id="x",name="X",cost="1-6",on_use={block(1,{check=`
	const rule = `effect{id="x",name="X",text="?",rule={when="on_play",action="block",value="one",times=1,divide=1,cap=1,check=`
	for _, bad := range []string{`{value="health",op="==" ,number=1}`, `{value="health",op=">",number=1000001}`, `{value="draw_order",op="=",number=0}`, `{value="health",op=">"}`} {
		_, a := loadDebug(card + bad + "})}}")
		_, b := loadDebug(rule + bad + "}}")
		check.ErrorIf(t, a == nil || b == nil, "%s: action %v, rule %v", bad, a, b)
	}
	const test = `{value="health",op=">",number=0}`
	_, a := loadDebug(card + test + `,op="=",threshold=1})}}`)
	_, b := loadDebug(rule + test + ",conditions={" + test + "}}}")
	check.ErrorIf(t, a == nil || b == nil, "accepted two comparisons")
}

// Each action sees the last one's result. A failed check skips one step,
// while instead changes the successful hit without adding another event.
func TestCheckedActionSequence(t *testing.T) {
	cat := withContent(t, `
	card{id="debug_checked_sequence",name="Steps",cost="1-6",on_use={
		block(2),
		block(8,{check={value="block",op="=",number=0}}),
		damage(1,{check={value="block",op="=",number=2},instead=5})}}`)
	f := cat.workshopFight()
	preview := f.forecastLosses(made("debug_checked_sequence")[0], 0)
	check.FatalIf(t, preview[0] != 5 || f.Block != 0, "forecast %v, block %d", preview, f.Block)
	cat.cards["debug_checked_sequence"].Play(f, 0)
	hits := countWhere(f.events, func(e Event) bool { return e.Kind == EnemyHurt })
	check.ErrorIf(t, hits != 1 || f.Enemies[0].Health != 95 || f.Block != 2, "hits %d, health %d, block %d", hits, f.Enemies[0].Health, f.Block)
}
