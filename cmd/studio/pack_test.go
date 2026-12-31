package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/engine/design"
	"knifedrop/internal/check"
)

func TestEditingThePack(t *testing.T) {
	dir := t.TempDir()
	target := project{dir}.pack()
	src, err := os.ReadFile("../../testdata/core/core.lua")
	check.NoError(t, err)
	check.NoError(t, os.MkdirAll(filepath.Dir(target), 0700))
	check.NoError(t, os.WriteFile(target, src, 0600))
	b := project{dir}
	page, err := b.answer(edit{Action: "open"})
	check.NoError(t, err)
	req := edit{Action: "trial", Source: page.Source, Revision: page.Revision,
		Trial: design.Query{Chapter: "vault", Phase: 2, Seed: 7, Class: "shaman", Encounter: "line"}}
	draft, err := b.answer(req)
	check.NoError(t, err)
	check.ErrorIf(t, len(draft.Deals) != 12 || len(draft.Result.Steps) == 0 || len(draft.Scores) == 0, "missing designer evidence")
	check.ErrorIf(t, !draft.Scores[0].Partial, "trial required prices")
	req.Action = "save"
	req.Source = "while true do end"
	_, err = b.answer(req)
	check.ErrorIf(t, err == nil, "published invalid source")
	req.Source = strings.Replace(page.Source, "return pack", `pack.gear["gauntlet"].effects[1].amount=7
return pack`, 1)
	saved, err := b.answer(req)
	check.NoError(t, err)
	check.ErrorIf(t, saved.Revision == page.Revision || saved.Pack.Gear["gauntlet"].Effects[0].Amount != 7, "draft not published")
	req.Source = page.Source
	_, err = b.answer(req)
	check.ErrorIf(t, !errors.Is(err, errMoved), "a stale form replaced a newer file")
	after, err := os.ReadFile(target)
	check.NoError(t, err)
	check.ErrorIf(t, string(after) != saved.Source, "wrong file after conflict")
}
