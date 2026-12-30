package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"knifedrop/internal/check"
	"knifedrop/sim"
)

func TestCostsStayAsTheyreWritten(t *testing.T) {
	for _, lua := range []string{`"6"`, `"odd and 4+"`, `"free"`} {
		c, err := costIn(lua)
		check.NoError(t, err)
		sent, err := json.Marshal(c)
		check.NoError(t, err)
		var back cost
		check.NoError(t, json.Unmarshal(sent, &back))
		check.ErrorIf(t, string(sent) != lua || string(back) != lua, "%s is %s on the page, and came back as %s", lua, sent, back)
	}
	for _, lua := range []string{"2", "1 + 1"} {
		_, err := costIn(lua)
		check.ErrorIf(t, err == nil, "%s isn't something the form can change", lua)
	}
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

// A shared ability lists every class that has it.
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
