package play

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"knifedrop/engine"
	"knifedrop/engine/design"
)

// Packs are the content that can be played, by the folder it's in.
var packs = map[string]string{"core": "assets/core", "test": "testdata/core"}

// Setup is everything that decides how a run starts.
type Setup struct {
	Pack    string `json:"pack"`
	Seed    uint64 `json:"seed"`
	Class   string `json:"class"`
	Chapter string `json:"chapter"`
	Lua     string `json:"lua,omitzero"` // a scene to start from
}

// Open starts a run. Files is the project's own folder. It fills in what the
// setup leaves out, so that the same setup always means the same run.
func (s *Setup) Open(files fs.FS) (*Table, error) {
	dir, ok := packs[s.Pack]
	if !ok {
		return nil, fmt.Errorf("there’s no content called %q. Use one of: %s", s.Pack, strings.Join(slices.Sorted(maps.Keys(packs)), ", "))
	}
	sub, err := fs.Sub(files, dir)
	if err != nil {
		return nil, err
	}
	r, began, err := design.Open(sub, engine.Start{Seed: s.Seed, Class: s.Class, Chapter: s.Chapter}, s.Lua)
	if err != nil {
		return nil, err
	}
	start := r.Recording().Start
	s.Class, s.Chapter = start.Class, start.Chapter
	t := New(r)
	if len(began) > 0 {
		t.began = visible(r.View()).tell(began)
	}
	t.began = append(t.began, faulty(t.missed)...)
	return t, nil
}
