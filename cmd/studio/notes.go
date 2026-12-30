package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"knifedrop/internal/checkpoint"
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

// Each window normally follows the shared project file. A stale writer
// branches onto its own recovery file instead of replacing a newer draft.
type recovery struct {
	Revision string           `json:"revision"`
	Copy     string           `json:"copy"`
	Work     json.RawMessage  `json:"work,omitempty"`
	Copies   []recoveryChoice `json:"copies,omitempty"`
}

var copyName = regexp.MustCompile("^[a-z2-7]{26}$")

func (s *server) recoveryFile(copyID string) (string, error) {
	if s.builder.Load() == nil {
		return "", errors.New("open a project first")
	}
	name := s.workFile()
	if copyID == "" || copyID == "shared" {
		return name, nil
	}
	if !copyName.MatchString(copyID) {
		return "", errors.New("invalid recovery copy")
	}
	return name + "." + copyID + ".json", nil
}

func readWork(name string) (recovery, error) {
	data, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return recovery{Work: json.RawMessage("null")}, nil
	}
	if err != nil {
		return recovery{}, err
	}
	if !validWork(data) {
		return recovery{}, fmt.Errorf("invalid recovery data in %s", name)
	}
	return recovery{Revision: checkpoint.Revision(data), Work: data}, nil
}

func validWork(data []byte) bool {
	var fields map[string]json.RawMessage
	return json.Unmarshal(data, &fields) == nil && fields != nil
}

// Writing without a revision is creation only. A returned copy ID is
// recorded in this window's URL, so a reload finds its own working set.
func (s *server) storeWork(r recovery, fork bool) (recovery, error) {
	name, err := s.recoveryFile(r.Copy)
	if err != nil {
		return recovery{}, err
	}
	if !validWork(r.Work) {
		return recovery{}, errors.New("there's nothing to keep")
	}
	err = checkpoint.Update(name, &r.Revision, r.Work)
	if fork && errors.Is(err, checkpoint.ErrChanged) {
		r.Copy = strings.ToLower(rand.Text())
		r.Revision = ""
		return s.storeWork(r, false)
	}
	return recovery{Revision: checkpoint.Revision(r.Work), Copy: r.Copy}, err
}

type recoveryChoice struct {
	ID       string `json:"id"`
	Modified int64  `json:"modified"`
}

// Native windows don't necessarily retain the URL fragment across app
// launches. List this project's copies by timestamp without loading all
// their drafts (which can include unsaved images).
func recoveryCopies(base string) []recoveryChoice {
	entries, err := os.ReadDir(filepath.Dir(base))
	if err != nil {
		return nil
	}
	prefix := filepath.Base(base) + "."
	var copies []recoveryChoice
	for _, entry := range entries {
		id, ok := strings.CutPrefix(entry.Name(), prefix)
		id, jsonFile := strings.CutSuffix(id, ".json")
		if !ok || !jsonFile || !copyName.MatchString(id) {
			continue
		}
		if info, err := entry.Info(); err == nil {
			copies = append(copies, recoveryChoice{id, info.ModTime().UnixMilli()})
		}
	}
	return copies
}
