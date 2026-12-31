package headless

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Match one pile at a time. The other two offers and progression rules
// deliberately differ, but tools preserve those offers in both versions.
func TestRetainedStackTools(t *testing.T) {
	r, p, seed, at := fightAboveChest(t)
	ref := Reference(testCatalog(t)).(*reference)
	start := fmt.Sprintf(`{"run":{"seed":%d,"memories":20,"health":30,"deck":["debug_hit"],"equipped":["debug_sword"],"delve":{"id":"debug_dungeon","stacks":[["debug_market","debug_corner","debug_pack"],["debug_pack","debug_chest"],["debug_vault"]]}}}`, seed)
	check.NoError(t, ref.Start([]byte(start)))
	pile := ref.playing.Run.Delve.Stacks.Piles[1]
	foe, chest := pile[0].Num, pile[1].Num
	original := r.View().Stacks
	source := original[at].ID
	_, err := r.Play(engine.Command{Action: "pass", Number: 1, Source: source})
	check.ErrorIf(t, err == nil, "passed a fight")
	check.NoError(t, ref.Do([]byte(`{"pass":2,"fails":"must fight this enemy"}`)))
	check.NoError(t, ref.Do([]byte(`{"stack":2,"tool":"debug_lamp"}`)))
	_, err = r.Play(stackTool(t, r, "peek", source))
	check.NoError(t, err)
	saved, err := r.Save()
	check.NoError(t, err)
	r, err = p.Restore(saved)
	check.NoError(t, err)
	check.NoError(t, ref.Do([]byte(`{"reload":true}`)))
	before := r.View()
	below := before.Below[at]
	_, seen := ref.playing.Run.Delve.Stacks.Known[chest]
	check.ErrorIf(t, !seen || below.Kind != "chest" || before.Belt[0].Remaining != 0, "peek changed")
	check.NoError(t, ref.Do([]byte(`{"stack":2,"tool":"debug_pole"}`)))
	_, err = r.Play(stackTool(t, r, "swap", source))
	check.NoError(t, err)
	after := r.View()
	pile = ref.playing.Run.Delve.Stacks.Piles[1]
	check.ErrorIf(t, pile[0].Num != chest || pile[1].Num != foe, "original exchanged the wrong cards")
	check.ErrorIf(t, after.Stacks[at].ID != below.ID || after.Below[at].ID != source, "Core exchanged the wrong cards")
	check.ErrorIf(t, after.Belt[1].Remaining != 0 || after.Wins != 0 || after.Decision != engine.Table, "swap committed a room")
	check.ErrorIf(t, after.Stacks[(at+1)%3].ID != original[(at+1)%3].ID || after.Stacks[(at+2)%3].ID != original[(at+2)%3].ID, "other pile advanced")
}

// Use the offered item copy, just as a client must.
func stackTool(t *testing.T, r *engine.Run, effect string, top engine.ID) engine.Command {
	t.Helper()
	for _, c := range r.Choices() {
		if c.Action == effect && c.Target == top {
			return c
		}
	}
	t.Fatal("no tool for", effect)
	return engine.Command{}
}

// Find a matching deal using a disposable peek. The actual test starts
// fresh and receives only the normal player options.
func fightAboveChest(t *testing.T) (*engine.Run, *engine.Content, int, int) {
	t.Helper()
	data, err := os.ReadFile("../assets/core/core.lua")
	check.NoError(t, err)
	src := strings.Replace(string(data), `"sentries","gate","sentries"`, `"hoard","gate","sentries"`, 1)
	p, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(src)}})
	check.NoError(t, err)
	for seed := range 100 {
		r, err := p.New(p.First(uint64(seed)))
		check.NoError(t, err)
		if at := inspectPile(t, r); at >= 0 {
			fresh, err := p.New(p.First(uint64(seed)))
			check.NoError(t, err)
			return fresh, p, seed, at
		}
	}
	t.Fatal("no matching pile")
	return nil, nil, 0, 0
}

func inspectPile(t *testing.T, r *engine.Run) int {
	t.Helper()
	for at, room := range r.View().Stacks {
		if room.Kind != "fight" {
			continue
		}
		_, err := r.Play(stackTool(t, r, "peek", room.ID))
		check.NoError(t, err)
		if r.View().Below[at].Kind == "chest" {
			return at
		}
	}
	return -1
}
