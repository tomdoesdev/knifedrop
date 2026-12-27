package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// notesFolder is where the builder remembers things between times you open it. It's outside the
// project, so none of it ends up in Git.
func notesFolder() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(config, "Knifedrop Card Builder")
	return folder, os.MkdirAll(folder, 0o755)
}

func (s *server) lastProject() string { return filepath.Join(s.notes, "project.txt") }

// findProject tries the folder you started it from, and then the last one you used. An app that
// you open from Finder doesn't start in the project.
func (s *server) findProject() {
	here, _ := os.Getwd()
	last, _ := os.ReadFile(s.lastProject())
	for _, home := range []string{here, string(last)} {
		if s.useProject(home) == nil {
			return
		}
	}
}

func (s *server) useProject(home string) error {
	folder := filepath.Join(home, filepath.FromSlash(contentFolder))
	if info, err := os.Stat(folder); home == "" || err != nil || !info.IsDir() {
		return fmt.Errorf("that isn't the Knifedrop folder, because it doesn't have %s in it", contentFolder)
	}
	s.builder.Store(&builder{folder: folder, home: home})
	return replace(s.lastProject(), home)
}

// chooseProject has no error if you change your mind.
func (s *server) chooseProject() answer {
	if s.choose == nil {
		return answer{Error: "start the card builder from your Knifedrop folder"}
	}
	home, err := s.choose()
	if err == nil && home != "" {
		err = s.useProject(home)
	}
	if err != nil {
		return answer{Lost: true, Error: err.Error()}
	}
	return answer{Lost: home == ""}
}

// workFile is where your unsaved work is. Each project has its own.
func (s *server) workFile() string {
	project := sha256.Sum256([]byte(s.builder.Load().home))
	return filepath.Join(s.notes, fmt.Sprintf("unsaved-%x.json", project[:8]))
}

func (s *server) work() []byte {
	if s.builder.Load() == nil {
		return []byte("null")
	}
	work, err := os.ReadFile(s.workFile())
	if err != nil || !json.Valid(work) {
		return []byte("null")
	}
	return work
}

func (s *server) setWork(work []byte) error {
	if s.builder.Load() == nil || !json.Valid(work) {
		return errors.New("there's nothing to keep")
	}
	return replace(s.workFile(), string(work))
}
