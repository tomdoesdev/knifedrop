package run

import (
	combat "knifedrop/engine/internal/fight/state"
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
