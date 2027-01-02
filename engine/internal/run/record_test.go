package run

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// Edited packs exercise exactly the production loader and hook environment.
// No debug action or preloaded fight is needed.
func edited(t *testing.T, change func(string) string) *Content {
	t.Helper()
	c, err := loaded(change)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Loaded edits a copy of the test pack, and keeps what the loader says.
func loaded(change func(string) string) (*Content, error) {
	b, err := os.ReadFile("../../../testdata/core/core.lua")
	if err != nil {
		return nil, err
	}
	src := change(string(b))
	if string(b) == src {
		return nil, errors.New("the change did not match the test pack")
	}
	return Load(fstest.MapFS{"core.lua": {Data: []byte(src)}})
}

func restore(t *testing.T, r *Run) *Run {
	t.Helper()
	data, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	copy, err := r.content.Restore(data)
	if err != nil {
		t.Fatal(err)
	}
	identical(t, r, copy)
	return copy
}

func identical(t *testing.T, r, other *Run) {
	t.Helper()
	if !reflect.DeepEqual(r.live, other.live) || !reflect.DeepEqual(r.Recording(), other.Recording()) || !reflect.DeepEqual(r.Choices(), other.Choices()) {
		t.Fatal("state, commands or next choices differ")
	}
}

func replay(t *testing.T, r *Run) {
	t.Helper()
	other, err := r.content.Replay(r.Recording())
	if err != nil {
		t.Fatal(err)
	}
	identical(t, r, other)
}

func begin(t *testing.T, c *Content) *Run {
	t.Helper()
	r, err := c.New(c.First(7))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func revealing(t *testing.T) *Run {
	t.Helper()
	c := edited(t, func(s string) string {
		s = strings.Replace(s, "damage=12", "damage=1, reveal={'guard'}, thenblock=3, extradice=1", 1)
		return strings.Replace(s, "faces={1,2,3,4,5,6}", "faces={2,2,2,2,2,2}", 1)
	})
	r := begin(t, c)
	enter(t, r, "fight")
	return r
}

func TestSecondDieAndSecondOffer(t *testing.T) {
	r := revealing(t)
	v := r.View().Combat
	cmd := attack(t, r)
	cmd.Roll = v.Rolls[1].ID
	before := r.live.clone()
	f, err := r.Forecast(cmd)
	if err != nil || !f.Uncertain || !reflect.DeepEqual(before, r.live) {
		t.Fatalf("bad preview %v %v", f, err)
	}
	steps := play(t, r, cmd)
	events(t, steps, "paid", "hit", "roll", "reveal")
	if r.View().Combat.Rolls[0] != v.Rolls[0] || steps[0].Target != v.Rolls[1].ID {
		t.Fatal("spent wrong twin")
	}
	pickSecond(t, r)
}

func events(t *testing.T, steps []Step, want ...string) {
	t.Helper()
	var got []string
	for _, s := range steps {
		got = append(got, s.Kind)
	}
	if !slices.Equal(want, got) {
		t.Fatalf("events %v, want %v", got, want)
	}
}

func pickSecond(t *testing.T, r *Run) {
	t.Helper()
	other := restore(t, r)
	offers := other.View().Offers
	if len(offers) != 3 || offers[0].ID == offers[1].ID || offers[0].Name != offers[1].Name {
		t.Fatal(offers)
	}
	cmd := r.Choices()[1]
	if cmd.Source != offers[1].ID {
		t.Fatal(cmd)
	}
	events(t, play(t, other, cmd), "kept", "block")
	if other.live.Combat.Block != 3 || other.live.Combat.Hand[4].ID != cmd.Source {
		t.Fatal("lost continuation")
	}
	reject(t, other, cmd)
	play(t, r, cmd)
	identical(t, r, other)
	replay(t, other)
}

func reject(t *testing.T, r *Run, c Command) {
	t.Helper()
	before := saved(t, r)
	if _, err := r.Play(c); err == nil {
		t.Fatal("accepted", c)
	}
	if !bytes.Equal(before, saved(t, r)) {
		t.Fatal("rejected command mutated the run")
	}
}

// Saved is everything a run holds. Compare this to see if something changed
// it. A copy made by the run itself could share the very thing that changed.
func saved(t *testing.T, r *Run) []byte {
	t.Helper()
	data, err := r.Save()
	check.NoError(t, err)
	return data
}

// Status must count only accepted commands, including after a restore.
func TestMoveCount(t *testing.T) {
	r := startFight(t)
	before := len(r.Recording().Commands)
	c := attack(t, r)
	_, err := r.Forecast(c)
	check.NoError(t, err)
	rejected := errors.New("log unavailable")
	_, err = r.PlayLogged(c, func(Command, string) error { return rejected })
	check.ErrorIf(t, !errors.Is(err, rejected) || r.MoveCount() != before, "count after rejected move %d, error %v", r.MoveCount(), err)
	play(t, r, c)
	check.ErrorIf(t, r.MoveCount() != before+1, "count after play %d", r.MoveCount())
	twin := restore(t, r)
	check.ErrorIf(t, twin.MoveCount() != before+1, "count after restore %d", twin.MoveCount())
}

// A speculative save must include the move while the live run still
// excludes it. Refusing a checkpoint must leave the original intact.
func TestCandidateHistory(t *testing.T) {
	r := startFight(t)
	before, move := saved(t, r), attack(t, r)
	rejected := errors.New("save refused the move")
	var candidate []byte
	_, err := r.PlayRecorded(move, func(data Snapshot) error {
		candidate = data.Data
		check.ErrorIf(t, !bytes.Equal(saved(t, r), before), "candidate leaked into live history")
		return rejected
	})
	check.ErrorIf(t, !errors.Is(err, rejected) || !bytes.Equal(saved(t, r), before), "rejected save changed the run: %v", err)
	play(t, r, move)
	check.ErrorIf(t, !bytes.Equal(candidate, saved(t, r)), "the accepted move produced a different checkpoint")
	replay(t, restore(t, r))
}

// Branching after a restore must leave both histories independent. A
// caller can also edit a recording without changing either branch.
func TestHistoryBranches(t *testing.T) {
	r := restore(t, startFight(t))
	fork := *r
	first := r.Recording()
	move := attack(t, r)
	play(t, r, move)
	end(t, &fork)
	check.FatalIf(t, len(first.Commands)+1 != r.MoveCount() || r.MoveCount() != fork.MoveCount(), "unexpected branch lengths")
	copy := r.Recording()
	check.ErrorIf(t, !slices.Equal(copy.Commands[:len(first.Commands)], first.Commands) || copy.Commands[len(first.Commands)] != move, "branch changed a command")
	clear(copy.Commands)
	replay(t, r)
	replay(t, &fork)
}

// A long run makes an accidental copy of the command history visible.
func BenchmarkMoveCount(b *testing.B) {
	var r Run
	for range 500 {
		r.remember(Command{})
	}
	b.ReportAllocs()
	for b.Loop() {
		if r.MoveCount() != 500 {
			b.Fatal("wrong count")
		}
	}
}

// Hold the decision fixed and vary only the history length. A no-op
// recorder isolates the cost of accepting a move from checkpoint I/O.
func BenchmarkLoggedMove(b *testing.B) {
	content, err := Load(os.DirFS("../../../testdata/core"))
	check.NoError(b, err)
	for _, n := range []int{1, 500, 5000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			base, err := content.New(content.First(7))
			check.NoError(b, err)
			_, err = base.Play(Command{Number: 1, Action: "enter", Source: base.View().Stacks[1].ID})
			check.NoError(b, err)
			for base.MoveCount() < n {
				base.remember(Command{})
			}
			base.live.Number = n + 1
			move := base.Choices()[0]
			b.ReportAllocs()
			for b.Loop() {
				r := *base
				_, err := r.PlayLogged(move, func(Command, string) error { return nil })
				check.NoError(b, err)
			}
		})
	}
}

func TestRestoreAndReplay(t *testing.T) {
	r := startFight(t)
	cmd := attack(t, r)
	bad := cmd
	bad.Target = cmd.Roll
	reject(t, r, bad)
	play(t, r, cmd)
	r = restore(t, r)
	reject(t, r, cmd)
	play(t, r, choice(t, r, "end"))
	replay(t, r)
	data, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 1
	if _, err = r.content.Restore(data); err == nil {
		t.Fatal("damaged save loaded")
	}
}

// Only one thing is wrong each time, so each check has to do its own job.
func TestRefusedSaves(t *testing.T) {
	for name, breakIt := range map[string]func(*checkpoint){
		"another version": func(c *checkpoint) { c.Version-- },
		"another pack":    func(c *checkpoint) { c.Core = "other" },
		"too healthy":     func(c *checkpoint) { c.State.Hero.HP = c.State.Hero.MaxHP + 1 },
		"in debt":         func(c *checkpoint) { c.State.Hero.Coins = -1 },
		"foreign card":    func(c *checkpoint) { c.State.Hero.Deck[0].Key = "wolf" },
		"wrong room":      func(c *checkpoint) { c.State.Decision = Camp },
	} {
		r := ready(t)
		enter(t, r, "event")
		save := checkpoint{r.Recording(), r.live.clone()}
		check.NoError(t, reload(t, r, save, true))
		breakIt(&save)
		check.ErrorIf(t, reload(t, r, save, true) == nil, "%s: the save loaded", name)
	}
	r := ready(t)
	check.ErrorIf(t, reload(t, r, checkpoint{r.Recording(), r.live}, false) == nil, "a save with the wrong checksum loaded")
}

// A later version may store the same things in another way. That isn't damage.
func TestOtherVersionIsNotDamage(t *testing.T) {
	payload := []byte(`{"Version":99,"Core":"other","Commands":"none","State":7}`)
	data, err := json.Marshal(envelope{payload, sha256.Sum256(payload)})
	check.NoError(t, err)
	_, err = ready(t).content.Restore(data)
	check.ErrorIf(t, !errors.Is(err, ErrOther), "got %v", err)
}

func reload(t *testing.T, r *Run, save checkpoint, sealed bool) error {
	t.Helper()
	payload, err := json.Marshal(save)
	check.NoError(t, err)
	file := envelope{Data: payload}
	if sealed {
		file.Sum = sha256.Sum256(payload)
	}
	data, err := json.Marshal(file)
	check.NoError(t, err)
	_, err = r.content.Restore(data)
	return err
}
