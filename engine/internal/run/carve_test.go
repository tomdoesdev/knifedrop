package run

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	core "knifedrop/content"
	"knifedrop/engine/internal/words"
	"knifedrop/internal/check"
)

// Given is a room of this kind with one thing for a die, and two coins. All
// your dice are the same, apart from what the test has already carved.
func given(t *testing.T, kind string, c core.Carving, carved ...Carved) *Run {
	t.Helper()
	room := core.Room{Kind: kind, Name: "Gift", Text: "A gift.", Reward: "gift"}
	switch kind {
	case "fight":
		room = core.Room{Kind: kind, Text: "A gift.", Encounter: "gift"}
	case "shop":
		room.Price = 3
	case "bargain":
		room.MaxCost = 5
	}
	return staged(t, Scene{Room: "gift", Coins: 3, Dice: []string{"bone", "bone", "bone", "bone"}, Carved: carved, Add: core.Pack{
		Rooms: map[string]core.Room{"gift": room}, Rewards: map[string]core.Reward{"gift": {Name: "Iron", Coins: 2, Carving: c}},
		Encounters: map[string]core.Encounter{"gift": {Name: "Guards", Team: []string{"bow"}, Reward: "gift"}},
	}})
}

// Staged adds something of each kind to put on a die.
func staged(t *testing.T, s Scene) *Run {
	t.Helper()
	p, err := core.Load(os.DirFS("../../../testdata/core"))
	check.NoError(t, err)
	gains := func(n int) []core.Effect { return []core.Effect{{When: "played", Op: "block", Amount: n}} }
	s.Add.Marks = map[string]core.Mark{"red": {Name: "Red"}, "blue": {Name: "Blue"}}
	s.Add.Enchants = map[string]core.Enchant{"keen": {Name: "Keen", Effects: gains(1)}, "sharp": {Name: "Sharp", Effects: gains(2)}}
	s.Add.Bindings = map[string]core.Binding{"warm": {Name: "Warm", Effects: gains(3)}, "cold": {Name: "Cold", Effects: gains(4)}}
	r, _, err := Stage(p, Start{Seed: 7, Class: "pugilist", Chapter: "vault"}, s)
	check.FatalIf(t, err != nil, "%v", err)
	return r
}

var (
	red  = core.Carving{Mark: "red"}
	keen = core.Carving{Enchant: "keen"}
	warm = core.Carving{Binding: "warm"}
)

// Takes is how you get what's in each kind of room.
var takes = map[string]string{"chest": "claim", "event": "claim", "fight": "claim", "shop": "buy", "bargain": "accept"}

// Take gets everything in the room apart from what's for a die.
func take(t *testing.T, r *Run) {
	t.Helper()
	for r.View().Decision == Fight {
		play(t, r, strongest(t, r))
	}
	c := choice(t, r, takes[r.View().Active.Kind])
	play(t, r, c)
	check.FatalIf(t, r.View().Decision != Carve, "%s led to %s", c.Action, r.View().Decision)
}

// On is the choice to put it on one of your dice. No face means all of it.
func on(r *Run, place, face int) Command {
	action := "carve"
	if face == 0 {
		action = "bind"
	}
	return Command{Number: r.live.Number, Action: action, Source: r.live.Hero.Dice[place-1].ID, Branch: face}
}

// Whatever the room, the rest of the reward arrives first. Then the room stays
// until you've chosen, and says only what's left.
func TestFindSomethingForADie(t *testing.T) {
	coins := map[string]int{"shop": 2}
	eachFind(t, func(t *testing.T, kind, benefit string, c core.Carving) {
		r := given(t, kind, c)
		before, dice := r.View(), slices.Clone(r.live.Hero.Dice)
		check.ErrorIf(t, !strings.HasSuffix(before.Active.Benefit, benefit), "promised %q", before.Active.Benefit)
		take(t, r)
		v := restore(t, r).View()
		check.ErrorIf(t, v.Coins != cmp.Or(coins[kind], 5), "%d coins", v.Coins)
		check.ErrorIf(t, v.Active.Benefit != benefit || v.Active.Price+v.Active.MaxCost != 0 || words.Terms(v)+words.RoomPrice(v.Active) != "", "what's left is %+v", v.Active)
		check.ErrorIf(t, v.Stacks[0].ID != before.Stacks[0].ID || v.Below[0].ID != 0, "the room has gone")
		check.ErrorIf(t, !slices.Equal(r.live.Hero.Dice, dice), "it chose by itself")
	})
}

// Only the die you choose is different, for good, and then the room has gone.
func TestChooseADie(t *testing.T) {
	eachFind(t, func(t *testing.T, kind, _ string, c core.Carving) {
		r, face := given(t, kind, c), 0
		if c.OnFace() {
			face = 5
		}
		want := slices.Clone(r.live.Hero.Dice)
		take(t, r)
		room := r.View().Active.ID
		play(t, r, on(r, 3, face))
		r = restore(t, r)
		want[2] = want[2].With(c, face)
		check.ErrorIf(t, want[2] == want[1] || !slices.Equal(r.live.Hero.Dice, want), "%+v", r.live.Hero.Dice)
		check.ErrorIf(t, r.View().Decision != Table || r.View().Stacks[0].ID == room, "still at %s", r.View().Decision)
	})
}

// EachFind tries a mark, an enchant and a binding in every kind of room that
// can give one.
func eachFind(t *testing.T, try func(t *testing.T, kind, benefit string, c core.Carving)) {
	for benefit, c := range map[string]core.Carving{"+Red to carve into a face": red, "+Keen to carve into a face": keen, "+Warm to bind to a die": warm} {
		for kind := range takes {
			t.Run(kind+benefit, func(t *testing.T) { try(t, kind, benefit, c) })
		}
	}
}

// A new one takes the place of the old one. The other things on the die stay,
// and so does everything on the other faces.
func TestCarveOverSomething(t *testing.T) {
	old := Carved{Die: 1, Face: 2, Carving: core.Carving{Mark: "blue", Enchant: "sharp", Binding: "cold"}}
	for _, x := range []struct {
		c     core.Carving
		face  int
		want  []string
		label string
	}{
		{red, 2, []string{"2 Red with Sharp", "Cold"}, "face 2, from 2 Blue with Sharp to 2 Red with Sharp"},
		{keen, 2, []string{"2 Blue with Keen", "Cold"}, "face 2, from 2 Blue with Sharp to 2 Blue with Keen"},
		{warm, 0, []string{"2 Blue with Sharp", "Warm"}, "Warm instead of Cold"},
	} {
		r := given(t, "chest", x.c, old)
		take(t, r)
		check.ErrorIf(t, words.Carve(r.View(), on(r, 1, x.face)) != x.label, "%s", words.Carve(r.View(), on(r, 1, x.face)))
		play(t, r, on(r, 1, x.face))
		d := r.View().Dice[0]
		equal(t, "the die", []string{words.Face(d.Faces[1]), d.Binding}, x.want)
		for _, i := range []int{0, 2, 3, 4, 5} {
			check.ErrorIf(t, words.Face(d.Faces[i]) != fmt.Sprint(i+1), "face %d is %s", i+1, words.Face(d.Faces[i]))
		}
	}
}

// You can turn it down, and then nothing about your dice changes. What came
// with it is still yours, and so is the bill.
func TestTurnItDown(t *testing.T) {
	for kind := range takes {
		r := given(t, kind, keen)
		dice := slices.Clone(r.live.Hero.Dice)
		take(t, r)
		took, room := r.View(), r.View().Active.ID
		f, err := r.Forecast(choice(t, r, "decline"))
		check.ErrorIf(t, err != nil || f.Coins != took.Coins || f.Threat != took.Threat, "%s: %+v, %v", kind, f, err)
		play(t, r, choice(t, r, "decline"))
		v := restore(t, r).View()
		check.ErrorIf(t, v.Decision != Table || v.Stacks[0].ID == room || v.Coins != took.Coins || v.Threat != took.Threat, "%s: %+v", kind, v)
		check.ErrorIf(t, !slices.Equal(r.live.Hero.Dice, dice), "%s: it changed a die", kind)
	}
}

// The game never offers what would change nothing. If that's everything, it
// says so before you take it, and you can only turn it down.
func TestNothingToChange(t *testing.T) {
	r := given(t, "shop", keen, Carved{Die: 2, Face: 4, Carving: keen})
	check.ErrorIf(t, r.View().Active.NoSpot, "warned for nothing")
	take(t, r)
	reject(t, r, on(r, 2, 4))
	check.ErrorIf(t, len(r.Choices()) != 4*core.Faces-1+1, "%d choices", len(r.Choices()))

	var all []Carved
	for die := range 4 {
		all = append(all, Carved{Die: die + 1, Carving: warm})
	}
	r = given(t, "shop", warm, all[1:]...)
	check.ErrorIf(t, r.View().Active.NoSpot, "one die still has room")
	r = given(t, "shop", warm, all...)
	check.ErrorIf(t, !r.View().Active.NoSpot, "no warning")
	take(t, r)
	r = restore(t, r)
	check.ErrorIf(t, len(r.Choices()) != 1 || r.Choices()[0].Action != "decline", "%+v", r.Choices())
}

// Extra dice copy the kind of your first die, and nothing that you put on it.
// What you carve works in a fight and is still there afterwards.
func TestCarvedDieInAFight(t *testing.T) {
	var all []Carved
	for face := range core.Faces {
		all = append(all, Carved{Die: 1, Face: face + 1, Carving: core.Carving{Mark: "red", Enchant: "keen", Binding: "warm"}})
	}
	r := staged(t, Scene{Enemies: []Stand{{ID: "bow"}}, Deck: []string{"more", "jab"}, Hand: []string{"more"}, Carved: all, Add: core.Pack{
		Cards: map[string]core.Card{"more": {Name: "More", Art: "jab", Cost: "any", Damage: 1, ExtraDice: 1}},
	}})
	b, faces := r.View().Combat, r.View().Dice[0].Faces
	steps := play(t, r, Command{Number: 1, Action: "play", Source: b.Hand[0].ID, Roll: b.Rolls[0].ID, Target: b.Foes[0].ID})
	equal(t, "block", gains(steps), []int{3, 1})
	extra := r.View().Combat.Pool[4]
	check.ErrorIf(t, extra.Name != r.View().Dice[0].Name || extra.Binding+extra.Faces[0].Mark+extra.Faces[0].Enchant != "", "%+v", extra)
	win(t, r)
	play(t, r, choice(t, r, "claim"))
	check.ErrorIf(t, r.View().Dice[0].Faces != faces || faces[3].Mark != "Red", "it didn't last: %+v", r.View().Dice[0])
}

// Each of these is a choice that the game never offered.
func TestCarveWhatIsNotOffered(t *testing.T) {
	r := given(t, "chest", keen)
	reject(t, r, on(r, 1, 1)) // you don't have it yet
	reject(t, r, Command{Number: 1, Action: "decline"})
	take(t, r)
	stale, room := on(r, 1, 1), r.View().Active.ID
	stale.Number--
	other := on(r, 1, 1)
	other.Source = room
	for _, c := range []Command{stale, other, on(r, 1, 0), on(r, 1, 7), on(r, 1, -1), {Number: 2, Action: "claim", Source: room}, {Number: 2, Action: "leave"}} {
		reject(t, r, c)
	}
	play(t, r, on(r, 1, 1))
	reject(t, r, on(r, 2, 1)) // one reward is for one face

	r = staged(t, Scene{Enemies: []Stand{{ID: "bow"}}})
	reject(t, r, on(r, 1, 1))
	reject(t, r, on(r, 1, 0))
	reject(t, r, Command{Number: 1, Action: "decline"})
}

// A save can only be carving in a room that gives something for a die.
func TestSavedInTheWrongRoom(t *testing.T) {
	for _, r := range []*Run{given(t, "chest", core.Carving{}), staged(t, Scene{Room: "fire", Phase: new(1)}), staged(t, Scene{Room: "smith"}), staged(t, Scene{Room: "wares"})} {
		for decision, want := range map[Decision]bool{r.live.Decision: true, Carve: false} {
			r.live.Decision = decision
			data, err := r.Save()
			check.NoError(t, err)
			_, err = r.content.Restore(data)
			check.ErrorIf(t, (err == nil) != want, "%s in %s: %v", decision, r.View().Active.Name, err)
		}
	}
}

// An ordinary run plays back to the same dice. Once a stack is empty, the
// table still says what the others hold.
func TestReplayCarving(t *testing.T) {
	r := begin(t, edited(t, func(s string) string {
		return strings.NewReplacer(`rewards = {`, `enchants={keen={name="Keen",effects={{when="played",op="block",amount=1}}}}, rewards = {`,
			`gloves={name="Studded glove", gear="glove"}`, `gloves={name="Studded glove", gear="glove", enchant="keen"}`).Replace(s)
	}))
	enter(t, r, "chest")
	play(t, r, choice(t, r, "claim"))
	check.ErrorIf(t, len(r.View().Gear) != 1, "the glove didn't come first")
	f, err := r.Forecast(on(r, 4, 6))
	check.ErrorIf(t, err != nil || f.HP != r.View().HP, "%+v, %v", f, err)
	play(t, r, on(r, 4, 6))
	check.ErrorIf(t, r.View().Dice[3].Faces[5].Enchant != "Keen", "%+v", r.View().Dice[3])
	replay(t, r)
	r.live.Board.Stacks[r.live.Board.Active] = nil
	check.ErrorIf(t, !hasRoom(r.View(), "fight"), "nothing on the table")
}
