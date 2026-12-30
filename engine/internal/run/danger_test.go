package run

import (
	"knifedrop/internal/check"
	"reflect"
	"strings"
	"testing"
)

func vault(t *testing.T, seed uint64) *Run {
	t.Helper()
	r, err := ready(t).content.New(Start{Class: "shaman", Chapter: "vault", Seed: seed})
	check.NoError(t, err)
	return r
}

// Leave a trader available through a change of threat, then resume at the cap.
func TestAtMaximum(t *testing.T) {
	r := vault(t, 7)
	enter(t, r, "shop")
	shop := r.View().Active
	play(t, r, choice(t, r, "leave"))
	enter(t, r, "bargain")
	first := r.View()
	check.ErrorIf(t, first.NextDanger == "" || first.Active.MaxCost != 10, "missing terms")
	play(t, r, choice(t, r, "accept"))
	r = restore(t, r)
	enter(t, r, "shop")
	check.ErrorIf(t, !reflect.DeepEqual(shop, r.View().Active) || r.View().Threat != 1, "held merchant changed")
	play(t, r, choice(t, r, "buy"))
	enter(t, r, "bargain")
	play(t, r, choice(t, r, "accept"))
	v := r.View()
	check.ErrorIf(t, v.MaxHP != first.MaxHP-10 || v.Threat != 1 || v.Decision != Table, "wrong cap price")
	enter(t, r, "smith")
	play(t, r, choice(t, r, "combine"))
	play(t, r, choice(t, r, "leave"))
	enter(t, r, "portal")
	r = restore(t, r)
	check.ErrorIf(t, !hasRoom(r.View(), "camp") || !hasRoom(r.View(), "fight"), "invalid deal")
	enter(t, r, "fight")
	check.ErrorIf(t, r.View().Combat.Foes[2].Intent != "Rush", "missing future move")
	replay(t, r)
}

func TestHookTakesOnlyChest(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.Replace(s, `"sentries","gate","sentries"`, `"hoard","gate","sentries"`, 1)
	})
	for seed := range 100 {
		r, err := p.New(p.First(uint64(seed)))
		check.NoError(t, err)
		if !chestBehindFight(r) {
			continue
		}
		play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "enter" && c.Source == r.live.Board.Top().ID }))
		play(t, r, choice(t, r, "claim"))
		check.ErrorIf(t, r.View().Wins != 0 || r.View().Upgrades != 0, "chest won fight")
		enter(t, r, "fight")
		win(t, r)
		play(t, r, choice(t, r, "claim"))
		check.ErrorIf(t, len(r.View().Gear) != 1 || r.View().Upgrades != 1, "reward paid twice")
		replay(t, r)
		return
	}
	t.Fatal("no chest behind a fight")
}

// Pick a legal swap from a reproducible deal and keep the other chest alone.
func chestBehindFight(r *Run) bool {
	for i, pile := range r.live.Board.Stacks {
		if len(pile) < 2 || r.View().Stacks[i].Kind != "fight" || pile[1].Key != "hoard" {
			continue
		}
		_, err := r.Play(Command{Action: "swap", Number: 1, Source: pile[0].ID})
		return err == nil
	}
	return false
}

func TestFrozenFormation(t *testing.T) {
	r := vault(t, 7)
	// Try each legal first swap from the same deal. A fight exposed now
	// must still have its original plan after the other bargain.
	for _, room := range r.View().Stacks {
		play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "swap" && c.Source == room.ID }))
		if hasRoom(r.View(), "fight") {
			break
		}
		r = vault(t, 7)
	}
	enter(t, r, "bargain")
	play(t, r, choice(t, r, "accept"))
	r = restore(t, r)
	enter(t, r, "fight")
	check.ErrorIf(t, r.View().Combat.Foes[2].Intent != "Volley", "exposed archer changed")
	replay(t, r)
}
