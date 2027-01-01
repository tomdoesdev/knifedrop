package run

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// Every hit starts as a base card with its own effect. One upgrade swaps it
// for a card that gives up the damage, the die and that effect.
func becoming(t *testing.T, upgrade string) *Run {
	t.Helper()
	r := begin(t, edited(t, func(s string) string {
		return strings.NewReplacer(
			`branches={"heavy_jab","quick_jab"}`, `effects={{when="played",op="block",amount=9}},branches={"other","quick_jab"}`,
			`deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab"}`,
			`cards = {`, `cards = {other={name="Other",class="pugilist",art="guard",`+upgrade+`},`,
		).Replace(s)
	}))
	enter(t, r, "event")
	play(t, r, choice(t, r, "claim"))
	card := r.View().Deck[0]
	check.ErrorIf(t, len(card.Upgrades) != 2 || card.Upgrades[0].Name != "Other" || card.Upgrades[0].Damage != 0 || card.Upgrades[1].Damage != 12, "previews %+v", card.Upgrades)
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "upgrade" && c.Branch == 1 }))
	r = restore(t, r)
	after := r.View().Deck[0]
	check.ErrorIf(t, after.ID != card.ID || after.Name != "Other" || after.Mark != "" || len(after.Upgrades) != 0, "wrong copy %+v", after)
	enter(t, r, "fight")
	return r
}

func TestUpgradeReplacesEffects(t *testing.T) {
	r := becoming(t, `cost="free",effects={{when="played",op="block",amount=2}}`)
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" }))
	check.ErrorIf(t, r.View().Combat.Block != 2, "block %d, want only the new effect", r.View().Combat.Block)
	check.ErrorIf(t, len(r.View().Combat.Rolls) != 4, "free upgrade spent a die")
	replay(t, r)
}

// The paid card decides which offers are legal after Continue.
func TestUpgradeRevealSurvivesReload(t *testing.T) {
	r := becoming(t, `cost="free",reveal={"guard"},thenblock=4`)
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "play" }))
	r = restore(t, r)
	play(t, r, choice(t, r, "keep"))
	check.ErrorIf(t, r.View().Combat.Block != 4, "lost the rest of the card")
	replay(t, r)
}

func offering(t *testing.T, kind, opening string) *Run {
	t.Helper()
	r := begin(t, edited(t, func(s string) string {
		return strings.NewReplacer(
			`spark={name="A spark", upgrades=1}`, `spark={name="A spark",coins=2,cards={pugilist={"haymaker","guard"},shaman={"wolf"}}}`,
			`gloves={name="Studded glove", gear="glove"}`, `gloves={name="A lesson",cards={pugilist={"haymaker"},shaman={"wolf"}}}`,
			`kind="chest"`, kind, `opening={"fight","chest","event"}`, opening,
		).Replace(s)
	}))
	return r
}

// Keep one card or none. The rest of the reward always arrives.
func TestRewardOffersCards(t *testing.T) {
	for take, name := range []string{"", "Haymaker", "Guard"} {
		r := offering(t, `kind="chest"`, `opening={"fight","chest","event"}`)
		before := len(r.View().Deck)
		enter(t, r, "event")
		r = restore(t, r)
		v := r.View()
		check.ErrorIf(t, len(v.Offers) != 2 || v.Offers[0].ID == v.Offers[1].ID || v.Offers[0].Name != "Haymaker" || v.Offers[1].Name != "Guard", "offers %+v", v.Offers)
		pick := func(n int) Command {
			return findCommand(t, r, func(c Command) bool { return c.Action == "claim" && c.Branch == n })
		}
		none := pick(0)
		bad := none
		bad.Branch = 3
		reject(t, r, bad)
		play(t, r, pick(take))
		r = restore(t, r)
		v = r.View()
		check.ErrorIf(t, v.Coins != 2, "coins %d", v.Coins)
		if take == 0 {
			check.ErrorIf(t, len(v.Deck) != before, "declined card joined the deck")
		} else {
			check.ErrorIf(t, len(v.Deck) != before+1 || v.Deck[before].Name != name, "wrong card %+v", v.Deck)
		}
		check.ErrorIf(t, len(v.Offers) != 0, "offers stayed after the choice")
		replay(t, r)
	}
}

func TestShopSellsItsCard(t *testing.T) {
	r := offering(t, `kind="shop",price=2`, `opening={"fight","shop","event"}`)
	enter(t, r, "event")
	play(t, r, findCommand(t, r, func(c Command) bool { return c.Branch == 0 }))
	before := len(r.View().Deck)
	enter(t, r, "shop")
	check.ErrorIf(t, len(r.View().Offers) != 1, "stock hidden")
	play(t, r, choice(t, r, "buy"))
	v := r.View()
	check.ErrorIf(t, v.Coins != 0 || len(v.Deck) != before+1 || v.Deck[before].Name != "Haymaker", "purchase %d %+v", v.Coins, v.Deck)
	replay(t, r)
}
