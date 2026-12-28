package look_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"knifedrop/look"
	"knifedrop/sim"
)

// Whatever has its own look is still in the game. If something's renamed, its look needs to follow.
func TestLooksAreForThingsThatExist(t *testing.T) {
	l, catalog := load(t), content(t)
	gone(t, "card", l.Acts(look.Cards), func(id string) bool { return sim.CardID(id).Known(catalog) && !sim.CardID(id).Kind(catalog).Item() })
	gone(t, "item", l.Acts(look.Items), func(id string) bool { return sim.CardID(id).Known(catalog) && sim.CardID(id).Kind(catalog).Item() })
	gone(t, "fragment or aura", l.Worn(), func(id string) bool { return sim.AuraID(id).Known(catalog) })
	gone(t, "enemy", l.Foes(), func(id string) bool { return sim.EnemyID(id).Known(catalog) })
	gone(t, "adventurer", l.Acts(look.Abilities), func(id string) bool { return sim.AdventurerID(id).Known(catalog) })
}

func gone[V any](t *testing.T, kind string, all map[string]V, known func(id string) bool) {
	t.Helper()
	for id := range all {
		if !known(id) {
			t.Errorf("there's no %s called %q", kind, id)
		}
	}
}

// Everyone can do everything, whoever they are.
func TestEveryoneHasEveryMovement(t *testing.T) {
	l, catalog := load(t), content(t)
	who := []string{}
	for _, a := range catalog.Adventurers() {
		who = append(who, string(a.ID))
	}
	for _, id := range catalog.EveryEnemy() {
		who = append(who, string(id))
	}
	for _, id := range who {
		p, err := l.Puppet(id)
		if err != nil {
			t.Error(err)
			continue
		}
		canDoEverything(t, l, p)
	}
}

func canDoEverything(t *testing.T, l *look.Look, p *look.Puppet) {
	t.Helper()
	for word := range l.Movements() {
		if clip := l.Clip(p, word); p.Moves.Clips[clip].Lands() <= 0 {
			t.Errorf("%s can't %s with %q", p.ID, word, clip)
		}
	}
}

// Every effect says what it is, because that's all you have to go on in the card builder.
func TestEffectsAndMovementsAreDescribed(t *testing.T) {
	l := load(t)
	for _, e := range l.Effects() {
		described(t, e.ID, e.Name, e.Says)
	}
	for id, m := range l.Movements() {
		described(t, id, m.Name, m.Says, m.Group)
	}
}

func described(t *testing.T, id string, words ...string) {
	t.Helper()
	if slices.Contains(words, "") {
		t.Errorf("%q needs a name and a description, and a movement needs a group", id)
	}
}

// words is two movements, for made-up people.
const words = jab + `clip { id = "bite", who = "foe", steps = { { "out", 50, "hit" } } }
effect { id = "flash", shader = "s", colour = "#ffffff", takes = 1, size = 1 }
effect { id = "bolt", shader = "s", colour = "#ffffff", takes = 1, size = 1, goes = true }
effect { id = "fire", shader = "s", colour = "#ffffff", takes = 1, size = 1, full = 1 }
movement { id = "strike", name = "Strike", clips = { you = "jab", foe = "bite" }, target = "flash" }
movement { id = "cast", name = "Cast", clips = { you = "jab", foe = "bite" }, between = "bolt" }
usual { attack = "strike", defend = "strike", other = "cast", rest = "cast", shoot = "cast", prepare = "cast" }
`

func TestBlowsTakeTurns(t *testing.T) {
	l, err := loadMoves(words + `card { id = "a", moves = { "strike", "cast" } }`)
	if err != nil {
		t.Fatal(err)
	}
	a := l.Acting(look.Cards, "a", "cast")
	if a.Move(0) != "strike" || a.Move(1) != "cast" || a.Move(2) != "strike" {
		t.Errorf("they should be different, and then start again: %q", a.Moves)
	}
	if got := l.Acting(look.Cards, "b", "cast").Move(0); got != "cast" {
		t.Errorf("nothing says how to play the other one, so it should be as usual, and not %q", got)
	}
}

// A card only says what's different about it.
func TestEffectsComeFromTheMovement(t *testing.T) {
	l, err := loadMoves(words + `card { id = "a", self = "flash" }
card { id = "b", target = "none" }`)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]look.Shows{
		"a": {Target: "flash", Self: "flash"},
		"b": {Target: "none"},
		"c": {Target: "flash"},
	} {
		if got := l.Shown(l.Acting(look.Cards, id, "strike"), 0); got != want {
			t.Errorf("%s shows %+v, and not %+v", id, got, want)
		}
	}
	if _, ok := l.Effect(look.None); ok {
		t.Error("none is an effect")
	}
}

func TestAHeavyAttackCanBeDifferent(t *testing.T) {
	l, err := loadMoves(words + `enemy { id = "a", attack = { moves = { "cast" } } }
enemy { id = "b", attack = { moves = { "cast" } }, heavy = { moves = { "strike" } } }`)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, id := range []string{"a", "b"} {
		got[id] = l.Attacks(id, false, false).Move(0) + " " + l.Attacks(id, true, false).Move(0)
	}
	if want := map[string]string{"a": "cast cast", "b": "cast strike"}; !maps.Equal(got, want) {
		t.Errorf("got %q, and not %q", got, want)
	}
	if usual, far := l.Attacks("c", false, false).Move(0), l.Attacks("c", false, true).Move(0); usual != "strike" || far != "cast" {
		t.Errorf("as usual, it does %q, and %q from far away", usual, far)
	}
}

func TestMistakesInUsesSayWhatIsWrong(t *testing.T) {
	for text, want := range map[string]string{
		`card { id = "a", moves = { "bonk" } }`:                                   `a movement called "bonk"`,
		`card { id = "a", target = "smoke" }`:                                     `an effect called "smoke"`,
		`card { id = "a", target = "bolt" }`:                                      "from one person to another",
		`card { id = "a", between = "flash" }`:                                    "around one person",
		`aura { id = "a", lasts = "flash" }`:                                      "around one person",
		`aura { id = "a", gained = "fire" }`:                                      "for as long as",
		`enemy { id = "a", attack = { target = "smoke" } }`:                       `an effect called "smoke"`,
		`moment { id = "lunch", effect = "flash" }`:                               `no moment called "lunch"`,
		`card { id = "a" } card { id = "a" }`:                                     `two of "a"`,
		`movement { id = "x", name = "X", clips = { you = "jab" } }`:              "clips for you and foe",
		`movement { id = "x", name = "X", clips = { you = "jab", foe = "jab" } }`: `a clip for foe called "jab"`,
	} {
		if _, err := loadMoves(words + text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s\nshould say %q, and not %v", text, want, err)
		}
	}
}
