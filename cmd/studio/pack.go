package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"knifedrop/content"
	"knifedrop/engine/design"
	"knifedrop/internal/checkpoint"
)

// packFile is everything in the game, in one Lua file.
const packFile = "assets/core/core.lua"

type edit struct {
	Source, Revision, Action string
	Trial                    design.Query
}

type document struct {
	Source, Revision, Problem string
	Fields                    content.Field
	Pack                      *content.Pack
	Hooks                     []content.Hook
	Actions                   []content.Action
	Reaches                   []content.Reach
	Choices                   map[string][]content.Choice
	Deals                     []design.Candidate
	Result                    *design.Result
	Scores                    []cardEstimate
}

// project is your Knifedrop folder.
type project struct{ home string }

func (p project) pack() string { return filepath.Join(p.home, filepath.FromSlash(packFile)) }

// read gives the whole pack, and refuses one that's in several files. It looks for the other files
// too, because a mistake in core.lua can hide its list of them.
func (p project) read() ([]byte, error) {
	data, err := os.ReadFile(p.pack())
	if err != nil {
		return nil, err
	}
	if _, err := content.Decode(data); errors.Is(err, content.ErrSplit) {
		return nil, errManyFiles
	}
	folder := filepath.Dir(p.pack())
	return data, fs.WalkDir(os.DirFS(folder), ".", func(name string, _ fs.DirEntry, err error) error {
		if err == nil && filepath.Ext(name) == ".lua" && name != filepath.Base(packFile) {
			return errManyFiles
		}
		return err
	})
}

// Requests have a fixed target. Editors cannot supply a filename, and
// the expected revision belongs to the exact bytes read when opening.
func (s *server) pack(w http.ResponseWriter, r *http.Request) {
	req := edit{Action: "open"}
	if r.Method == http.MethodPost {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	s.busy.Lock()
	defer s.busy.Unlock()
	if s.project.home == "" {
		http.Error(w, "Choose your Knifedrop folder first", http.StatusBadRequest)
		return
	}
	doc, err := s.project.answer(req)
	if err != nil {
		doc.Problem = err.Error()
	}
	reply(w, doc)
}

func (p project) answer(req edit) (document, error) {
	doc := document{Source: req.Source, Revision: req.Revision, Fields: content.Schema(), Hooks: content.Hooks(), Actions: content.Actions(), Reaches: content.Reaches(), Choices: content.Choices()}
	if req.Action == "save" && req.Revision == "" {
		return doc, errors.New("open the pack before saving")
	}
	if req.Action == "open" {
		data, err := p.read()
		if err != nil {
			return doc, err
		}
		doc.Source, doc.Revision = string(data), checkpoint.Revision(data)
	}
	pack, err := content.Decode([]byte(doc.Source))
	if err != nil {
		return doc, err
	}
	doc.Pack = pack
	switch req.Action {
	case "open", "validate":
		return doc, nil
	case "trial":
		return p.study(doc, req.Trial)
	case "save":
		err = doc.publish(p)
		return doc, err
	default:
		return doc, errors.New("unknown action")
	}
}

func (d *document) publish(p project) error {
	if _, err := p.read(); errors.Is(err, errManyFiles) {
		return err // someone split it while it was open here
	}
	data := []byte(d.Source)
	err := checkpoint.Update(p.pack(), &d.Revision, data)
	if errors.Is(err, checkpoint.ErrChanged) {
		return errMoved
	}
	if err != nil {
		return err
	}
	d.Revision = checkpoint.Revision(data)
	return nil
}

// errMoved stops the page writing over something it hasn't seen.
var errMoved = errors.New("the file has changed since you opened it. Copy anything you want to keep, then choose Reload file")

func (p project) study(doc document, q design.Query) (document, error) {
	var err error
	doc.Deals, err = design.Deals(doc.Pack, q)
	if err != nil {
		return doc, err
	}
	report, err := design.Trial(doc.Pack, q)
	doc.Result = &report
	prices, _ := readPrices(os.DirFS(p.home)) // without them, every estimate says it's partial
	for _, id := range slices.Sorted(maps.Keys(doc.Pack.Cards)) {
		doc.Scores = append(doc.Scores, estimate(doc.Pack, doc.Pack.Cards[id], prices))
	}
	return doc, err
}
