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
