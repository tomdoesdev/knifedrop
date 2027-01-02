//go:build !windows

package checkpoint

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
)

// Closing the descriptor releases the lock even when a writer crashes.
func lock(f *os.File) error { return unix.Flock(int(f.Fd()), unix.LOCK_EX) }

func tryLock(f *os.File) error {
	err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return errHeld
	}
	return err
}
