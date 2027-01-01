package run

import (
	"slices"
	"strings"
	"testing"

	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/internal/check"
)

// An attack that lands can't be stopped any more, and the move after it has
// only just begun. An answer can put that one off, but not stop it.
func TestAnswersLeaveTheNextMoveAlone(t *testing.T) {
	for answer, due := range map[string]int{
		`op="interrupt"`:       1,
		`op="damage",amount=3`: 1,
		`op="delay",amount=2`:  3,
		`op="lose",amount=3`:   1,
	} {
		r := duel(t, `hp=15, moves={"cut","cleave"}`, `hp=15, moves={"first","second"}`,
			`moves = {`, `moves = {first={name="First",damage=1,turns=1},second={name="Second",damage=1,turns=1,threshold=3,preventable=true},`,
			`ability="turn"}`, `ability="turn",gear={"spikes"}}`,
			`gear = {`, `gear = { spikes={name="Spikes",art="guard",effects={{when="struck",`+answer+`}}},`)
		end(t, restore(t, r))
		end(t, r)
		foe := r.View().Combat.Foes[0]
		check.ErrorIf(t, foe.Intent != "Second" || foe.Due != due || r.live.Combat.Foes[0].Taken != 0, "%s: %s in %d", answer, foe.Intent, foe.Due)
		replay(t, r)
	}
}

// A threat step says what changes for a kind of enemy. That has to be true
// however the enemy gets there, and the room has to say so too.
func TestThreatReachesSummonedEnemies(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(
			`danger={{{enemy="bow",move="rush"}}}`, `danger={{{enemy="late",move="roar",aura="might"}}}`,
			`enemies = {`, `enemies = {caller={name="Caller",art="warrior",hp=99,moves={"call"}},late={name="Late",art="warrior",hp=9,moves={"wait"}},`,
			`moves = {`, `auras={might={name="Might",turns=2,effects={{when="power",op="add",amount=1}}}},moves = {call={name="Call",turns=1,summon="late"},wait={name="Wait",turns=1,damage=1},roar={name="Roar",turns=1,damage=5},`,
			`opening={"bargain","bargain","shop"}`, `opening={"bargain","fight","shop"}`,
			`team={"shield","keeper","bow"}`, `team={"caller"}`,
		).Replace(s)
	})
	for threat := range 2 {
		r, err := p.New(Start{Class: "shaman", Chapter: "vault", Seed: 7})
		check.NoError(t, err)
		stacks := r.View().Stacks
		i := slices.IndexFunc(stacks[:], func(room Room) bool { return room.Kind == "fight" })
		id := stacks[i].ID
		r.live.Board.Threat, r.live.Board.Exposed[id] = threat, threat
		warned := strings.Contains(r.View().Stacks[i].Danger, "Late opens with Roar (5 damage) in 1 turn and starts with Might")
		check.ErrorIf(t, warned != (threat > 0), "threat %d: the room says %q", threat, r.View().Stacks[i].Danger)
		enter(t, r, "fight")
		end(t, r)
		r = restore(t, r)
		late := r.live.Combat.Foes[1]
		check.ErrorIf(t, late.Key != "late" || (late.Opening == "roar") != (threat > 0) || len(late.Auras) != threat, "threat %d: %+v", threat, late)
		if threat > 0 {
			checkTwoTurns(t, r, late)
		}
	}
}

// Arriving during the enemies' turn doesn't use up any of the aura's time.
func checkTwoTurns(t *testing.T, r *Run, late combat.Foe) {
	t.Helper()
	for left := 2; left > 0; left-- {
		auras := r.live.Combat.Foe(late.ID).Auras
		check.ErrorIf(t, len(auras) != 1 || auras[0].Turns != left, "%d turns should be left: %+v", left, auras)
		end(t, r)
	}
	check.ErrorIf(t, len(r.live.Combat.Foe(late.ID).Auras) != 0, "the aura stayed too long")
}
