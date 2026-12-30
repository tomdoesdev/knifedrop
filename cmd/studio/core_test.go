package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"knifedrop/content"
	"knifedrop/engine/design"
	"knifedrop/internal/check"
	"knifedrop/internal/checkpoint"
)

func TestCoreEditor(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "assets", "core", "core.lua")
	src, err := os.ReadFile("../../assets/core/core.lua")
	check.NoError(t, err)
	check.NoError(t, os.MkdirAll(filepath.Dir(target), 0700))
	check.NoError(t, os.WriteFile(target, src, 0600))
	b := &builder{home: dir}
	page, err := b.core(coreEdit{Action: "open"})
	check.NoError(t, err)
	req := coreEdit{Action: "trial", Source: page.Source, Revision: page.Revision,
		Trial: design.Query{Chapter: "vault", Phase: 2, Seed: 7, Class: "shaman", Encounter: "line"}}
	draft, err := b.core(req)
	check.NoError(t, err)
	check.ErrorIf(t, len(draft.Deals) != 12 || len(draft.Result.Steps) == 0 || len(draft.Scores) == 0, "missing designer evidence")
	check.ErrorIf(t, !draft.Scores[0].Partial, "trial required prices")
	req.Action = "save"
	req.Source = "while true do end"
	_, err = b.core(req)
	check.ErrorIf(t, err == nil, "published invalid source")
	req.Source = strings.Replace(page.Source, "return pack", `pack.gear["gauntlet"].effects[1].amount=7
return pack`, 1)
	saved, err := b.core(req)
	check.NoError(t, err)
	check.ErrorIf(t, saved.Revision == page.Revision || saved.Pack.Gear["gauntlet"].Effects[0].Amount != 7, "draft not published")
	req.Source = page.Source
	_, err = b.core(req)
	check.ErrorIf(t, !errors.Is(err, checkpoint.ErrChanged), "a stale form replaced a newer file")
	after, err := os.ReadFile(target)
	check.NoError(t, err)
	check.ErrorIf(t, string(after) != saved.Source, "wrong file after conflict")
}

// A direct field and the same unconditional operation use one price.
// A possible later reaction does not earn its value on every play.
func TestCoreOperationPrice(t *testing.T) {
	prices := []price{{Name: "block", Value: 0.5}}
	c := content.Card{Block: 4, Effects: []content.Effect{{When: "played", Op: "block", Amount: 2}}}
	got := estimate(c, prices)
	check.ErrorIf(t, got.Points != 3 || got.Partial, "played effect missing: %+v", got)
	c.Effects[0].When = "hit"
	got = estimate(c, prices)
	check.ErrorIf(t, got.Points != 2 || !got.Partial, "conditional effect counted: %+v", got)
}
