package run

import (
	"strings"
	"testing"

	"knifedrop/internal/check"
)

// All four faces match. Pay the third roll to cover the second, resume,
// then compare two otherwise identical pairs against the very same foe.
func TestExactPairAndCover(t *testing.T) {
	p := edited(t, func(s string) string {
		s = strings.ReplaceAll(s, "{1,2,3,4,5,6}", "{4,4,4,4,4,4}")
		s = strings.Replace(s, `cost="any", damage=12`, `cost="even and even", damage=12`, 1)
		s = strings.Replace(s, `name="Guard"`, `name="Guard", cover="ember"`, 1)
		return strings.Replace(s, `mark="ember"}`, `mark=""}`, 1)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	dice := r.View().Combat.Rolls
	cmd := findCommand(t, r, func(c Command) bool { return c.Roll == dice[2].ID && c.Modify == dice[1].ID })
	play(t, r, cmd)
	r = restore(t, r)
	// Matching values must not transfer the visible mark to another
	// roll, even when the target was covered just before saving.
	for _, d := range r.View().Combat.Rolls {
		check.ErrorIf(t, (d.MarkID == "ember") != (d.ID == dice[1].ID), "wrong badge after Continue: %+v", d)
	}
	plain := findCommand(t, r, func(c Command) bool { return c.Roll == dice[0].ID && c.Extra[0] == dice[3].ID })
	enhanced := plain
	enhanced.Extra[0] = dice[1].ID
	invalid := enhanced
	invalid.Extra[0] = plain.Roll
	reject(t, r, invalid)
	f, err := r.Forecast(plain)
	check.NoError(t, err)
	check.ErrorIf(t, f.Kill || f.Loss != 12, "plain payment %+v", f)
	f, err = r.Forecast(enhanced)
	check.NoError(t, err)
	check.ErrorIf(t, !f.Kill, "bonus payment %+v", f)
	play(t, r, enhanced)
	check.ErrorIf(t, r.View().Combat.Rolls[0].ID != dice[3].ID, "wrong die spent")
	replay(t, r)
}

// A card's mark comes first, even after a flip. Then the face's own, and then
// the one that the kind has for every other face.
func TestWhichMarkShows(t *testing.T) {
	r := duel(t, `bone={`, `bone={mark="wolf",marks={"ember","","","","",""},`, `marks = {`, `marks = {frost={name="Frost"},`, `name="Guard"`, `name="Guard", cover="frost"`)
	d := r.View().Combat.Pool[0]
	equal(t, "faces", []string{d.Faces[0].MarkID, d.Faces[1].MarkID}, []string{"ember", "wolf"})
	id := r.View().Combat.Rolls[0].ID
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Modify == id }))
	told(t, r, findCommand(t, r, func(c Command) bool { return c.Action == "ability" && c.Roll == id }))
	mark := r.View().Combat.Rolls[0].MarkID
	check.ErrorIf(t, mark != "frost", "a covered die that flipped shows %q", mark)
	told(t, r, choice(t, r, "end"))
	got := r.View().Combat.Rolls[0]
	want := d.Faces[got.Face-1].MarkID
	check.ErrorIf(t, got.MarkID != want, "rolled again, face %d shows %q, want %q", got.Face, got.MarkID, want)
}

func findCommand(t *testing.T, r *Run, f func(Command) bool) Command {
	t.Helper()
	for _, c := range r.Choices() {
		if f(c) {
			return c
		}
	}
	t.Fatal("missing choice")
	return Command{}
}

func TestChargeSurvivesTurnAndReload(t *testing.T) {
	p := edited(t, func(s string) string {
		s = strings.ReplaceAll(s, "{1,2,3,4,5,6}", "{4,4,4,4,4,4}")
		s = strings.Replace(s, `cost="any", damage=12`, `cost="charge:8", damage=12`, 1)
		return strings.Replace(s, `deck={"jab","guard","haymaker","jab","guard","jab","haymaker","guard"}`, `deck={"jab","jab"}`, 1)
	})
	r := begin(t, p)
	enter(t, r, "fight")
	c := choice(t, r, "charge")
	play(t, r, c)
	play(t, r, choice(t, r, "end"))
	r = restore(t, r)
	// The collection and hand must show progress on the same physical
	// copy after Continue, even though both of these cards look alike.
	view := r.View()
	for _, list := range [][]Card{view.Deck, view.Combat.Hand} {
		check.ErrorIf(t, len(list) != 2, "missing charged copies")
		for _, card := range list {
			want := 0
			if card.ID == c.Source {
				want = 4
			}
			check.ErrorIf(t, card.Charged != want, "copy %d shows %d charge, want %d", card.ID, card.Charged, want)
		}
	}
	next := attack(t, r)
	check.ErrorIf(t, next.Source != c.Source, "charged the wrong copy")
	play(t, r, next)
	check.ErrorIf(t, len(r.live.Combat.Charges) != 0, "charge not consumed")
	replay(t, r)
}
