package main

import (
	"bufio"
	"os"
	"reflect"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/player"
	"knifedrop/session"
	"knifedrop/sim"
)

const wholeRun = "../../scenarios/whole-run-through-the-board.jsonl"

func newTestApp(t *testing.T) *app {
	t.Helper()
	t.Chdir("../..") // where assets is
	if err := session.LoadContent(); err != nil {
		t.Fatal(err)
	}
	files, err := session.Assets("look")
	if err != nil {
		t.Fatal(err)
	}
	k, err := newKit(files)
	if err != nil {
		t.Fatal(err)
	}
	return newApp(k, t.TempDir(), 1)
}

// steps is everything in a recorded run, after the line that starts it.
func steps(t *testing.T) (first headless.Line, rest []string) {
	t.Helper()
	b, err := os.ReadFile(strings.TrimPrefix(wholeRun, "../../"))
	if err != nil {
		t.Fatal(err)
	}
	for lines := bufio.NewScanner(strings.NewReader(string(b))); lines.Scan(); {
		l, err := headless.Parse(lines.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case l.Run != nil:
			first = l
		case l.Expect == nil && l.Note == "":
			rest = append(rest, lines.Text())
		}
	}
	return first, rest
}

// finish waits for everything to have been shown, without skipping any of it.
func (a *app) finish(t *testing.T) {
	t.Helper()
	const frame, most = 1000.0 / 60, 60 * 60
	a.dt = frame
	for range most {
		if a.next == nil && a.fade == nil {
			return
		}
		a.now += frame
		a.fading()
		a.rolling()
		a.move()
	}
	t.Fatal("it's still being shown a minute later")
}

// Whatever's played back, the screen ends up showing what's really true.
func TestTheScreenCatchesUp(t *testing.T) {
	a := newTestApp(t)
	first, rest := steps(t)
	s, err := session.New(a.dir, *first.Run)
	if err != nil {
		t.Fatal(err)
	}
	a.enter(s)
	for i, line := range rest {
		if err := a.line(line, false); err != nil || a.trouble != "" {
			t.Fatalf("line %d, %s: %v %s", i, line, err, a.trouble)
		}
		a.finish(t)
		a.checkView(t)
		a.checkStage(t)
	}
	if a.where() != "end" {
		t.Errorf("it finished at %q, and not at the end", a.where())
	}
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

func (a *app) checkView(t *testing.T) {
	t.Helper()
	if !reflect.DeepEqual(a.view, player.Look(a.session.Run)) {
		t.Fatalf("round %d: the screen isn't showing how things stand", a.view.Round)
	}
}

// checkStage makes sure there's one person for everyone in the fight.
func (a *app) checkStage(t *testing.T) {
	t.Helper()
	if a.where() != "fight" {
		return
	}
	for _, e := range a.view.Enemies {
		if a.people[e.Num] == nil {
			t.Errorf("there's nobody standing where %s should be", e.Name)
		}
	}
	if len(a.people) != len(a.view.Enemies)+1 {
		t.Errorf("there are %d people on the stage, and %d enemies", len(a.people), len(a.view.Enemies))
	}
}

func TestSkippingShowsTheSame(t *testing.T) {
	a := newTestApp(t)
	s, err := session.Start(a.dir, 3, headless.Choice{})
	if err != nil {
		t.Fatal(err)
	}
	a.enter(s)
	for range 400 {
		legal := s.Run.Legal()
		if len(legal) == 0 {
			break
		}
		a.do(legal[len(legal)/2])
		a.hurry()
		a.now += 100
		a.checkView(t)
	}
	if err := a.close(); err != nil {
		t.Error(err)
	}
}

func TestCardsInYourHandKeepTheirPlace(t *testing.T) {
	a := &app{}
	hand := func(ids ...sim.CardID) {
		a.view.Hand = nil
		for i, id := range ids {
			a.view.Hand = append(a.view.Hand, player.Card{ID: id, Num: i})
			a.view.Hand[i].Num = 0
		}
		a.follow()
	}
	hand("jab", "slip", "jab")
	first, slip, last := a.sprites[0], a.sprites[1], a.sprites[2]
	hand("jab", "jab", "weave")
	if a.sprites[0] != first || a.sprites[1] != last {
		t.Error("the cards you kept should be the same ones")
	}
	if len(a.fliers) != 1 || a.sprites[2] == slip {
		t.Error("the one that went should have flown off")
	}
}

func TestScriptSteps(t *testing.T) {
	s := newScript("click 10 20; # not one\nwait 5\n\n")
	if want := []string{"click 10 20", "# not one", "wait 5"}; !reflect.DeepEqual(s.steps, want) {
		t.Errorf("got %q", s.steps)
	}
	if err := s.do(nil, s.steps[0]); err != nil || len(s.queue) != 5 {
		t.Errorf("a click should move, press, and let go: %d, %v", len(s.queue), err)
	}
	if err := s.do(nil, s.steps[1]); err == nil {
		t.Error("that isn't a step")
	}
}
