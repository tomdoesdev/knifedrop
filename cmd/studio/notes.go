package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// notesFolder is where Studio remembers your project between times you open it. It's outside the
// project, so it doesn't end up in Git.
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
// you open from Finder doesn't start in the project. If you did start in one that it can't open,
// it stops there, so that you don't edit another copy by mistake.
func (s *server) findProject() {
	here, _ := os.Getwd()
	last, _ := os.ReadFile(s.lastProject())
	for _, home := range []string{here, string(last)} {
		err := s.useProject(home)
		if err == nil {
			return
		}
		if errors.Is(err, errManyFiles) {
			s.problem = err.Error()
			return
		}
	}
}

var errManyFiles = errors.New("the game’s Lua is in several files, and Studio can only open one for now. You can edit the files in assets/core in your own editor")

func (s *server) useProject(home string) error {
	p := project{home}
	_, err := p.read()
	if errors.Is(err, errManyFiles) {
		return err
	}
	if home == "" || err != nil {
		return fmt.Errorf("that isn't the Knifedrop folder, because it doesn't have %s in it", packFile)
	}
	s.busy.Lock()
	defer s.busy.Unlock()
	s.project = p
	return os.WriteFile(s.lastProject(), []byte(home), 0o644)
}

// projectState is what the page needs to know before it opens anything.
type projectState struct {
	Lost      bool   // it doesn't know where your folder is
	CanChoose bool   // it can ask you for one
	Old       bool   // the project's code is newer than this app
	Problem   string // why it can't use your folder
}

func (s *server) state() projectState {
	s.busy.Lock()
	defer s.busy.Unlock()
	now := projectState{Lost: s.project.home == "", CanChoose: s.choose != nil}
	if now.Lost {
		now.Problem = s.problem
	}
	now.Old = !now.Lost && isOld(os.DirFS(s.project.home))
	return now
}

func (s *server) showProject(w http.ResponseWriter, _ *http.Request) { reply(w, s.state()) }

// chooseProject has no problem if you change your mind.
func (s *server) chooseProject(w http.ResponseWriter, _ *http.Request) {
	problem := s.askForProject()
	now := s.state()
	if problem != nil {
		now.Problem = problem.Error()
	}
	reply(w, now)
}

func (s *server) askForProject() error {
	if s.choose == nil {
		return fmt.Errorf("start Studio from your Knifedrop folder")
	}
	home, err := s.choose()
	if err != nil || home == "" {
		return err
	}
	return s.useProject(home)
}
