package checkpoint

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"knifedrop/internal/check"
)

// Start both writers with the same generation. A lock around rename
// alone would allow both to report success.
func TestOneWriterPerRevision(t *testing.T) {
	path := filepath.Join(t.TempDir(), "slot")
	rev := ""
	var group sync.WaitGroup
	failures := make(chan error, 2)
	for _, data := range []string{"first", "second"} {
		group.Go(func() { failures <- Update(path, &rev, []byte(data)) })
	}
	group.Wait()
	a, b := <-failures, <-failures
	if a == nil {
		a, b = b, a
	}
	check.NoError(t, b)
	check.FatalIf(t, !errors.Is(a, ErrChanged), "expected one stale writer, got %v", a)
	saved, err := os.ReadFile(path)
	check.NoError(t, err)
	check.FatalIf(t, string(saved) != "first" && string(saved) != "second", "partial write %q", saved)
	check.FatalIf(t, !errors.Is(Update(path, &rev, nil), ErrChanged), "stale removal")
	current := Revision(saved)
	check.NoError(t, Update(path, &current, nil))
}

// Only one has it, the other one hears who, and it's free again afterwards.
func TestHoldNeverWaits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.lock")
	release, err := Hold(path)
	check.NoError(t, err)
	_, err = Hold(path)
	held, ok := errors.AsType[*Holder](err)
	check.FatalIf(t, !ok || held.Program != os.Getpid(), "%v", err)
	check.NoError(t, release())
	release, err = Hold(path)
	check.NoError(t, err)
	check.NoError(t, release())
}
