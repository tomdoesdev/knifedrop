package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/headless"
	"knifedrop/internal/check"
	"knifedrop/look"
	"knifedrop/player"
	"knifedrop/sim"
)

// Each test can share one set of definitions across its runs.
func testCatalog(t testing.TB) *sim.Catalog {
	t.Helper()
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"))
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

var marta = headless.Choice{Delve: "debug_dungeon", Adventurer: "debug_marta"}

func TestRecordingsAreNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for range 5 { // fast enough to share a timestamp
		file, err := newFile(dir, 42)
		if err != nil {
			t.Fatal(err)
		}
		mustClose(t, file)
		names[file.Name()] = true
	}
	if len(names) != 5 {
		t.Errorf("only %d different names: %v", len(names), names)
	}
}

func start(t *testing.T, dir string, seed uint64, c headless.Choice) *Session {
	t.Helper()
	s, err := Start(testCatalog(t), dir, seed, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func mustClose(t *testing.T, c io.Closer) {
	t.Helper()
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func do(t *testing.T, s *Session, c sim.Command) {
	t.Helper()
	if _, err := s.Do(c); err != nil {
		t.Fatal(err)
	}
}

// fight sets out whatever would start one, and walks into it.
func fight(t *testing.T, s *Session) {
	t.Helper()
	for range 200 {
		if !s.Run.Between() {
			return
		}
		cmd := fightMove(s)
		do(t, s, cmd)
	}
	t.Fatal("there was never a fight")
}

func fightMove(s *Session) sim.Command {
	legal := s.Run.Legal()
	fight := slices.IndexFunc(legal, func(c sim.Command) bool {
		return c.Kind == sim.UseStack && s.Run.Delve.Find(c.Source).Kind(s.Catalog()).Kind == sim.Monsters
	})
	// Pass before using, because a merchant stays where they are.
	for _, kind := range []sim.CommandKind{sim.PickCard, sim.LeaveStop, sim.PassStack, sim.UseStack, sim.FaceKeeper} {
		if fight < 0 {
			fight = slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == kind })
		}
	}
	return legal[fight]
}

func weaken(r *sim.Run) {
	for i := range r.Fight.Enemies {
		r.Fight.Enemies[i].Health = 1
	}
}

func win(t *testing.T, s *Session) {
	t.Helper()
	for !s.Run.Between() {
		weaken(s.Run)
		legal := s.Run.Legal()
		best := legal[0] // ends your turn
		for _, c := range legal {
			if c.Kind == sim.PlayCard && sim.CardByNumber(s.Run.Fight.Hand, c.Num).Kind(s.Catalog()).Targeted {
				best = c
			}
		}
		do(t, s, best)
	}
}

func TestCarryingOn(t *testing.T) {
	dir := t.TempDir()
	if CanContinue(dir) {
		t.Fatal("there's nothing to carry on with yet")
	}
	s := start(t, dir, 7, marta)
	fight(t, s)
	do(t, s, sim.Command{Kind: sim.EndTurn})
	before := s.Run.Health
	mustClose(t, s)
	s, err := Continue(s.Catalog(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Run.Number != 1 || s.Run.Fight.Round != 2 || s.Run.Health != before || s.Seed != 7 || s.Choice != marta || len(s.Opening) != 0 {
		t.Errorf("want the second turn of the first fight, got fight %d, round %d, %d health, %+v", s.Run.Number, s.Run.Fight.Round, s.Run.Health, s.Choice)
	}
	s.Run.Lasting = append(s.Run.Lasting, sim.ForTheRun("debug_grudge")) // so the fight ends
	win(t, s)
	health := s.Run.Health
	mustClose(t, s)
	if s, err = Continue(s.Catalog(), dir); err != nil || !s.Run.Between() || s.Run.Number != 1 || s.Run.Health != health {
		t.Fatalf("want to be in the board after the first fight: %v", err)
	}
	fight(t, s)
	die(t, s)
	if CanContinue(dir) {
		t.Error("you can carry on after dying")
	}
	checkRecording(t, s)
}

func die(t *testing.T, s *Session) {
	t.Helper()
	for range 500 {
		do(t, s, s.Run.Legal()[0]) // which is ending your turn, unless you have to discard first
		if s.Run.Outcome != sim.Ongoing {
			return
		}
	}
	t.Fatal("you never died")
}

// checkRecording is for a run you've lost. It has to end with how that went.
func checkRecording(t *testing.T, s *Session) {
	t.Helper()
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	again, err := headless.Run(s.Catalog(), "recording", bytes.NewReader(file))
	if err != nil || again.Outcome != sim.Lost || again.Number != s.Run.Number {
		t.Errorf("the recording went differently: %v", err)
	}
	wrong := strings.Replace(string(file), `"outcome":"lost"`, `"outcome":"won"`, 1)
	if _, err := headless.Run(s.Catalog(), "recording", strings.NewReader(wrong)); err == nil {
		t.Error("a recording that ends differently should say so")
	}
}

// Every card you move is saved, so quitting never costs you any of it.
func TestCarryingOnInTheRow(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, headless.Choice{})
	luck := rand.New(rand.NewPCG(7, 1))
	for step := 0; step < 60 && s.Run.Between(); step++ {
		legal := s.Run.Legal()
		do(t, s, legal[luck.IntN(len(legal))])
		again, err := Continue(s.Catalog(), dir)
		if err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		// As JSON, because an empty list can come back as nil.
		was, _ := json.Marshal(s.Run.Delve)
		now, _ := json.Marshal(again.Run.Delve)
		if a, b := again.Run, s.Run; !bytes.Equal(was, now) || a.Between() != b.Between() || a.Threat != b.Threat {
			t.Fatalf("step %d: came back to %s, want %s", step, now, was)
		}
		mustClose(t, again)
	}
	mustClose(t, s)
}

func TestSavesThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	mustClose(t, start(t, dir, 7, marta))
	path := filepath.Join(dir, saveFile)
	b, _ := os.ReadFile(path)
	for text, want := range map[string]string{
		"{": "save.json: unexpected end",
		regexp.MustCompile(`"version":\d+`).ReplaceAllString(string(b), `"version":1`): "save.json: this save is version 1",
	} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		checkUnreadable(t, dir, text, want)
	}
}

// checkUnreadable is for a save that says what's wrong with it, and that's kept.
func checkUnreadable(t *testing.T, dir, text, want string) {
	t.Helper()
	_, err := Continue(testCatalog(t), dir)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want it to mention %s", err, want)
	}
	if now, _ := os.ReadFile(filepath.Join(dir, saveFile)); string(now) != text {
		t.Error("trying to read a save changed it")
	}
	aside, err := SetAside(err)
	if kept, _ := os.ReadFile(aside); err != nil || string(kept) != text || CanContinue(dir) {
		t.Errorf("want it moved out of the way: %v", err)
	}
}

// If a save fails, what you did still happened, even when it has nothing to tell you about. So
// whoever's showing the run has to know that it moved on.
func TestAFailedSaveIsNotARefusal(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	s.saves = filepath.Join(dir, "nowhere", saveFile)
	legal := s.Run.Legal()
	peek := legal[slices.IndexFunc(legal, func(c sim.Command) bool { return c.Kind == sim.UseTool })]
	if _, err := s.Do(peek); !errors.Is(err, ErrUnsaved) {
		t.Errorf("got %v, want a warning", err)
	}
	if err := s.Run.Check(peek); err == nil {
		t.Error("the tool should have been used")
	}
	if _, err := s.Do(sim.Command{Kind: sim.EndTurn}); err == nil || errors.Is(err, ErrUnsaved) {
		t.Errorf("got %v, want it refused", err)
	}
	mustClose(t, s)
}

// If the rules break, the turn is half finished, so nothing after it counts.
func TestACrashStopsTheSession(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	fight(t, s)
	save, _ := os.ReadFile(filepath.Join(dir, saveFile))
	s.Run.Fight.Enemies[0].ID = "nonsense" // looking this up panics, once it's their turn
	round := s.Run.Fight.Round
	_, err := s.Do(sim.Command{Kind: sim.EndTurn})
	if err == nil || s.Crashed == nil || !strings.Contains(err.Error(), "no such enemy: nonsense") || !strings.Contains(err.Error(), s.File) {
		t.Fatalf("got %v, want it to say what broke, and where it's recorded", err)
	}
	if _, again := s.Do(sim.Command{Kind: sim.EndTurn}); again != s.Crashed || s.Run.Fight.Round != round {
		t.Errorf("it carried on: %v", again)
	}
	if now, _ := os.ReadFile(filepath.Join(dir, saveFile)); !bytes.Equal(now, save) {
		t.Error("the crash changed the save")
	}
	if back, err := Continue(s.Catalog(), dir); err != nil || back.Run.Fight.Round != 1 {
		t.Errorf("want to be able to go back: %v", err)
	}
}

// A session can begin where any file ends, and its own recording can be carried on
// with in the same way.
func TestCarryingOnFromAFile(t *testing.T) {
	dir := t.TempDir()
	text := `{"note":"walking"}
{"run":{"seed":7,"adventurer":"debug_marta","deck":["debug_hit"],"delve":{"id":"debug_dungeon","stacks":[["debug_corner","debug_pack"]]}}}
{"stack":1}`
	cat := testCatalog(t)
	first, err := Replay(cat, dir, "file", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	do(t, first, first.Run.Legal()[0])
	b, _ := os.ReadFile(first.File)
	second, err := Replay(cat, dir, "recording", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("%v in\n%s", err, b)
	}
	was, _ := json.Marshal(first.Run.Delve)
	if now, _ := json.Marshal(second.Run.Delve); second.Seed != 7 || !bytes.Equal(was, now) {
		t.Errorf("seed %d, got %s, want %s", second.Seed, now, was)
	}
	broken, err := Replay(cat, dir, "file", strings.NewReader(text+"\n"+`{"rest":true}`))
	if err == nil || broken == nil || broken.Run.Delve.StackTop(1).ID != "debug_pack" {
		t.Errorf("want to see where it went wrong, got %v, %v", broken, err)
	}
	if _, err := broken.Do(broken.Run.Legal()[0]); !errors.Is(err, errNoRecording) {
		t.Errorf("got %v, want to only be able to look at it", err)
	}
}

// Both sessions are open before either one plays. A builder draft can reuse
// the live game's IDs and still have its own printed names and Lua effects.
func TestSessionsOwnTheirContent(t *testing.T) {
	const setup = `{"setup":{"seed":5,"always":["debug_local"],"hand":["debug_local_hit"],"enemies":[{"id":"debug_ogre","at":"r1","health":40}]}}`
	const draft = `
card { id = "debug_local_hit", name = %q, cost = "1-6", description = "Deal {damage}.", on_use = { damage(3) } }
aura { id = "debug_local", name = "Local", max_stacks = 1, effects = { debug_local = true } }
effect { id = "debug_local", name = "Local", text = "Your attacks do %d more damage.",
  before_attack = function() return %d end, signs = { "+n damage" } }
`
	for name, bonus := range map[string]int{"Jab": 1, "Swing": 7} {
		t.Run(name, func(t *testing.T) {
			files := fstest.MapFS{"draft.lua": {Data: []byte(fmt.Sprintf(draft, name, bonus, bonus))}}
			cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), files)
			mustLoad(t, err)
			s, err := Replay(cat, t.TempDir(), "test", strings.NewReader(setup))
			mustLoad(t, err)
			defer mustClose(t, s)
			t.Parallel()

			checkLocalHit(t, s, name, 3+bonus)
		})
	}
}

// The forecast and the actual hit must use this session's copy of the aura.
func checkLocalHit(t *testing.T, s *Session, name string, want int) {
	t.Helper()
	if card := s.View().Hand[0]; card.Name != name || card.Targets[0].Loses != want {
		t.Fatalf("expected %s to deal %d, saw %s dealing %d", name, want, card.Name, card.Targets[0].Loses)
	}
	if _, err := s.Play(headless.Line{Play: "debug_local_hit"}); err != nil {
		t.Fatal(err)
	}
	if lost := 40 - s.Run.Fight.Enemies[0].Health; lost != want {
		t.Errorf("%s dealt %d, want %d", name, lost, want)
	}
}

// Players never get the cards that are for testing, unless they open a file that needs them.
func TestDebugCardsStayOutOfTheGame(t *testing.T) {
	t.Chdir("..")
	real, debug := filepath.Join(t.TempDir(), "real"), filepath.Join(t.TempDir(), "debug")
	mustLoad(t, os.WriteFile(real, []byte(`{"play":"a"}`), 0o644))
	mustLoad(t, os.WriteFile(debug, []byte(`{"play":"debug_hit"}`), 0o644))
	base, err := LoadContent()
	mustLoad(t, err)
	for file, want := range map[string]bool{"": false, real: false, debug: true} {
		cat, err := LoadContentFor(file)
		mustLoad(t, err)
		if got := slices.ContainsFunc(cat.EveryCard(), isDebug); got != want {
			t.Errorf("%q: there are debug cards: %v", file, got)
		}
		if cat.Version() != base.Version() {
			t.Errorf("%q: debug cards shouldn't stop anyone's save from loading", file)
		}
	}
	if _, err := LoadContentFor("nobody"); err == nil {
		t.Error("there's no such file")
	}
}

// The same goes for the pictures of them, and how they move. The game's own are always there.
func TestDebugPicturesStayOutOfTheGame(t *testing.T) {
	t.Chdir("..")
	debug := filepath.Join(t.TempDir(), "debug")
	mustLoad(t, os.WriteFile(debug, []byte(`{"play":"debug_hit"}`), 0o644))
	extra := []string{"coins/debug_wolf.png", "effects/debug_wolf.png", "moves/spirits.lua"}
	for file, want := range map[string]bool{"": false, debug: true} {
		files, err := LookFor(file)
		mustLoad(t, err)
		_, err = look.Load(files)
		mustLoad(t, err)
		all := namesIn(t, files, "coins", "effects", "moves")
		if !slices.Contains(all, "moves/effects.lua") {
			t.Errorf("%q: the game's own files are missing", file)
		}
		if got := slices.ContainsFunc(extra, func(name string) bool { return slices.Contains(all, name) }); got != want {
			t.Errorf("%q: there are debug pictures: %v", file, got)
		}
	}
	if _, err := LookFor("nobody"); err == nil {
		t.Error("there's no such file")
	}
}

func namesIn(t *testing.T, files fs.FS, folders ...string) []string {
	t.Helper()
	var all []string
	for _, folder := range folders {
		names, err := fs.Glob(files, folder+"/*")
		mustLoad(t, err)
		all = append(all, names...)
	}
	return all
}

func isDebug(id sim.CardID) bool { return strings.HasPrefix(string(id), "debug_") }

func mustLoad(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// A run you've cheated in can still be saved and played back, or it'd be no use for finding what went wrong.
func TestCheatsAreSavedAndRecorded(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	cheat := func(c sim.Cheat) { do(t, s, sim.Command{Kind: sim.Cheating, Cheat: &c}) }
	cheat(sim.Cheat{Do: sim.CheatCard, ID: "debug_star_hit", To: 2})
	cheat(sim.Cheat{Do: sim.CheatImbue, ID: "debug_heavy", Num: s.Run.Cards[len(s.Run.Cards)-1].Num})
	cheat(sim.Cheat{Do: sim.CheatStars, To: 3, Num: s.Run.Cards[len(s.Run.Cards)-1].Num})
	fight(t, s)
	cheat(sim.Cheat{Do: sim.CheatHealth, To: 9})
	cheat(sim.Cheat{Do: sim.CheatCard, ID: "debug_shield"})
	before := s.View()
	mustClose(t, s)
	file, err := os.ReadFile(s.File)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := headless.Run(s.Catalog(), "recording", bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	saved, err := Continue(s.Catalog(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer mustClose(t, saved)
	for how, got := range map[string]player.View{"saved": saved.View(), "played back": player.Look(replayed)} {
		if got.Health != 9 || !reflect.DeepEqual(got.Hand, before.Hand) || !reflect.DeepEqual(got.Own, before.Own) {
			t.Errorf("%s, it went differently: %d health, holding %v", how, got.Health, got.Hand)
		}
	}
}

// brittle starts fine. Once you have block, its effect gives an answer that isn't a number.
const brittle = `
effect { id = "debug_brittle", name = "Brittle", text = "Test",
  before_attack = function(game) if game.block > 0 then return "oops" end return 0 end }
class { id = "debug_brittle", name = "Brittle", text = "Test", deck = { "debug_block", "debug_hit", "debug_block", "debug_hit", "debug_block" } }
adventurer { id = "debug_brittle", name = "Brittle", class = "debug_brittle", slots = 0, effects = { debug_brittle = 1 } }
`

func withDraft(t *testing.T, text string) *sim.Catalog {
	t.Helper()
	cat, err := sim.Compile(os.DirFS("../assets/content"), os.DirFS("../scenarios/content"), fstest.MapFS{"draft.lua": {Data: []byte(text)}})
	mustLoad(t, err)
	return cat
}

// A rule that breaks while it's only being previewed can't stop the game, or leave a save
// that stops it again. You can still see your hand, and which results nobody knows.
func TestABrokenPreviewIsUnknown(t *testing.T) {
	dir := t.TempDir()
	s, err := Start(withDraft(t, brittle), dir, 7, headless.Choice{Delve: "debug_dungeon", Adventurer: "debug_brittle"})
	mustLoad(t, err)
	fight(t, s)
	if v := s.View(); v.Unknown || handOf(v, "debug_hit").Targets[0].Then.Uncertain {
		t.Fatal("nothing's broken yet")
	}
	do(t, s, sim.Command{Kind: sim.PlayCard, Num: handOf(s.View(), "debug_block").Num})
	size := len(s.View().Hand)
	checkUnknownHit(t, s)
	mustClose(t, s)

	again, err := Continue(s.Catalog(), dir)
	mustLoad(t, err)
	defer mustClose(t, again)
	if got := len(again.View().Hand); got != size {
		t.Errorf("came back to %d cards, want %d", got, size)
	}
	checkUnknownHit(t, again)
}

func handOf(v player.View, id sim.CardID) *player.Card {
	return &v.Hand[slices.IndexFunc(v.Hand, func(c player.Card) bool { return c.ID == id })]
}

// The quick frame and the full view have to agree, and neither can end the session.
func checkUnknownHit(t *testing.T, s *Session) {
	t.Helper()
	for how, v := range map[string]player.View{"frame": s.Frame(), "view": s.View()} {
		hit := handOf(v, "debug_hit").Inspect()
		if hit.Name == "" || !hit.Then.Uncertain && !slices.ContainsFunc(hit.Targets, func(t player.Target) bool { return t.Then.Uncertain }) {
			t.Errorf("%s: want the attack shown with an unknown result, got %+v", how, hit)
		}
	}
	if s.Crashed != nil {
		t.Errorf("a preview ended the session: %v", s.Crashed)
	}
}

// withNewEnemy changes what ships, because the version leaves out debug content.
func withNewEnemy(t *testing.T) *sim.Catalog {
	t.Helper()
	dir := t.TempDir()
	mustLoad(t, os.CopyFS(dir, os.DirFS("../assets/content")))
	mustLoad(t, os.WriteFile(filepath.Join(dir, "new_foe.lua"), []byte(`enemy { id = "new_foe", name = "New Foe", health = 5, plan = { { damage = 1 } } }`), 0o644))
	cat, err := sim.Compile(os.DirFS(dir), os.DirFS("../scenarios/content"))
	mustLoad(t, err)
	return cat
}

// Nothing is replayed between fights, so a balance change can't cost you the run. In a
// fight, the moves you made could go differently.
func TestCarryingOnAfterContentChanges(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir, 7, marta)
	was, _ := json.Marshal(s.Run.Delve)
	mustClose(t, s)

	changed := withNewEnemy(t)
	if changed.Version() == s.Catalog().Version() {
		t.Fatal("the content has to be different")
	}
	again, err := Continue(changed, dir)
	mustLoad(t, err)
	if now, _ := json.Marshal(again.Run.Delve); !bytes.Equal(was, now) {
		t.Errorf("came back to %s, want %s", now, was)
	}
	fight(t, again)
	mustClose(t, again)
	recorded, err := os.ReadFile(again.File)
	mustLoad(t, err)
	if _, err := headless.Run(changed, "recording", bytes.NewReader(recorded)); err != nil {
		t.Errorf("the new recording belongs to the new content: %v", err)
	}
	for what, read := range map[string]func() error{
		"a save in a fight": func() error { _, err := Continue(s.Catalog(), dir); return err },
		"a recording":       func() error { _, err := headless.Run(s.Catalog(), "recording", bytes.NewReader(recorded)); return err },
	} {
		if err := read(); err == nil || !strings.Contains(err.Error(), "have changed since") {
			t.Errorf("%s from other content: got %v, want it refused", what, err)
		}
	}
}

func TestStaleCheckpoint(t *testing.T) {
	dir := t.TempDir()
	a := start(t, dir, 1, marta)
	defer mustClose(t, a)
	b := start(t, dir, 2, marta)
	defer mustClose(t, b)
	if _, err := a.Do(fightMove(a)); !errors.Is(err, ErrUnsaved) || !a.Unsaved() {
		t.Fatalf("stale writer: %v", err)
	}
	if err := a.RetrySave(); err == nil {
		t.Fatal("retry replaced another game")
	}
	dirCopy, err := a.SaveCopy()
	check.NoError(t, err)
	back, err := Continue(a.Catalog(), dirCopy)
	check.NoError(t, err)
	defer mustClose(t, back)
	check.FatalIf(t, back.Seed != 1, "saved the wrong game")
	a.Run.Outcome = sim.Lost
	if err := a.RetrySave(); err == nil {
		t.Fatal("deleted another game")
	}
	resumed, err := Continue(b.Catalog(), dir)
	check.NoError(t, err)
	defer mustClose(t, resumed)
	check.FatalIf(t, resumed.Seed != 2, "lost newer run")
}

// Loading the same extra cards explicitly must give the run its own
// content version. Otherwise a later replay could silently omit them.
func TestContentWithExtraCards(t *testing.T) {
	t.Chdir("..")
	base, err := LoadContent()
	mustLoad(t, err)
	extra, err := LoadContentWith("scenarios")
	mustLoad(t, err)
	check.ErrorIf(t, !slices.ContainsFunc(extra.EveryCard(), isDebug), "missing extra cards")
	check.ErrorIf(t, extra.Version() == base.Version(), "extra content didn't change the save version")
}

// A second window may save between a failed Continue and its error dialog.
func TestRejectOnlyTheFailedSave(t *testing.T) {
	dir := t.TempDir()
	cat := testCatalog(t)
	_, missing := Continue(cat, dir)
	mustLoad(t, os.WriteFile(filepath.Join(dir, saveFile), []byte("bad"), 0600))
	_, rejected := Continue(cat, dir)
	other := start(t, dir, 13, marta)
	defer mustClose(t, other)
	for _, failure := range []error{missing, rejected} {
		if _, err := SetAside(failure); err == nil {
			t.Fatal("retired a replacement")
		}
	}
	resumed, err := Continue(cat, dir)
	mustLoad(t, err)
	defer mustClose(t, resumed)
	check.FatalIf(t, resumed.Seed != 13, "lost the replacement")
}
