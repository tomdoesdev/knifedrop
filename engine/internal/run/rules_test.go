package run

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	core "knifedrop/content"
	"knifedrop/engine/internal/words"
	"knifedrop/internal/check"
)

func ruled(t *testing.T, rules string, changes ...string) *Run {
	t.Helper()
	return duel(t, append([]string{`classes = {`, `rules={` + rules + `},classes = {`}, changes...)...)
}

// A hand of six is dealt, redrawn and dealt again, and a save keeps it.
func TestHandSize(t *testing.T) {
	for _, n := range []int{1, 6, core.MaxHand} {
		r := ruled(t, fmt.Sprintf("hand=%d", n), `health=50`, `health=500`)
		hand := r.View().Combat.Hand
		check.ErrorIf(t, len(hand) != n, "%d cards", len(hand))
		c := Command{Number: r.live.Number, Action: "redraw"}
		for i, card := range hand {
			c.Redraw[i] = card.ID
		}
		play(t, r, c)
		r = restore(t, r)
		end(t, r)
		check.ErrorIf(t, len(r.View().Combat.Hand) != n, "%d cards next turn", len(r.View().Combat.Hand))
		replay(t, r)
	}
}

// Closing the game in the middle of a pick keeps every offer.
func TestRevealSize(t *testing.T) {
	for _, n := range []int{2, 3, 5} {
		r := ruled(t, fmt.Sprintf("reveal=%d", n), `cost="any", damage=12`, `cost="any", damage=1, reveal={"guard"}`)
		hand := r.View().Combat.Hand
		card := hand[slices.IndexFunc(hand, func(c Card) bool { return c.Name == "Jab" })]
		text := strings.Join(words.DescribeCard(card).Lines, " ")
		check.ErrorIf(t, !strings.Contains(text, fmt.Sprintf("Keep 1 of %d", n)), "%s", text)
		play(t, r, attack(t, r))
		r = restore(t, r)
		check.ErrorIf(t, len(r.View().Offers) != n, "%d offers", len(r.View().Offers))
		play(t, r, r.Choices()[n-1])
		replay(t, r)
	}
}

// What an enemy pays for a broken move can be nothing.
func TestBrokenMoveCosts(t *testing.T) {
	for _, n := range []int{0, 1, 3} {
		r := ruled(t, fmt.Sprintf("broken=%d", n), `hp=15, moves={"cut","cleave"}`, `hp=50, moves={"cleave"}`)
		steps := play(t, r, attack(t, r))
		check.ErrorIf(t, len(only(steps, "break")) != 1, "nothing broke")
		check.ErrorIf(t, r.View().Combat.Foes[0].Due != 2+n, "due in %d", r.View().Combat.Foes[0].Due)
		replay(t, r)
	}
}

func TestSteadyMoves(t *testing.T) {
	for _, steady := range []bool{false, true} {
		r := duel(t, `cost="any", damage=12`, `cost="any", damage=1,delay=2`, `cut={`, fmt.Sprintf(`cut={steady=%t,`, steady))
		foe := r.View().Combat.Foes[0]
		check.ErrorIf(t, foe.Steady != steady || strings.Contains(strings.Join(words.Openings(foe), ""), "delayed") != steady, "%+v", foe)
		c := attack(t, r)
		f, err := r.Forecast(c)
		check.NoError(t, err)
		want := 2
		if steady {
			want = 0
		}
		steps := play(t, r, c)
		due := r.View().Combat.Foes[0].Due - foe.Due
		check.ErrorIf(t, f.Foe(foe.ID).Delay != want || due != want || len(only(steps, "delay")) != want/2, "forecast %d, delayed by %d", f.Foe(foe.ID).Delay, due)
		replay(t, r)
	}
}

// The ways to play one copy of Jab on the first enemy.
func jabs(r *Run) []Command {
	b := r.View().Combat
	id := b.Hand[slices.IndexFunc(b.Hand, func(c Card) bool { return c.Name == "Jab" })].ID
	return slices.DeleteFunc(r.Choices(), func(c Command) bool {
		return c.Action != "play" || c.Source != id || c.Target != b.Foes[0].ID
	})
}

// Three fours make three pairs. The five never joins one.
func TestMatchingDice(t *testing.T) {
	for cost, ways := range map[string]int{"match:2": 3, "match:3": 1, "match:2 and 5": 3, "match:2 and any": 4, "5 and match:2": 3} {
		r := duel(t, `bone={faces={1,2,3,4,5,6}`, `bone={faces={4,4,4,4,4,4}`, `cinder={faces={1,2,3,4,5,6}`, `cinder={faces={5,5,5,5,5,5}`,
			`cost="any", damage=12`, `cost="`+cost+`", damage=12`)
		found := jabs(r)
		check.ErrorIf(t, len(found) != ways, "%s: %d ways", cost, len(found))
		play(t, r, found[0])
		replay(t, r)
	}
}

func TestRulesHaveLimits(t *testing.T) {
	for rules, want := range map[string]string{
		`hand=0`: "hand must be from 1 to 8", `hand=9`: "hand must be from 1 to 8", `reveal=1`: "reveal must be from 2 to 5",
		`deals=0`: "deals must be from 1 to 100", `broken=-1`: "broken must be from 0 to 9", `cards=4`: "unknown field", ``: "",
	} {
		_, err := loaded(func(s string) string { return strings.Replace(s, `classes = {`, `rules={`+rules+`},classes = {`, 1) })
		check.ErrorIf(t, (err != nil) != (want != ""), "%s: %v", rules, err)
		check.ErrorIf(t, err != nil && !strings.Contains(err.Error(), want), "%s: %v", rules, err)
	}
	for _, cost := range []string{"match:1", "match:4", "match:", "match:2 and match:2", "match:2 and any and any"} {
		_, err := loaded(func(s string) string { return strings.Replace(s, `cost="high"`, `cost="`+cost+`"`, 1) })
		check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "unknown cost"), "%s: %v", cost, err)
	}
	_, err := loaded(func(s string) string {
		return strings.Replace(s, `action="flip",cost="any"`, `action="flip",cost="match:2"`, 1)
	})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "one die socket"), "%v", err)
}

// Nobody writes an item's text, so it can't say anything but what happens.
func TestItemsExplainThemselves(t *testing.T) {
	r := begin(t, edited(t, func(s string) string {
		s = strings.Replace(s, `ability="turn"}`, `ability="turn",gear={"ring","gauntlet","glove","fang","charm"}}`, 1)
		s = strings.Replace(s, `classes = {`, `auras={ward={name="Ward",turns=2,text="The next hit does nothing."},bleed={name="Bleed",turns=3,harmful=true,effects={{when="turn",op="lose",amount=1,to="self"}}}},classes = {`, 1)
		return strings.Replace(s, `gear = {`, `gear = {charm={name="Charm",art="jab",effects={{when="turn",op="aura",aura="ward"},{when="hit",op="aura",aura="ward",to="self"}}},fang={name="Fang",art="jab",effects={{when="hit",op="aura",aura="bleed",amount=2,to="target"}}},`, 1)
	}))
	want := []string{
		"At the start of your turn · Gain 2 block.",
		"At the start of your turn · Gain 5 block. When you hit · Deal 4 more damage.",
		"After a direct hit, deal 2 more damage.",
		"After a direct hit · The enemy gains Bleed 2. Bleed 2: At the start of your turn · It loses 2 health. Lasts 3 turns.",
		"At the start of your turn · Gain Ward. After a direct hit · Gain Ward. Ward: The next hit does nothing. Lasts 2 turns.",
	}
	for i, item := range r.View().Gear {
		check.ErrorIf(t, item.Text != want[i], "%s: %q", item.Name, item.Text)
	}
	_, err := loaded(func(s string) string {
		return strings.Replace(s, `script="thorns",text="After a direct hit, deal 2 more damage"`, `script="thorns"`, 1)
	})
	check.ErrorIf(t, err == nil || !strings.Contains(err.Error(), "a script needs text"), "%v", err)
}
