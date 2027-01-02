package run

import (
	"bytes"
	"knifedrop/engine/internal/words"
	"knifedrop/internal/check"
	"reflect"
	"slices"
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
		if !chestBehindFight(t, r) {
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
func chestBehindFight(t *testing.T, r *Run) bool {
	t.Helper()
	for i, pile := range r.live.Board.Stacks {
		if len(pile) < 2 || r.View().Stacks[i].Kind != "fight" || pile[1].Key != "hoard" {
			continue
		}
		play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "swap" && c.Target == pile[0].ID }))
		return true
	}
	return false
}

func TestFrozenFormation(t *testing.T) {
	r := vault(t, 7)
	// Try each legal first swap from the same deal. A fight exposed now
	// must still have its original moves after the other bargain.
	for _, room := range r.View().Stacks {
		play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "swap" && c.Target == room.ID }))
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

// A legal shop lot may include a coin rebate. Use the same transaction
// as a live command, with no reveal or payment recorded by the forecast.
func TestServiceForecastIncludesReward(t *testing.T) {
	pack := edited(t, func(s string) string {
		// Author the extra reward in the disposable pack, independently
		// of the price, spacing or wording of the shipped Trader.
		return "local p=(function()\n" + s + "\nend)()\n" + `
            local shop=p.rooms.wares
            p.rewards[shop.reward].coins=shop.price
            return p`
	})
	r, err := pack.New(Start{Class: "shaman", Chapter: "vault", Seed: 7})
	check.NoError(t, err)
	enter(t, r, "bargain")
	checkServiceForecast(t, r, "accept")
	enter(t, r, "shop")
	before := r.View().Coins
	checkServiceForecast(t, r, "buy")
	if before != r.View().Coins {
		t.Fatal("expected the reward to refund the purchase")
	}
	enter(t, r, "bargain")
	checkServiceForecast(t, r, "accept")
	replay(t, r)
}

// Compare every public outcome, including health clamped by a lower cap.
// A stale command must stop working as soon as the player commits.
func checkServiceForecast(t *testing.T, r *Run, action string) {
	t.Helper()
	c := choice(t, r, action)
	before := saved(t, r)
	predicted, err := r.Forecast(c)
	check.NoError(t, err)
	if !bytes.Equal(before, saved(t, r)) {
		t.Fatal("forecast modified live state")
	}
	play(t, r, c)
	v := r.View()
	if predicted != (Forecast{Coins: v.Coins, HP: v.HP, MaxHP: v.MaxHP, Threat: v.Threat}) {
		t.Fatal("wrong forecast", action, predicted)
	}
	if _, err := r.Forecast(c); err == nil {
		t.Fatal("stale forecast accepted")
	}
}

// A covered fight shows what threat would do to it now. That's also what the
// bargain promised, and what the fight gets when its turn comes.
func TestHiddenThreat(t *testing.T) {
	for seed := range uint64(50) {
		r := vault(t, seed)
		i := slices.IndexFunc(r.live.Board.Stacks[:], func(pile []copyID) bool { return pile[0].Key == "wares" && pile[1].Key == "line" })
		if i < 0 {
			continue
		}
		play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "peek" && c.Target == r.live.Board.Stacks[i][0].ID }))
		check.ErrorIf(t, r.View().Below[i].Name == "" || r.View().Below[i].Danger != "", "before: %+v", r.View().Below[i])
		enter(t, r, "bargain")
		next := r.View().NextDanger
		check.ErrorIf(t, next == "" || !strings.Contains(words.Terms(r.View()), next), "%q", words.Terms(r.View()))
		play(t, r, choice(t, r, "accept"))
		r = restore(t, r)
		check.ErrorIf(t, r.View().Below[i].Danger != "At threat 1, "+next, "after: %q", r.View().Below[i].Danger)
		enter(t, r, "shop")
		play(t, r, choice(t, r, "buy"))
		check.ErrorIf(t, r.View().Stacks[i].Danger != next, "exposed: %q", r.View().Stacks[i].Danger)
		enter(t, r, "fight")
		check.ErrorIf(t, r.View().Combat.Foes[2].Intent != "Rush", "not what it said")
		replay(t, r)
		return
	}
	t.Fatal("no fight under the shop")
}

// At the most threat, a bargain costs maximum health. It can't take the last.
func TestBargainLeavesSomeHealth(t *testing.T) {
	r := vault(t, 7)
	enter(t, r, "bargain")
	offered := func() bool {
		return slices.ContainsFunc(r.Choices(), func(c Command) bool { return c.Action == "accept" })
	}
	r.live.Board.Threat = r.View().MaxThreat
	for health, want := range map[int]bool{11: true, 10: false} {
		r.live.Hero.MaxHP, r.live.Hero.HP = health, 1
		check.ErrorIf(t, offered() != want, "with %d maximum health, offered is %v", health, offered())
	}
}
