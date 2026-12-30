package sim

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A before-play metric and the value seen inside a blow must refer to
// the same enemy, even when a later preview resolves against another one.
const captionFixture = `
placeholder {id="debug_caption_spark", name="Spark", image="coins/burning", fallback="flame"}
placeholder {id="debug_caption_hp", name="Enemy", value="target_health", fallback="aim"}
placeholder {id="debug_caption_counted", name="Stacks", value="stacks:target:vulnerability", fallback="?"}
placeholder {id="debug_caption_guard", name="Guard", value="block", times=3, divide=2, round_up=true, add=1, minimum=2, cap=9, fallback="?"}
placeholder {id="debug_caption_impact", name="Impact", when="on_blow", value="size", fallback="?"}
placeholder {id="debug_caption_after", name="Health after", when="on_enemy_loss", value="health_after", fallback="?"}
placeholder {id="debug_caption_killed", name="Kill", when="on_kill", value="one", fallback="no"}
card {id="debug_caption_read_words",name="Read", cost="1-6", on_use={damage(4,2)},
 description="({debug_caption_spark}) {damage}. {debug_caption_hp}/{debug_caption_counted} {debug_caption_guard}\n{debug_caption_impact}:{debug_caption_after} {debug_caption_killed}",
 range={1,2}, in_range={block(2)}, critical="{debug_caption_hp} {block}" }
`

func TestPlaceholderContexts(t *testing.T) {
	cat := withContent(t, captionFixture)
	f := cat.fightWith(cat.NewEnemy("debug_ogre", 0), cat.NewEnemy("debug_ogre", 1))
	f.Hand = made("debug_caption_read_words")
	card := f.Hand[0]
	f.Enemies[0].Health, f.Enemies[1].Health = 31, 20
	f.giveAura(f.Enemies[0].num, "vulnerability", 3, Term{Until: untilHit})
	f.Block = 3
	check.ErrorIf(t, f.Describe(card).String() != "(flame) 2×4 damage. aim/? 6 ?:? no", "unaimed %s", f.Describe(card))
	for _, i := range []int{0, 1, 0} {
		p := mustPredict(t, f, Command{Kind: PlayCard, Num: card.Num, Target: Rank(i)})
		want := []string{"(flame) 7+4 damage. 31/3 6 7:24 no", "(flame) 2×4 damage. 20/0 6 4:16 no"}
		check.ErrorIf(t, p.Words.String() != want[i], "target %d: %s", i, p.Words)
		check.ErrorIf(t, p.Critical.String() != []string{"31 2 block", "20 2 block"}[i], "critical %s", p.Critical)
	}
	f.Block = 10
	check.ErrorIf(t, !strings.Contains(f.Describe(card).String(), "aim/? 9"), "changed block %s", f.Describe(card))
	d := card.Kind(cat).Description
	check.ErrorIf(t, d[1].Image != "coins/burning" || d.String() != "(flame) 2×4 damage. aim/? ? ?:? no", "mutated catalog %v", d)
	check.ErrorIf(t, f.Enemies[0].Health != 31 || f.Stacks(f.Enemies[0].num, "vulnerability") != 3, "preview changed combat")
}

func TestPlaceholderStrengthAndDisclosure(t *testing.T) {
	cat := withContent(t, markerContent+`
 effect {id="debug_caption_guarded",name="Guarded",text="Gain block",on_attack={block(n)}}
 placeholder {id="debug_caption_power",name="Power",when="on_attack",effect="debug_caption_guarded",value="strength",fallback="?",reveal=true}
 placeholder {id="debug_caption_result",name="Result",value="has:you:debug_latch",reveal=true,times=4,fallback="?"}
 card {id="debug_caption_check_power",name="Check",cost="free",description="{debug_caption_power} / {debug_caption_result}",on_use={damage(1)},while_used={effects={debug_caption_guarded=3}}}
 `)
	f := cat.workshopFight()
	f.Hand = made("debug_caption_check_power")
	card := f.Hand[0]
	check.ErrorIf(t, f.Describe(card).String() != "? / 0", "inactive %s", f.Describe(card))
	f.giveAura(You, "debug_latch", 1, Term{Turns: 1})
	p := mustPredict(t, f, Command{Kind: PlayCard, Num: card.Num})
	check.ErrorIf(t, p.Words.String() != "3 / 4", "expected reacting strength and explicit result, got %s", p.Words)
}

// A generic hook such as "status applied" must not announce that an
// invisible marker exists just because an author wrote an event counter.
func TestPlaceholderHiddenEvents(t *testing.T) {
	cat := withContent(t, markerContent+`
 placeholder {id="debug_caption_silent",name="Visible",when="on_applied",value="one",fallback="?"}
 placeholder {id="debug_caption_explicit",name="All",when="on_applied",value="one",reveal=true,fallback="?"}
 card {id="debug_caption_mark",name="Mark",cost="free",description="{debug_caption_silent}/{debug_caption_explicit}",on_use={gain("debug_latch",1)}}
 `)
	f := cat.workshopFight()
	f.Hand = made("debug_caption_mark")
	p := mustPredict(t, f, Command{Kind: PlayCard, Num: f.Hand[0].Num})
	check.ErrorIf(t, p.Words.String() != "?/1", "unexpected disclosure %s", p.Words)
}

func TestPlaceholderLiteralBraces(t *testing.T) {
	cat, err := loadDebug(`card {id="x", name="Read", cost="1-6", on_use={damage(2)},description="{{literal}} {{{damage}}}."}`)
	check.NoError(t, err)
	got := cat.cards["x"].Description.String()
	check.ErrorIf(t, got != "{literal} {2 damage}.", "literal braces: %s", got)
}

func TestPlaceholderValidation(t *testing.T) {
	const prefix = `aura {id="marker",name="Mark",hidden=true,lasts=1}
 placeholder {name="Custom",fallback="?",`
	for _, fields := range []string{
		`id="damage", value="one"`, `id="marker", value="one"`,
		`id="a", image="inline/../look"`, `id="a", value="size"`,
		`id="a", value="strength", when="on_attack"`,
		`id="a", value="stacks:you:marker"`, `id="a", value="unknown"`,
		`id="a", value="health", minimum=10, cap=1`,
	} {
		_, err := loadDebug(prefix + fields + "}")
		check.ErrorIf(t, err == nil, "accepted %s", fields)
	}
}
