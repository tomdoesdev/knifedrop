package run

import (
	combat "knifedrop/engine/internal/fight/state"
	"knifedrop/internal/check"
	"testing"
)

// Serialize internally inconsistent states with valid checksums. Detect
// dangling identities before formatting a view or computing legal choices.
func TestInvalidCheckpointReferences(t *testing.T) {
	cases := map[string]func(*battle){
		"duplicate roll": func(b *battle) { b.Rolled[0].ID = b.Rolled[1].ID },
		"spoofed card":   func(b *battle) { b.Hand[0].ID = b.Foes[0].ID },
		"foreign die":    func(b *battle) { b.Pool[0] = b.Pool[1] },
		"unknown move":   func(b *battle) { b.Foes[0].Opening = "invalid" },
		"bad charge":     func(b *battle) { r := b.Rolled[0]; r.Face = 7; b.Charges = map[ID][]combat.Result{b.Hand[0].ID: {r}} },
		"unknown cover":  func(b *battle) { b.Rolled[0].Cover = "missing" },
		"full hand":      func(b *battle) { b.Hand, b.Draw = append(b.Hand, b.Draw...), nil; b.Hand = append(b.Hand, b.Hand[0]) },
		"too many dice":  func(b *battle) { b.Pool = append(b.Pool, b.Pool...); b.Pool = append(b.Pool, b.Pool...) },
		"unknown loan":   func(b *battle) { b.Lent = map[ID]int{999: 1} },
		"spent loan":     func(b *battle) { b.Lent = map[ID]int{b.Pool[3].ID: 0} },
		"your own die":   func(b *battle) { b.Lent = map[ID]int{b.Pool[3].ID: 1} },
		"gone and here":  func(b *battle) { b.Gone = append(b.Gone, b.Hand[0]) },
		"between turns":  func(b *battle) { b.Ended = true },
		"still waiting":  func(b *battle) { b.Waiting = []ID{b.Pool[0].ID} },
		"resting roll":   func(b *battle) { b.Resting = b.Rolled[0].Die.ID },
		"resting nobody": func(b *battle) { b.Resting = 999 },
		"resting twice":  func(b *battle) { b.Rolled, b.Borrowed, b.Resting = b.Rolled[1:], b.Pool[1].ID, b.Pool[0].ID },
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			r := startFight(t)
			breakIt(r.live.Combat)
			data, err := r.Save()
			if err != nil {
				t.Fatal(err)
			}
			if _, err = r.content.Restore(data); err == nil {
				t.Fatal("corrupt decision accepted")
			}
		})
	}
}

// A die names its kind, its marks and its binding. A save can't bring one that
// the pack doesn't have, wherever the die is.
func TestUnknownDice(t *testing.T) {
	where := map[string]func(*state, func(*die)){
		"owned": func(s *state, change func(*die)) { everyCopy(s, s.Hero.Dice[0].ID, change) },
		"extra": func(s *state, change func(*die)) { everyCopy(s, s.Combat.Pool[4].ID, change) },
		"stored": func(s *state, change func(*die)) {
			b := s.Combat
			paid := b.Rolled[0]
			change(&paid.Die)
			b.Rolled, b.Charges = b.Rolled[1:], map[ID][]combat.Result{b.Hand[0].ID: {paid}}
		},
	}
	what := map[string]func(*die){
		"kind": func(d *die) { d.Key = "missing" }, "mark": func(d *die) { d.Marks[5] = "missing" },
		"enchant": func(d *die) { d.Enchants[5] = "missing" }, "binding": func(d *die) { d.Binding = "missing" }, "nothing": func(*die) {},
	}
	r := supplied(t, eightJabs, `name="Jab"`, `name="Jab",extradice=1`)
	told(t, r, attack(t, r))
	for place, apply := range where {
		for name, change := range what {
			again := restore(t, r)
			apply(&again.live, change)
			data, err := again.Save()
			check.NoError(t, err)
			_, err = again.content.Restore(data)
			check.ErrorIf(t, (err == nil) != (name == "nothing"), "%s die, unknown %s: %v", place, name, err)
		}
	}
}

// EveryCopy changes a die wherever a run keeps it, so that the copies still agree.
func everyCopy(s *state, id ID, change func(*die)) {
	for _, d := range everyDie(s) {
		if d.ID == id {
			change(d)
		}
	}
}

func everyDie(s *state) []*die {
	var out []*die
	for _, list := range [][]die{s.Hero.Dice, s.Combat.Pool} {
		for i := range list {
			out = append(out, &list[i])
		}
	}
	for i := range s.Combat.Rolled {
		out = append(out, &s.Combat.Rolled[i].Die)
	}
	return out
}
