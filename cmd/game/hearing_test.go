package main

import (
	"cmp"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

func newLibrary(t *testing.T) *library {
	t.Helper()
	files, err := session.Assets("sound")
	check.NoError(t, err)
	lib, err := readSounds(files)
	check.NoError(t, err)
	return lib
}

// checkCues makes sure that there's something to play for everything that's been heard.
func (a *app) checkCues(t *testing.T, lib *library) {
	t.Helper()
	for _, c := range a.cues {
		debug := slices.ContainsFunc(c, func(name string) bool { return strings.Contains(name, "/debug_") }) // nobody records voices for them
		check.ErrorIf(t, lib.find(c) == "" && !debug, "there's no sound for any of %q", c)
	}
	a.cues = nil
}

func TestEverythingMakesASound(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_rat","at":"r1"}]`)
	lib := newLibrary(t)
	a.hearEvents()
	for _, name := range ordered {
		a.hear(name)
	}
	for _, through := range []int{0, 1, 50} {
		a.hearBlow(through)
	}
	a.hearAura(sim.Event{Who: sim.You, Aura: "a new one"}, sim.Sign{Good: true})
	a.hearAura(sim.Event{Who: sim.You, Aura: "a new one"}, sim.Sign{})
	for _, id := range a.catalog.EveryCard() {
		a.hearCard(sim.Card{ID: id})
	}
	for _, id := range a.catalog.EveryEnemy() {
		a.hear("people/" + string(id))
	}
	for name := range hushes {
		a.hear(name)
	}
	a.checkCues(t, lib)
}

// Exercise both small and large hits for every audible event.
func (a *app) hearEvents() {
	for kind, action := range playback {
		noise := action.sound
		if noise == nil {
			continue
		}
		noise(a, sim.Event{Kind: kind, Amount: 1, Card: sim.Card{ID: "debug_hit"}, Type: sim.TrueDamage})
		noise(a, sim.Event{Kind: kind, Amount: 50, Who: 3, Card: sim.Card{ID: "debug_block"}})
	}
}

// Whoever you are, and whatever you do, there's a sound for how you move.
func TestEveryMovementMakesASound(t *testing.T) {
	a := fighting(t, `"hand":[],"enemies":[{"id":"debug_rat","at":"r1"}]`)
	lib, l := newLibrary(t), a.kit.look
	for word := range l.Movements() {
		clip := l.Clip(a.you().puppet, word)
		a.hear(l.Sound(clip))
		if f, ok := l.Finisher("", clip); ok {
			a.hear(l.Sound(cmp.Or(f.Each.Swing, clip)))
			a.hear(l.Sound(cmp.Or(f.Last.Swing, clip)))
		}
	}
	a.checkCues(t, lib)
}

// Nothing in the folder is left over from something that's gone.
func TestSoundsBelongToSomething(t *testing.T) {
	known := map[string]bool{}
	a := newTestApp(t)
	for _, e := range a.kit.look.Effects() {
		known[e.Sound] = true
	}
	namedAfter(known, "cards/", a.catalog.EveryCard())
	namedAfter(known, "auras/", a.catalog.EveryAura())
	namedAfter(known, "people/", a.catalog.EveryEnemy())
	namedAfter(known, "types/", []sim.DamageType{sim.Physical, sim.Fire, sim.Poison, sim.TrueDamage})
	code := gameCode(t)
	for name := range newLibrary(t).effects {
		check.ErrorIf(t, !known[name] && !strings.Contains(code, `"`+name+`"`), "nothing ever plays %s.wav", name)
	}
}

func namedAfter[ID ~string](known map[string]bool, folder string, ids []ID) {
	for _, id := range ids {
		known[folder+string(id)] = true
	}
}

// gameCode is everywhere that a sound's name could be.
func gameCode(t *testing.T) string {
	t.Helper()
	all := []string{}
	for _, name := range []string{"hearing", "app", "events", "escape", "cell"} {
		b, err := os.ReadFile("cmd/game/" + name + ".go")
		check.NoError(t, err)
		all = append(all, string(b))
	}
	return strings.Join(all, "\n") + `"punch" "kick" "butt" "reach" "block" "dodge" "rest"` // the clips
}

// A whole run, listening to all of it.
func TestAWholeRunHasSound(t *testing.T) {
	a := newTestApp(t)
	stopSigns["debug_camp"] = sim.SignCamping
	t.Cleanup(func() { delete(stopSigns, "debug_camp") })
	lib := newLibrary(t)
	first, rest := steps(t)
	s, err := session.New(a.catalog, a.dir, *first.Run)
	check.NoError(t, err)
	a.enter(s)
	var heard []string
	for _, line := range rest {
		heard = append(heard, a.listenTo(t, lib, line))
	}
	for _, want := range []string{"stair", "camp", "fight", "keeper"} {
		check.ErrorIf(t, !slices.Contains(heard, want), "you never heard %s", want)
	}
	if last := heard[len(heard)-1]; last != "escaped" {
		t.Errorf("you got out, and it played %s", last)
	}
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

// listenTo does one line of a recording, and says what music it left on.
func (a *app) listenTo(t *testing.T, lib *library, line string) string {
	t.Helper()
	check.NoError(t, a.line(line, true))
	a.checkCues(t, lib)
	if a.tune = a.tuneNow(); lib.tunes[a.tune].file == nil {
		t.Fatalf("there's no music called %q", a.tune)
	}
	return a.tune
}

func TestMusicForWhereYouAre(t *testing.T) {
	a := newTestApp(t)
	fighting := player.View{Enemies: []player.Enemy{{ID: "rat"}}}
	keeper := player.View{Enemies: []player.Enemy{{ID: "rat"}, {ID: "bone_king"}}}
	walking := player.View{Between: true, Row: &player.Row{Phase: sim.Walking}}
	for _, step := range []struct {
		scene string
		view  player.View
		want  string
	}{
		{"title", player.View{}, "title"},
		{"run", walking, "stair"},
		{"run", fighting, "fight"},
		{"run", walking, "fight"}, // on to the next one
		{"run", keeper, "keeper"},
		{"run", fighting, "keeper"}, // he's gone, but it isn't over
		{"run", player.View{Ending: "You're out", Won: true}, "escaped"},
		{"run", player.View{Ending: "You aren't"}, "died"},
		{"who", player.View{}, "title"},
	} {
		a.view = step.view
		if step.scene == "run" {
			a.session = &session.Session{}
			a.scene = a.destination(a.view, nil)
		} else {
			a.session = nil
			a.scene = a.title()
		}
		if a.tune = a.tuneNow(); a.tune != step.want {
			t.Errorf("it's playing %q, and not %q", a.tune, step.want)
		}
	}
}

// Every layer has to be there, and go round, or it'd stop halfway through a long think.
func TestDreadHasMusic(t *testing.T) {
	d, lib := newTestApp(t).kit.look.Dread(), newLibrary(t)
	for _, l := range d.Layers {
		check.ErrorIf(t, lib.tunes[l.Tune].loops == 0, "there's no music that goes round called %q", l.Tune)
	}
	for place := range d.Places {
		check.ErrorIf(t, lib.tunes[place].file == nil, "there's no music called %q", place)
	}
}

// You only hear it where threat's still rising. When the Keeper's here, he has his own music.
func TestDreadFollowsThreat(t *testing.T) {
	a := newTestApp(t)
	for _, step := range []struct {
		tune   string
		threat int
		dread  bool
	}{{"stair", 0, false}, {"stair", 1, true}, {"fight", 60, true}, {"camp", 60, true}, {"keeper", 100, false}, {"title", 60, false}, {"escaped", 60, false}, {"died", 100, false}} {
		a.tune, a.view.Threat = step.tune, step.threat
		if got := len(a.mix()) > 1; got != step.dread {
			t.Errorf("%s at %d threat: dread is %v, and should be %v", step.tune, step.threat, got, step.dread)
		}
	}
}

// Skipping does everything that's left at once, and you should only hear a little of it.
func TestSkippingIsntDeafening(t *testing.T) {
	a := &app{}
	for range 9 {
		a.hear("hit")
	}
	for _, name := range []string{"a", "b", "c", "d", "e", "break", "won"} {
		a.hear(name)
	}
	got := a.lately()
	check.ErrorIf(t, len(got) != mostAtOnce || got[0][0] != "won" || got[1][0] != "break", "you'd hear %q", got)
	a.cues = []cue{{"hit"}, {"hit"}}
	check.ErrorIf(t, len(a.lately()) != 1, "the same sound twice at once is only louder")
}

func TestPickingThingsUpMakesASound(t *testing.T) {
	c := newControls(t, headless.Bringing{Deck: []sim.CardID{"debug_hit"}})
	c.commitFight(t)
	c.finish(t)
	c.cues = nil
	c.before = c.state()
	c.combat().choose("hand", 0)
	c.notice()
	c.letGo()
	c.notice()
	c.openSettings()
	c.notice()
	c.back()
	c.notice()
	if want := []cue{{"lift"}, {"put_down"}, {"open"}, {"close"}}; !slices.EqualFunc(c.cues, want, slices.Equal[cue]) {
		t.Errorf("you heard %q, and not %q", c.cues, want)
	}
}

// Settings from before there was any sound don't turn it off.
func TestOldSettingsHaveSound(t *testing.T) {
	dir := t.TempDir()
	check.NoError(t, os.WriteFile(dir+"/"+prefsFile, []byte(`{"shake":false,"speed":2}`), 0o600))
	if p := readPrefs(dir); p.Sound != 2 || p.Music != 2 || p.Speed != 2 || p.Shake {
		t.Errorf("got %+v", p)
	}
}

// Making an MP3 moves the music along a little, and changes every number in it. So this checks the
// real files, with what the game plays them with: a loop has to end where it started.
func TestMusicJoinsUp(t *testing.T) {
	newTestApp(t)
	for name, r := range newLibrary(t).tunes {
		if r.loops == 0 {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			start, end := r.piece(t, loopsFrom), r.piece(t, loopsFrom+r.loops*4)
			if apart := difference(start, end); apart > .15 {
				t.Errorf("the end's %.0f%% different from the start", apart*100)
			}
		})
	}
}

// piece is a fifth of a second of it, from somewhere.
func (r record) piece(t *testing.T, from int64) []float64 {
	t.Helper()
	s, err := r.unsquashed()
	check.NoError(t, err)
	if _, err := s.Seek(from, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, soundBytes/5)
	if _, err := io.ReadFull(s, b); err != nil {
		t.Fatalf("it's too short: %v", err)
	}
	all := make([]float64, len(b)/2)
	for i := range all {
		all[i] = float64(int16(uint16(b[2*i]) | uint16(b[2*i+1])<<8))
	}
	return all
}

func difference(a, b []float64) float64 {
	var off, all float64
	for i := range a {
		off += (a[i] - b[i]) * (a[i] - b[i])
		all += a[i] * a[i]
	}
	return math.Sqrt(off / all)
}
