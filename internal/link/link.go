// Package link takes typed lines from kdh to the window that has the same log
// open. Both are on this computer, and only their owner can connect. Each
// message is one line of JSON.
package link

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Hello is the first thing that the window says. It has what the window noted
// when it started, so that kdh can tell if something has changed since.
type Hello struct {
	Look    string `json:"look"` // fingerprints of the files and of the game
	Game    string `json:"game"`
	Fast    bool   `json:"fast"`
	Program int    `json:"program"`
}

// A Status is what the window would do with a line now.
type Status struct {
	Ready   bool   `json:"ready"`
	Moves   int    `json:"moves"`             // in the log
	Waiting string `json:"waiting,omitempty"` // for what
	Player  bool   `json:"player,omitempty"`  // only the player can end this
}

// An Answer comes once for each line, after the window has shown it.
type Answer struct {
	Text  string `json:"text"`
	Error string `json:"error,omitempty"` // and then the rest isn't played
}

// A note goes to kdh, and an ask goes to the window. Each does one thing.
type note struct {
	Hello  *Hello  `json:"hello,omitempty"`
	Busy   bool    `json:"busy,omitempty"`
	Status *Status `json:"status,omitempty"`
	NotNow bool    `json:"notnow,omitempty"`
	Answer *Answer `json:"answer,omitempty"`
}

type ask struct {
	Line  string `json:"line"`
	Close bool   `json:"close,omitempty"`
}

// Every is how often a window that's alive says so.
const every = time.Second

// Longest is what a Mac allows for the path of a socket. It counts from the
// project's folder, so it doesn't matter where the project is.
const longest = 103

// Place is where the socket goes, in the folder of its log.
func Place(folder string) (string, error) {
	path := filepath.Join(folder, "window.sock")
	if over := len(path) - longest; over > 0 {
		return "", fmt.Errorf("the name of this log is too long for a window. Make it %d letters shorter", over)
	}
	return path, nil
}

// Private makes a folder that only its owner can open. A socket's own
// permissions don't count on every system, but those of its folder do.
func Private(folder string) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	return os.Chmod(folder, 0o700)
}

// FileMark is the fingerprint of one file.
func FileMark(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	_, err = io.Copy(sum, f)
	return fmt.Sprintf("%x", sum.Sum(nil)), errors.Join(err, f.Close())
}

func hidden(path string) bool {
	return strings.HasPrefix("/"+path, "/.") || strings.Contains(path, "/.")
}

// Mark is the fingerprint of a whole folder, with the names in it. Hidden
// files don't count, because Finder and editors leave some behind.
func Mark(files fs.FS) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || hidden(path) {
			return err
		}
		data, err := fs.ReadFile(files, path)
		fmt.Fprintf(sum, "%s %x\n", path, sha256.Sum256(data))
		return err
	})
	return fmt.Sprintf("%x", sum.Sum(nil)), err
}
