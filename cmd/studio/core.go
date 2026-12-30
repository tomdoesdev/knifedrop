package main

import (
	"encoding/json"
	"errors"
	"knifedrop/content"
	"knifedrop/engine/design"
	"knifedrop/internal/checkpoint"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

type coreEdit struct {
	Source, Revision, Action string
	Trial                    design.Query
}
type coreDocument struct {
	Source, Revision, Problem string
	Fields                    content.Field
	Pack                      *content.Pack
	Hooks                     []content.Hook
	Actions                   []content.Action
	Deals                     []design.Candidate
	Result                    *design.Result
	Scores                    []cardEstimate
}

// Requests have a fixed target. Editors cannot supply a filename, and
// the expected revision belongs to the exact bytes read when opening.
func (s *server) core(w http.ResponseWriter, r *http.Request) {
	b := s.builder.Load()
	if b == nil {
		http.Error(w, "Choose a project first", 400)
		return
	}
	var req coreEdit
	if r.Method == "POST" {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	} else {
		req.Action = "open"
	}
	s.project.Lock()
	defer s.project.Unlock()
	doc, err := b.core(req)
	if err != nil {
		doc.Problem = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(doc)
}
func (b *builder) core(req coreEdit) (coreDocument, error) {
	file := filepath.Join(b.home, "assets", "core", "core.lua")
	doc := coreDocument{Source: req.Source, Revision: req.Revision, Fields: content.Schema(), Hooks: content.Hooks(), Actions: content.Actions()}
	if req.Action == "save" && req.Revision == "" {
		return doc, errors.New("open the pack before saving")
	}
	if req.Action == "open" {
		data, err := os.ReadFile(file)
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
		return b.study(doc, req.Trial)
	case "save":
		err = doc.publish(file)
		return doc, err
	default:
		return doc, errors.New("unknown Core action")
	}
}
func (d *coreDocument) publish(path string) error {
	data := []byte(d.Source)
	if err := checkpoint.Update(path, &d.Revision, data); err != nil {
		return err
	}
	d.Revision = checkpoint.Revision(data)
	return nil
}
func (b *builder) study(doc coreDocument, q design.Query) (coreDocument, error) {
	var err error
	doc.Deals, err = design.Deals(doc.Pack, q)
	if err != nil {
		return doc, err
	}
	report, err := design.Trial(doc.Pack, q)
	doc.Result = &report
	prices, _ := everyPrice(os.DirFS(b.home))
	for _, id := range slices.Sorted(maps.Keys(doc.Pack.Cards)) {
		doc.Scores = append(doc.Scores, estimate(doc.Pack.Cards[id], prices["effects"]))
	}
	return doc, err
}

type cardEstimate struct {
	Name    string
	Points  float64
	Partial bool
}

// Use the designer's existing prices. Conditional effects are explicitly
// unpriced here. Real trial outcomes remain available even with no prices.
func estimate(c content.Card, prices []price) cardEstimate {
	result := cardEstimate{Name: c.Name}
	for k, n := range map[string]int{"damage": c.Damage, "block": c.Block, "delay": c.Delay} {
		if n == 0 {
			continue
		}
		at := slices.IndexFunc(prices, func(p price) bool { return p.Name == k })
		if at < 0 {
			result.Partial = true
			continue
		}
		result.Points += prices[at].Value * float64(n)
	}
	result.Partial = result.Partial || unpriced(c)
	return result
}
func unpriced(c content.Card) bool {
	return conditional(c) || c.Dispel || c.Interrupt || len(c.Reveal) > 0 || c.ExtraDice > 0 || c.Enchant != ""
}
func conditional(c content.Card) bool {
	return c.Mark != "" || c.RankBonus != 0 || len(c.Effects) > 0
}
