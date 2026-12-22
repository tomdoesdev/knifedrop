package main

import (
	"bytes"
	"os"
	"path/filepath"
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
