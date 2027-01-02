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
		b, _ := a.detailLayout(textDetail, moveDetails(move))
		check.ErrorIf(t, b.x+b.w != wide-32 || b.x < spot(3)+100 && b.y < a.statusY()+guardHalf, "guard at %d: %+v", height, b)
		outcome := playDetails(engine.Outcome{Loss: 17, Break: true}, false)
		b, _ = a.detailLayout(textDetail, append(outcome, moveDetails(move)...))
		check.ErrorIf(t, b.x < spot(3)+100 && b.y < 548+a.fieldDrop() || b.y+b.h > a.abilityY(), "aim at %d: %+v", height, b)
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
		{engine.Outcome{Kill: true, Cancelled: true}, true},
		{engine.Outcome{Break: true, Cancelled: true}, true},
		{engine.Outcome{Interrupted: true, Cancelled: true}, true},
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

// Killing the first actor removes its interruption. The second attack should
// brighten in the same preview that predicts the extra damage.
func TestPreviewReenabledAttack(t *testing.T) {
	a := sceneGame(t, 7, `{
   enemies={{id="jammer",hp=1},{id="hitter"}},hand={"jab"},faces={6,5,4,3},
   add={
     moves={jam={name="Jam",turns=1,parts={{op="interrupt",rank=2}}},hitnine={name="Nine",turns=1,preventable=true,damage=9}},
     enemies={jammer={name="Jammer",art="skeleton_warrior",moves={"jam"},hp=15},hitter={name="Hitter",art="skeleton_warrior",moves={"hitnine"},hp=15}}
   }
 }`)
	b := a.view.Combat
	a.foeAreas(b.Foes)
	a.click(zone{kind: "card", id: b.Hand[0].ID})
	a.in = input{x: spot(0), y: 410}
	turn := a.projection()
	if !turn.playing || !turn.after.Foe(b.Foes[0].ID).Kill || turn.end.Incoming != 0 || !b.Foes[1].Stopped || turn.after.Open {
		t.Fatal("fixture did not enable the attack")
	}
	faded := turn.fadedMove(b.Foes[1])
	c, ok := a.considered()
	if !ok {
		t.Fatal("no playable command")
	}
	a.moved(t, c)
	a.still(t)
	hp := a.view.HP
	a.moved(t, a.picked(t, "end"))
	a.still(t)
	damage := hp - a.view.HP
	if damage != 9 || turn.after.Incoming != damage || faded {
		t.Errorf("forecast = %d, actual = %d, incoming attack dimmed = %v", turn.after.Incoming, damage, faded)
	}
}

// A temporary expiration during resolution is not a lasting change of
// protection when the same defender immediately guards the same ally.
func TestPreviewGuardRenewal(t *testing.T) {
	a := sceneGame(t, 7, `{
   enemies={{id="watchman"},{id="warrior"}},hand={"guard"},faces={6,5,4,3},
   add={moves={protectnow={name="Protect",turns=1,guard=2,protection=50,duration=1}},
        enemies={watchman={name="Watchman",hp=15,moves={"protectnow"},art="skeleton_warrior"}}}
 }`)
	a.moved(t, a.picked(t, "end"))
	a.still(t)
	b := a.view.Combat
	a.in = input{x: 10, y: 400}
	turn := a.projection()
	target := b.Foes[1].ID
	if turn.playing || b.Foes[0].Guarding != target {
		t.Fatal("expected an active guard without a proposed play")
	}
	crossed := guardsFor(b.Foes, target).ends(turn.after)
	details := a.inspectFoe(b.Foes[0], &turn)
	a.moved(t, a.picked(t, "end"))
	a.still(t)
	source := a.view.Combat.Foes[0]
	if source.Guarding != target || source.GuardTurns != 1 {
		t.Fatal("expected guard renewal")
	}
	if crossed || turn.after.Foes[0].GuardEnds || details.lines[0].text == "Guard removed" {
		t.Errorf("renewed guard shown as removed, details = %+v", details.lines)
	}
}

// Use a supported multi-part attack to check actual containment of the panel.
// All measurements are in game coordinates after fitting a 1280 by 720 window.
func TestLongMovePanel(t *testing.T) {
	a := sceneGame(t, 7, `{
  enemies={{id="warrior"},{id="warrior"},{id="warrior"},{id="many"}},
  add={moves={mix={name="Mix",turns=1,parts={{damage=1},{damage=2},{damage=1},{damage=2},{damage=1},{damage=2},{damage=1},{damage=2}}}},
       enemies={many={name="Many",hp=15,moves={"mix"},art="skeleton_warrior"}}}
 }`)
	a.fitScreen(1280, 720)
	b, lines := a.detailLayout(textDetail, moveDetails(a.view.Combat.Foes[3]))
	x, y := spot(3)-68, foeBarY+a.fieldDrop()
	if b.x < x+136 && b.x+b.w > x && b.y < y+barHeight && b.y+b.h > y {
		t.Errorf("%d-line panel (%.0f,%.0f)-(%.0f,%.0f) covers health (%.0f,%.0f)-(%.0f,%.0f)", len(lines), b.x, b.y, b.x+b.w, b.y+b.h, x, y, x+136, y+barHeight)
	}
	// Once the last columns fill, keep the same move below the actors,
	// with the first page visible and its remaining lines accessible.
	foes := a.view.Combat.Foes
	a.view.Combat.Foes = append(foes, engine.Enemy{ID: 81, HP: 10}, engine.Enemy{ID: 82, HP: 10})
	b, lines = a.detailLayout(textDetail, moveDetails(foes[3]))
	check.ErrorIf(t, b.y < 548+a.fieldDrop() || b.rows < 1 || b.rows >= len(lines), "full formation: %+v", b)
}
