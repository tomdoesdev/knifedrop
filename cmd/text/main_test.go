package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A recording has to replay to the same fight, and survive being replayed
// within the same second as it was made.
func TestReplay(t *testing.T) {
	dir := t.TempDir()
	play := func(input string) string {
		var out strings.Builder
		if err := run(dir, 42, strings.NewReader(input), &out); err != nil {
			t.Fatal(err)
		}
		_, fight, _ := strings.Cut(out.String(), "\n") // the first line names the file
		return fight
	}

	first := play("play 9\nplay 1\n" + strings.Repeat("end\n", 50))
	if !strings.Contains(first, "You died") {
		t.Fatalf("doing nothing should lose:\n%s", first)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.txt"))
	if err != nil || len(files) != 1 {
		t.Fatalf("recordings: %v, %v", files, err)
	}
	recording, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if again := play(string(recording)); again != first {
		t.Errorf("the replay was different:\n%s", again)
	}
	if after, _ := os.ReadFile(files[0]); string(after) != string(recording) {
		t.Error("the replay changed the recording")
	}
}
