package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"knifedrop/headless"
	"knifedrop/sim"
)

// What you play in the terminal has to run headless and end the same way.
func TestRecordingRunsHeadless(t *testing.T) {
	dir := t.TempDir()
	var out strings.Builder
	input := "dance\nplay 9\nplay 1\n" + strings.Repeat("end\n", 50)
	if err := run(dir, 42, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "You died") {
		t.Fatalf("doing nothing should lose:\n%s", out.String())
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil || len(files) != 1 {
		t.Fatalf("recordings: %v, %v", files, err)
	}
	recording, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	f, err := headless.Run(files[0], bytes.NewReader(recording))
	if err != nil {
		t.Fatal(err)
	}
	if f.Outcome != sim.Lost {
		t.Errorf("the recording ended with %s", f.Outcome)
	}
}

func TestRecordingsAreNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for range 5 { // fast enough to share a timestamp
		file, err := newRecord(dir, 42)
		if err != nil {
			t.Fatal(err)
		}
		file.Close()
		names[file.Name()] = true
	}
	if len(names) != 5 {
		t.Errorf("only %d different names: %v", len(names), names)
	}
}

func TestParse(t *testing.T) {
	f, err := headless.Start(headless.Setup{
		Hand:    []sim.CardID{sim.Fumble, sim.Slash, sim.Bash},
		Enemies: []headless.EnemySetup{{ID: sim.Skeleton, At: sim.Square{Col: 1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		line string
		want sim.Command
	}{
		{"end", sim.Command{Kind: sim.EndTurn}},
		{"play 2", sim.Command{Kind: sim.PlayCard, Index: 1, Target: sim.Square{Col: 1}}},
		{"play 2 c3", sim.Command{Kind: sim.PlayCard, Index: 1, Target: sim.Square{Col: 2, Row: 2}}},
		{"clear 1 2 3", sim.Command{Kind: sim.ClearCard, Index: 0, Discard: []int{1, 2}}},
	} {
		if got, err := parse(tc.line, f); err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, %v", tc.line, got, err)
		}
	}
}
