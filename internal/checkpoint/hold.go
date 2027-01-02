package checkpoint

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// A Holder is the other program that has the lock, by its number. It's 0 if
// that program hasn't said it yet.
type Holder struct{ Program int }

func (h *Holder) Error() string { return fmt.Sprintf("program %d is using this", h.Program) }

var errHeld = errors.New("held")

// Hold never waits. It keeps the lock until it's released or this program
// ends, however that happens.
func Hold(path string) (release func() error, err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	err = tryLock(file)
	if err == nil {
		err = sign(file)
	}
	if errors.Is(err, errHeld) {
		err = holder(path)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file.Close, nil
}

func sign(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	_, err := file.WriteAt([]byte(strconv.Itoa(os.Getpid())), 0)
	return err
}

func holder(path string) error {
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(text)))
	return &Holder{n}
}
