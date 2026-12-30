package look_test

import (
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"knifedrop/look"
	"knifedrop/sim"
)

// Only tests comparing artwork against shipped definitions need game content.
func content(t *testing.T) *sim.Catalog {
	t.Helper()
	catalog, err := sim.Compile(os.DirFS("../assets/content"))
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

func load(t *testing.T) *look.Look {
	t.Helper()
	l, err := look.Load(os.DirFS("../assets/look"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// Pictures can be missing, and the game still works. This is so we find out.
func TestEverythingIsDrawn(t *testing.T) {
	l, catalog := load(t), content(t)
	var want []string
	for _, means := range sim.Meanings() {
		want = append(want, "symbols/"+means+".png")
	}
	// New visible statuses use the memory coin until illustrated.
	want = append(want, "symbols/memory.png")
	for _, id := range placeable(catalog) {
		want = append(want, "placed/"+string(id)+".png")
	}
	for _, name := range l.EffectPictures() {
		want = append(want, name+".png")
	}
	for _, name := range want {
		if !l.Has(name) {
			t.Errorf("there's no picture called %s", name)
		}
	}
}

// A card can be played before it's drawn, because it gets a picture that's obviously not its own.
// To see which cards those are, run: go test ./look -run Undrawn -v
func TestUndrawnCardsHaveAPlaceholder(t *testing.T) {
	l, catalog := load(t), content(t)
	if !l.Has(look.NoPicture + ".png") {
		t.Errorf("there's no picture called %s.png", look.NoPicture)
	}
	for _, id := range catalog.EveryAura() {
		if !l.Has("coins/" + string(id) + ".png") {
			t.Logf("%s uses the memory coin", id)
		}
	}
	for _, id := range catalog.EveryCard() {
		if !l.Has("cards/" + string(id) + ".png") {
			t.Logf("%s hasn't been drawn yet", id)
		}
	}
}

// placeable is every card you can put in the line.
func placeable(catalog *sim.Catalog) []sim.CardID {
	return slices.DeleteFunc(catalog.EveryCard(), func(id sim.CardID) bool { return !id.Kind(catalog).Sets() })
}

func TestEveryoneIsAPuppet(t *testing.T) {
	l, catalog := load(t), content(t)
	who := []string{}
	for _, a := range catalog.Adventurers() {
		who = append(who, string(a.ID))
	}
	for _, id := range catalog.EveryEnemy() {
		who = append(who, string(id))
	}
	for _, id := range who {
		if _, err := l.Puppet(id); err != nil {
			t.Error(err)
		}
	}
}

func TestClipsUsePosesThatExist(t *testing.T) {
	l, catalog := load(t), content(t)
	who := []string{"skeleton"}
	for _, a := range catalog.Adventurers() {
		who = append(who, string(a.ID))
	}
	for _, id := range who {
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

// Nothing in the folder is left over from something that's gone.
func TestPicturesBelongToSomething(t *testing.T) {
	l, known := load(t), hasPictures(content(t))
	for _, name := range slices.Concat(
		pictures(t, l, "coins"), pictures(t, l, "cards"),
		pictures(t, l, "placed"), pictures(t, l, "board"),
	) {
		if !known[name] {
			t.Errorf("%s isn't a picture of anything", name)
		}
	}
}

// hasPictures is the name of every picture that something in the game would use.
func hasPictures(catalog *sim.Catalog) map[string]bool {
	known := map[string]bool{}
	// Hiding an aura must not force the author to delete its artwork.
	for _, id := range catalog.AuthorableAuras() {
		known["coins/"+string(id)] = true
	}
	// One on a die can have a coin of its own.
	for _, e := range catalog.Enchantments(false) {
		known["coins/"+string(e.ID)] = true
	}
	for _, id := range catalog.EveryCard() {
		known["cards/"+string(id)] = true
	}
	for _, id := range placeable(catalog) {
		known["placed/"+string(id)] = true
	}
	for _, card := range catalog.DelveCards() {
		known["board/"+string(card.ID)] = true
	}
	return known
}

func pictures(t *testing.T, l *look.Look, dir string) []string {
	t.Helper()
	files, err := fs.ReadDir(l.Files, dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, path.Join(dir, strings.TrimSuffix(f.Name(), ".png")))
	}
	return names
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
