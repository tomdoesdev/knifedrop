//go:build !windows

package checkpoint

import (
	"golang.org/x/sys/unix"
	"os"
)

// Closing the descriptor releases the lock even when a writer crashes.
func lock(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX) }
