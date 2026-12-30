// Package checkpoint updates one local recovery file at a time. An atomic
// rename protects readers, but only a guarded revision check protects writers.
package checkpoint

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrChanged = errors.New("another window changed this save")

// Revision also works for older files that predate conflict detection.
// A missing file and an existing empty file have different revisions.
func Revision(data []byte) string {
	if data == nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// Exclusive serializes a group of related files across processes. Use a
// distinct group name so Update can still protect each individual file.
func Exclusive(group string, apply func() error) (err error) {
	file, err := os.OpenFile(group+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if err = lock(file); err != nil {
		return err
	}
	return apply()
}

// Update compares and publishes under an OS lock shared by all app instances.
// Lock a stable sibling, since renaming the data changes its file identity.
// A nil expected revision explicitly starts a new game. Nil data retires a slot.
func Update(path string, expected *string, data []byte) (err error) {
	l, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, l.Close()) }()
	if err = lock(l); err != nil {
		return err
	}
	if expected != nil {
		current, err := revisionOf(path)
		if err != nil {
			return err
		}
		if current != *expected {
			return reconcile(current, data)
		}
	}
	return replace(path, data)
}

func revisionOf(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return Revision(data), err
}

// An acknowledgement may have been lost after a successful rename.
// Only an identical write can be retried safely against a newer file.
func reconcile(current string, data []byte) error {
	if data != nil && current == Revision(data) {
		return nil
	}
	return ErrChanged
}

func replace(path string, data []byte) error {
	if data == nil {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	// A legacy writer reserves .new. Never disturb that path, even if it
	// is a directory. Our unique staging files can survive a crash without
	// blocking the next attempt and stay on the destination filesystem.
	if _, e := os.Lstat(path + ".new"); e == nil {
		return fmt.Errorf("staging path %s.new is occupied", path)
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	return publish(path, data)
}

func publish(path string, data []byte) error {
	out, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".new-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	_, err = out.Write(data)
	if err == nil {
		err = out.Sync()
	}
	if err = errors.Join(err, out.Close()); err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	return nil
}
