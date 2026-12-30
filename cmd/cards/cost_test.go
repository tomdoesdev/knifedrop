package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

// A die that shows 6 and 6 exertion look alike, so they mustn't turn into each other.
func TestCostsStayAsTheyreWritten(t *testing.T) {
	for lua, page := range map[string]string{`"6"`: `"6"`, `6`: `6`, `"odd and 4+"`: `"odd and 4+"`, `0`: `0`} {
		c, err := costIn(lua)
		check.NoError(t, err)
		sent, err := json.Marshal(c)
		check.NoError(t, err)
		var back cost
		check.NoError(t, json.Unmarshal(sent, &back))
		check.ErrorIf(t, string(sent) != page || string(back) != lua, "%s is %s on the page, and came back as %s", lua, sent, back)
	}
	_, err := costIn("1 + 1")
	check.ErrorIf(t, err == nil, "a sum isn't something the form can change")
}

func TestSavingDice(t *testing.T) {
	b := tryOut(t)
	c := cardsOf(t, b)["test_hit"]
	d := c.Draft
	d.Cost = `"charge 12"`
	_, err := b.save(d, c.Lua)
	check.NoError(t, err)
	check.ErrorIf(t, !strings.Contains(read(t, b, c.File), `cost = "charge 12"`), "it didn't save the charge")
	d.Cost = `"7+"`
	got, err := b.try(d, cardsOf(t, b)["test_hit"].Lua)
	check.NoError(t, err)
	check.ErrorIf(t, got.Problem == "", "no die shows 7")
}

// Someone who rolls dice has no ability of their own, so there's nothing to list or replace.
func TestClassAbilitiesSayWhoUsesThem(t *testing.T) {
	b := workshopCopy(t)
	uses := map[string][]string{}
	for _, e := range shelfOf(t, b, "game").Quick {
		check.ErrorIf(t, e.Name == "", "%s has no name", e.ID)
		uses[e.ID] = e.Uses
	}
	cat, err := sim.Compile(b.files())
	check.NoError(t, err)
	for _, c := range cat.Classes() {
		if id := c.AbilityID(); id != "" {
			check.ErrorIf(t, !slices.Contains(uses["ability:"+id], c.Name), "%s doesn't say that the %s uses it", id, c.Name)
		}
	}
}
