package sim

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Compiling the same two definitions in either notation must leave their
// relative order, per-stack strength, tags and other users intact.
func TestMatchingAura(t *testing.T) {
	const prefix = `local settings={max_stacks=5,lasts=2,more="lasts_longer",tags={"short"}}
		effect{id="first",name="First",text="?",adds="damage_dealt",after={"paired"},aura=settings}
		aura{id="other",name="Other",effects={paired=3,first=2}}
		effect{id="paired",name="Paired",text="block {n}",tags={"shield"},on_turn={block(n)},`
	for _, ending := range []string{
		`aura=settings}`,
		`} aura{id="paired",name="Paired",max_stacks=5,lasts=2,more="lasts_longer",tags={"short"},effects={paired=1}}`,
	} {
		cat, err := loadText(prefix + ending)
		check.NoError(t, err)
		a := cat.auras["paired"]
		other := cat.auras["other"]
		check.ErrorIf(t, a.Name != "Paired" || a.Text != "block 1" || a.MaxStacks != 5 || a.Usual().Turns != 2 || a.Reapplication() != "lasts_longer", "wrong status: %+v", a)
		check.ErrorIf(t, !slices.Equal(a.Tags(), []string{"short"}) || !slices.Equal(EffectID("paired").Tags(cat), []string{"shield"}), "lost tags")
		check.ErrorIf(t, len(a.parts) != 1 || a.parts[0].strength != 1 || other.parts[0].ID != "paired" || other.parts[0].strength != 3 || cat.auras["first"].parts[0].ID != "first", "wrong parts or order")
	}
}

func TestMatchingAuraErrors(t *testing.T) {
	const effect = `effect{id="x",name="X",text="?",adds="damage_dealt",aura=`
	const other = `aura{id="x",name="Y",effects={x=1}}`
	for source, want := range map[string]string{
		effect + "true}":                 "aura should be a table",
		effect + "{id='other'}}":         "cannot set",
		effect + "{name='other'}}":       "cannot set",
		effect + "{effects={x=2}}}":      "cannot set",
		effect + "{on_turn={heal(2)}}}":  "cannot set",
		effect + "{lasts=0}}":            `aura "x": lasts`,
		effect + "{}} " + other:          "there are two",
		other + " " + effect + "{}}":     "there are two",
		effect + "{}} " + effect + "{}}": "there are two",
	} {
		_, err := loadText(source)
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "test.lua:1"), "%s: %v", source, err)
	}
}

// A shorthand hidden grant declared later must be as private as one
// defined by a separate aura, including the granting effect's caption.
func TestMatchingAuraHiddenGrant(t *testing.T) {
	cat, err := loadDebug(`
		effect{id="giver",name="Gift",text="secret",on_turn={gain("token")},aura={}}
		effect{id="token",name="Token",text="?",marker=true,aura={hidden=true}}`)
	check.NoError(t, err)
	check.ErrorIf(t, !cat.auras["token"].Hidden || cat.auras["giver"].Text != "", "exposed hidden grant")
}
