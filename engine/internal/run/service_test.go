package run

import (
	"knifedrop/internal/check"
	"reflect"
	"strings"
	"testing"
)

func TestForgeConsumesExactlyTwoPieces(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(
			`right="ring",result="gauntlet"`, `right="glove",result="fist"`,
			"gear = {", `gear = {fist={name="Fist",effects={{when="turn",op="block",amount=6}}},`,
			"rooms = {", `rooms = {forge={kind="smith",name="Forge",text="Combine two pieces."},`,
			`cards={"sentries","hoard","spark"`, `cards={"forge","hoard","spark"`,
			`opening={"fight","chest","event"}`, `opening={"smith","chest","event"}`,
			`name="Lost spark", reward="spark"`, `name="Lost spark", reward="gloves"`,
		).Replace(s)
	})
	r := begin(t, p)
	original := r.View().Deck
	for _, kind := range []string{"event", "chest"} {
		enter(t, r, kind)
		play(t, r, choice(t, r, "claim"))
	}
	enter(t, r, "smith")
	left, right := r.View().Gear[0], r.View().Gear[1]
	merge := choice(t, r, "combine")
	bad := merge
	bad.Target = bad.Source
	reject(t, r, bad)
	play(t, r, merge)
	r = restore(t, r)
	reject(t, r, merge)
	v := r.View()
	check.ErrorIf(t, !reflect.DeepEqual(original, v.Deck) || len(v.Gear) != 1 || v.Gear[0].ID == left.ID || v.Gear[0].ID == right.ID, "forge replaced deck or retained input")
	play(t, r, choice(t, r, "leave"))
	if !hasRoom(r.View(), "fight") {
		enter(t, r, "portal")
	}
	enter(t, r, "fight")
	check.ErrorIf(t, r.View().Combat.Block != 6, "merge should activate once")
	replay(t, r)
}

func hasRoom(v View, kind string) bool {
	for _, room := range v.Stacks {
		if room.Kind == kind {
			return true
		}
	}
	return false
}

func TestHeldShop(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.NewReplacer(
			`kind="chest"`, `kind="shop",price=1`,
			`opening={"fight","chest"`, `opening={"fight","shop"`,
			`spark={name="A spark",`, `spark={name="A spark", coins=1,`,
		).Replace(s)
	})
	r := begin(t, p)
	enter(t, r, "shop")
	stock := r.View().Active
	play(t, r, choice(t, r, "leave"))
	enter(t, r, "event")
	play(t, r, choice(t, r, "claim"))
	enter(t, r, "shop")
	r = restore(t, r)
	check.ErrorIf(t, !reflect.DeepEqual(stock, r.View().Active), "stock changed")
	buy := choice(t, r, "buy")
	play(t, r, buy)
	reject(t, r, buy)
	check.ErrorIf(t, r.View().Coins != 0 || len(r.View().Gear) != 1, "incorrect purchase")
	replay(t, r)
}
