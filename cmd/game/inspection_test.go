package main

import (
	"slices"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// A pending guard points forward. Once the guard lands, the badge on
// the protected enemy points back, even when that enemy has its own move.
func TestInspectGuardBothWays(t *testing.T) {
	a := sceneGame(t, 1, `{enemies={{id="shield"},{id="warrior"}}}`)
	foes := a.view.Combat.Foes
	source, target := foes[0].ID, foes[1].ID
	a.foeAreas(foes)
	a.in = input{x: spot(0), y: a.timeline(foes[0])}
	h := a.inspectField(foes, &turnPreview{})
	check.ErrorIf(t, !slices.Equal(h.related, []engine.ID{target}), "queued guard: %+v", h)
	a.moved(t, a.picked(t, "end"))
	a.still(t)

	a.fitScreen(1280, 960)
	a.zones = nil
	foes = a.view.Combat.Foes
	a.foeAreas(foes)
	a.in = input{x: spot(1), y: a.statusY()}
	h = a.inspectField(foes, &turnPreview{})
	check.ErrorIf(t, !slices.Equal(h.related, []engine.ID{source}) || h.title != "Guarded", "active guard: %+v", h)
	check.ErrorIf(t, len(h.lines) != 1 || !strings.Contains(h.lines[0].text, "50%"), "missing protection: %+v", h.lines)
	a.in.y = a.timeline(foes[1])
	h = a.inspectField(foes, &turnPreview{})
	check.ErrorIf(t, !slices.Equal(h.related, []engine.ID{0}), "the attack should light the player: %+v", h)
}

// The badge represents the protection remaining after the proposed play.
// A dead defender or a replacement at the same rank cannot keep it alive.
func TestOverlappingGuards(t *testing.T) {
	foes := []engine.Enemy{
		{ID: 1, HP: 10, Guarding: 4}, {ID: 2, HP: 10, Guarding: 4},
		{ID: 3, Guarding: 4}, {ID: 4, HP: 10},
	}
	g := guardsFor(foes, 4)
	var f engine.Forecast
	f.Foes[0] = engine.Outcome{ID: 1, Releases: true}
	h := g.explain(f)
	check.ErrorIf(t, !slices.Equal(h.related, []engine.ID{1, 2}) || g.ends(f), "%+v", h)
	f.Foes[1] = engine.Outcome{ID: 2, Releases: true}
	check.ErrorIf(t, !g.ends(f), "the last defender would stop guarding")
	check.ErrorIf(t, len(guardsFor(foes, 5)) != 0, "a replacement inherited guard")
}

// The same point on a move must still be a valid card target. The
// secondary highlights disappear during targeting and behind a menu.
func TestInspectMoveWhileAiming(t *testing.T) {
	a := sceneGame(t, 1, `{enemies={{id="warrior"}}}`)
	b := a.view.Combat
	e := b.Foes[0]
	a.foeAreas(b.Foes)
	a.in = input{x: spot(0), y: a.timeline(e)}
	a.aim.card = b.Hand[0].ID
	h := a.inspectField(b.Foes, &turnPreview{})
	check.ErrorIf(t, h.aimed != e.ID || len(h.related) > 0, "aim: %+v", h)
	a.panel = "deck"
	h = a.inspectField(b.Foes, &turnPreview{})
	check.ErrorIf(t, h.title != "" || len(h.related) > 0, "deck: %+v", h)
}

// This guard has both an interruption rule and a damage threshold. Its
// longest line used to wrap, pushing the panel over the fourth health bar.
func TestCrowdedMovePanel(t *testing.T) {
	a := sceneGame(t, 1, `{enemies={{id="warrior"},{id="warrior"},{id="shield"},{id="warrior"}}}`)
	move := a.view.Combat.Foes[2]
	for _, height := range []int{720, 800, 960} {
		a.fitScreen(1280, height)
		b, _ := a.detailLayout(detailRight, 88, moveDetails(move))
		check.ErrorIf(t, b.x+b.w != wide-32 || b.y < a.statusY()+23, "guard at %d: %+v", height, b)
		outcome := playDetails(engine.Outcome{Loss: 17, Break: true}, false)
		b, _ = a.detailLayout(detailRight, 88, append(outcome, moveDetails(move)...))
		check.ErrorIf(t, b.y < 548+a.fieldDrop() || b.y+b.h > a.abilityY(), "aim at %d: %+v", height, b)
	}
}

// Use a real paid play. Moving between the enemy and the timeline must
// change the amount of help, without changing payment or the forecast.
func TestAimingShowsOutcomeAndKeepsMoveHelp(t *testing.T) {
	a := sceneGame(t, 7, `{enemies={{id="shield"},{id="warrior"}},hand={"jab"},faces={6,5,4,3}}`)
	b := a.view.Combat
	e := b.Foes[0]
	a.foeAreas(b.Foes)
	a.click(zone{kind: "card", id: b.Hand[0].ID})
	a.in = input{x: spot(0), y: 410}
	turn := a.projection()
	h := a.inspectField(b.Foes, &turn)
	check.FatalIf(t, !turn.playing || !turn.fadedMove(e) || turn.fadedMove(b.Foes[1]), "wrong guard preview")
	check.ErrorIf(t, len(h.lines) != 1 || !strings.Contains(h.lines[0].text, "health · move breaks"), "aim: %+v", h.lines)
	a.in.y = a.timeline(e)
	hover := a.projection()
	h = a.inspectField(b.Foes, &hover)
	check.ErrorIf(t, hover != turn || len(h.lines) < 3 || !strings.Contains(h.lines[1].text, e.Intent), "move: %+v", h.lines)
	a.in.x = 40
	away := a.projection()
	check.ErrorIf(t, away.fadedMove(e), "moving off the enemy left its move dimmed")
}

// A known kill can precede an uncertain draw. Conversely, dying after
// the move, dropping guard or being delayed doesn't cancel the move.
func TestOnlyCancelledMovesFade(t *testing.T) {
	e := engine.Enemy{ID: 7}
	for _, tc := range []struct {
		o    engine.Outcome
		fade bool
	}{
		{engine.Outcome{Kill: true}, true},
		{engine.Outcome{Break: true}, true},
		{engine.Outcome{Interrupted: true}, true},
		{engine.Outcome{Falls: true}, false},
		{engine.Outcome{Delay: 2}, false},
		{engine.Outcome{Releases: true}, false},
	} {
		turn := turnPreview{playing: true}
		tc.o.ID = e.ID
		turn.after.Foes[0] = tc.o
		turn.after.Uncertain = true
		check.ErrorIf(t, turn.fadedMove(e) != tc.fade, "forecast: %+v", tc.o)
		turn.after.UnknownTarget = true
		check.ErrorIf(t, turn.fadedMove(e), "unknown target: %+v", tc.o)
	}
	idle := turnPreview{}
	check.ErrorIf(t, !idle.fadedMove(engine.Enemy{Stopped: true}), "lost the existing warning")
}

// Previewing a defence cannot make the actual End turn button safe.
// Neither an open forecast nor a failed one can prove that ending kills.
func TestEndWarningUsesOnlyCertainCurrentTurn(t *testing.T) {
	turn := turnPreview{playing: true, end: engine.Forecast{Lethal: true}}
	check.ErrorIf(t, !turn.lethalEnd(), "a proposed play hid the warning")
	turn.after.Lethal = true
	for _, end := range []engine.Forecast{{}, {Lethal: true, Open: true}, {Lethal: true, Uncertain: true}} {
		turn.end = end
		check.ErrorIf(t, turn.lethalEnd(), "unwarranted warning: %+v", end)
	}
}
