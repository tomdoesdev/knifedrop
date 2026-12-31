package look_test

import (
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"testing"

	"knifedrop/look"
)

func load(t *testing.T) *look.Look {
	t.Helper()
	l, err := look.Load(os.DirFS("../assets/look"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// people is everyone who's been drawn. There's a folder for each.
func people(t *testing.T, l *look.Look) []string {
	t.Helper()
	folders, err := fs.ReadDir(l.Files, "people")
	if err != nil {
		t.Fatal(err)
	}
	var who []string
	for _, f := range folders {
		who = append(who, f.Name())
	}
	return who
}

// Pictures can be missing, and the game still works. This is so we find out.
func TestEffectsAreDrawn(t *testing.T) {
	l := load(t)
	for _, name := range append(l.EffectPictures(), look.NoPicture) {
		if !l.Has(name + ".png") {
			t.Errorf("there's no picture called %s", name)
		}
	}
}

func TestEveryoneIsAPuppet(t *testing.T) {
	l := load(t)
	for _, id := range people(t, l) {
		if _, err := l.Puppet(id); err != nil {
			t.Error(err)
		}
	}
}

func TestClipsUsePosesThatExist(t *testing.T) {
	l := load(t)
	for _, id := range people(t, l) {
		p, err := l.Puppet(id)
		if err != nil {
			t.Fatal(err)
		}
		for name, clip := range p.Moves.Clips {
			checkClip(t, p, name, clip)
		}
	}
}

func checkClip(t *testing.T, p *look.Puppet, name string, clip look.Clip) {
	t.Helper()
	for _, s := range clip {
		if _, ok := p.Moves.Poses[s.Pose]; !ok {
			t.Errorf("%s: %s uses a pose called %q, which doesn't exist", p.ID, name, s.Pose)
		}
	}
}

func TestBonesCarryWhatHangsFromThem(t *testing.T) {
	p := &look.Puppet{Lean: 1, Bones: map[string]look.Bone{
		"hips": {At: look.Point{0, 0}},
		"arm":  {On: "hips", At: look.Point{10, 0}},
		"hand": {On: "arm", At: look.Point{20, 0}},
	}}
	at := p.Stand(look.Turns{Hips: look.Point{0, 5}, By: map[string]float64{"arm": 90}})
	got := at["hand"].Move(look.Point{20, 0}) // straight down from the elbow
	if math.Abs(got[0]-10) > 1e-9 || math.Abs(got[1]-15) > 1e-9 {
		t.Errorf("the hand is at %v, and it should be at 10, 15", got)
	}
}

func TestClipsMoveThroughTheirPoses(t *testing.T) {
	var moves look.Moves
	err := json.Unmarshal([]byte(`{"poses": {"up": {"arm": 80}, "down": {"arm": 0}}, "clips": {"wave": [["up", 100, "hit"], ["down", 50]]}}`), &moves)
	if err != nil {
		t.Fatal(err)
	}
	p, wave := &look.Puppet{Moves: moves}, moves.Clips["wave"]
	for now, want := range map[float64]float64{0: 0, 50: 40, 100: 80, 125: 40, 500: 0} {
		if got := p.At(wave, look.Turns{}, now).By["arm"]; math.Abs(got-want) > 1e-9 {
			t.Errorf("after %v, the arm is at %v and not %v", now, got, want)
		}
	}
	if wave.Lands() != 100 || wave.Takes() != 150 {
		t.Errorf("it lands at %v and takes %v", wave.Lands(), wave.Takes())
	}
}

func TestColours(t *testing.T) {
	l := load(t)
	if l.Tone("damage") == l.Tone("block") {
		t.Error("damage and block are the same colour")
	}
	if _, err := look.Hex("red"); err == nil {
		t.Error("red was read as a colour")
	}
}
