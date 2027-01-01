package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// The preview and invalid selection must not spend the requested command.
func TestTerminal(t *testing.T) {
	pack, err := engine.Load(os.DirFS("../../testdata/core"))
	check.NoError(t, err)
	r, err := pack.New(pack.First(7))
	check.NoError(t, err)
	var out bytes.Buffer
	check.NoError(t, play(r, strings.NewReader("5\n?1\n0\n1\nq\n"), &out))
	check.ErrorIf(t, r.View().Combat.Turn != 2 || len(r.Recording().Commands) != 2, "unexpected turn or history")
	check.ErrorIf(t, !strings.Contains(out.String(), "14 incoming"), "missing preview")
}

// A bargain has no fight to describe, and still has a preview.
func TestPreviewBargain(t *testing.T) {
	pack, err := engine.Load(os.DirFS("../../testdata/core"))
	check.NoError(t, err)
	r, err := pack.New(engine.Start{Class: "shaman", Chapter: "vault", Seed: 7})
	check.NoError(t, err)
	for _, c := range r.Choices() {
		if c.Action == "enter" && roomKind(r, c.Source) == "bargain" {
			_, err = r.Play(c)
			check.NoError(t, err)
			break
		}
	}
	var out bytes.Buffer
	for i, c := range r.Choices() {
		if c.Action == "accept" {
			check.NoError(t, play(r, strings.NewReader(fmt.Sprintf("?%d\nq\n", i+1)), &out))
		}
	}
	check.ErrorIf(t, !strings.Contains(out.String(), "1 threat"), "%s", out.String())
}

func roomKind(r *engine.Run, id engine.ID) string {
	for _, room := range r.View().Stacks {
		if room.ID == id {
			return room.Kind
		}
	}
	return ""
}

// The terminal shows the piles, and says what a card did with them.
func TestPiles(t *testing.T) {
	src, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	pack, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(strings.Replace(string(src), `damage=12`, `damage=1,once=true,effects={{when="played",op="draw",amount=1}}`, 1))}})
	check.NoError(t, err)
	r, err := pack.New(pack.First(7))
	check.NoError(t, err)
	for _, action := range []string{"enter", "play"} {
		at := slices.IndexFunc(r.Choices(), func(c engine.Command) bool {
			return c.Action == action && (action == "play" && c.Target != 0 || roomKind(r, c.Source) == "fight")
		})
		var out bytes.Buffer
		check.NoError(t, play(r, strings.NewReader(fmt.Sprintf("%d\nq\n", at+1)), &out))
		want := map[string]string{"enter": "Draw pile 3 · Discard pile 0 · 4 dice next turn", "play": "Draw pile 2 · Discard pile 0 · Gone 1 · 4 dice next turn"}[action]
		check.ErrorIf(t, !strings.Contains(out.String(), want), "%s", out.String())
		check.ErrorIf(t, strings.Contains(out.String(), "  Draw 1 card") != (action == "play"), "%s", out.String())
	}
}

// Only a die that does something gets its own lines. Once it's spent, you can
// still see how far along it is.
func TestDiceLines(t *testing.T) {
	plain := engine.Die{ID: 1, Name: "Bone die"}
	busy := engine.Die{ID: 2, Name: "Cinder die", Effects: []string{"Every 2nd time (1 of 2)"}, Explains: []engine.Condition{{Name: "It", Stacks: 1, Effects: []string{"Hurts"}}}}
	for want, roll := range map[string]engine.Roll{"Cinder die (#7)\n": {ID: 7, Die: 2}, "Cinder die · Spent this turn\n": {ID: 7, Die: 1}, "Cinder die · Sits out this turn\n": {ID: 8, Die: 1}} {
		rolls := []engine.Roll{roll}
		busy.Spent, busy.Resting = strings.Contains(want, "Spent"), strings.Contains(want, "Sits")
		var out bytes.Buffer
		showDie(&out, plain, rolls)
		check.ErrorIf(t, out.Len() > 0, "an ordinary die: %s", out.String())
		showDie(&out, busy, rolls)
		want += "  Every 2nd time (1 of 2)\n  It\n    Hurts\n"
		check.ErrorIf(t, out.String() != want, "got %q, want %q", out.String(), want)
	}
}

// A fight lists the dice that only joined it, too.
func TestFightListsItsDice(t *testing.T) {
	plain := engine.Die{ID: 1, Name: "Bone die"}
	b := engine.Combat{Owned: []engine.Die{plain}, Pool: []engine.Die{plain, {ID: 2, Name: "Cinder die", Effects: []string{"Burns"}, Spent: true}}}
	var out bytes.Buffer
	showFight(&out, &b)
	check.ErrorIf(t, !strings.Contains(out.String(), "Cinder die · Spent this turn\n  Burns\n"), "%s", out.String())
}

// The terminal says the same about a move as the game's details do.
func TestShowsEveryPart(t *testing.T) {
	var out strings.Builder
	showFoe(&out, engine.Enemy{
		Name: "Herald", ID: 4, HP: 9, Intent: "War cry", Due: 2, Damage: 12, Break: 20, Preventable: true,
		Parts:    []engine.Plan{{Text: "4 damage, 3 times", Hits: []int{4, 4, 4}}, {Text: "Every other enemy gains Fury", Ends: "can be removed"}},
		Explains: []engine.Condition{{Name: "Fury", Effects: []string{"Deals 5 more damage"}}},
	})
	want := `Herald #4 · 9 HP · War cry (12) in 2 · Break with 20 more damage
  1. 4 damage, 3 times
  2. Every other enemy gains Fury (can be removed)
  Interruptible
  This move gives:
  Fury
    Deals 5 more damage
`
	check.ErrorIf(t, out.String() != want, "%s", out.String())
}
