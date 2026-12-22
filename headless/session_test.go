package headless

import "testing"

func TestRecordingsAreNeverOverwritten(t *testing.T) {
	dir := t.TempDir()
	names := map[string]bool{}
	for range 5 { // fast enough to share a timestamp
		file, err := newFile(dir, 42)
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
