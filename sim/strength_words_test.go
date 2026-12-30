package sim

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// A card that gives out an aura can say how strong it is without repeating the number.
const strengthFixture = `
effect {id="debug_word_bite", name="Bite", bad=true, text="it takes {n} damage each turn", on_turn={hurt(n)}}
effect {id="debug_word_mark", name="Mark", bad=true, text="it's marked", signs={"danger"}, on_turn={hurt(n)}}
aura {id="debug_word_bitten", name="Bitten", max_stacks=6, lasts=3, effects={debug_word_bite=7, debug_word_mark=true}}
effect {
  id="debug_word_biting", name="Biting", signs={"n block", "held > {debug_word_bitten.debug_word_bite} hurt or -{debug_word_bitten.debug_word_bite} damage"},
  text="gain {n} and it takes {debug_word_bitten.debug_word_bite}", on_play={block(n)},
}
card {
  id="debug_word_card", name="Words", cost="1-6", on_use={damage(2)}, while_used={effects={debug_word_biting=4}},
  description="{damage}: {debug_word_bitten.debug_word_bite} for {debug_word_bitten.lasts}, {debug_word_bitten.debug_word_mark}. {{debug_word_bitten.lasts}}",
}
`

func TestWordsReadAnAurasNumbers(t *testing.T) {
	cat := withContent(t, strengthFixture)
	k := CardID("debug_word_card").Kind(cat)
	check.ErrorIf(t, k.Description.String() != "2 damage: 7 for 3, 1. {debug_word_bitten.lasts}", "description %q", k.Description)
	check.ErrorIf(t, len(k.Description) != 2, "a number should be laid out as if it was typed in, not on its own: %+v", k.Description)
	check.ErrorIf(t, !strings.Contains(k.Text, "Gain 4 and it takes 7"), "text %q", k.Text)
	_, unexplained := unsigned(k)
	check.ErrorIf(t, unexplained, "text %q has a number that isn't in %v", k.Text, k.Signs)
}

// An aura's effects can say it too, even about an aura that's written after it.
func TestAnAuraCanReadAnother(t *testing.T) {
	cat := withContent(t, `
effect {id="debug_word_warns", name="Warns", signs={"danger"}, text="next, {debug_word_later.debug_word_warned}", on_turn={hurt(n)}}
aura {id="debug_word_first", name="First", effects={debug_word_warns=true}}
effect {id="debug_word_warned", name="Warned", text="it takes {n}", on_turn={hurt(n)}}
aura {id="debug_word_later", name="Later", effects={debug_word_warned=9}}`)
	a := AuraID("debug_word_first").Kind(cat)
	check.ErrorIf(t, a.Text != "next, 9" || a.words(1, "") != "next, 9", "text %q, words %q", a.Text, a.words(1, ""))
}

func TestWordsMustNameSomethingReal(t *testing.T) {
	for wrong, says := range map[string]string{
		"{debug_word_nobody.debug_word_bite}":   `no aura called "debug_word_nobody"`,
		"{debug_word_bitten.debug_word_biting}": `debug_word_bitten doesn't have "debug_word_biting"`,
		"{debug_word_unending.lasts}":           "debug_word_unending doesn't last for a number of turns",
	} {
		for where, text := range map[string]string{
			"card":   `card {id="debug_word_wrong", name="Wrong", cost="1-6", on_use={damage(1)}, description="` + wrong + `"}`,
			"effect": `effect {id="debug_word_wrong", name="Wrong", text="` + wrong + `", on_turn={hurt(n)}}`,
			"signs":  `effect {id="debug_word_wrong", name="Wrong", text="wrong", signs={"` + wrong + ` hurt"}, on_turn={hurt(n)}}`,
		} {
			_, err := loadDebug(strengthFixture + `aura {id="debug_word_unending", name="Unending", effects={debug_word_bite=1}}` + text)
			check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), says) || !strings.Contains(err.Error(), "debug_word_wrong"), "%s with %s: %v", where, wrong, err)
		}
	}
}
