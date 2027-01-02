package play

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
)

// Language is the version of the lines themselves. Change it when an old line
// would mean something else.
const language = 1

// A Header is the first line of a file. It says what the file is for, and how
// the run starts.
type Header struct {
	Language int    `json:"kdh"`
	Kind     string `json:"kind"`
	Setup
	LuaFile string `json:"luafile,omitzero"` // a test can share its scene with others
	Rules   int    `json:"rules,omitzero"`   // what a log was made with
	Content string `json:"content,omitzero"`
	Start   string `json:"start,omitzero"`
}

func header(text []byte) (Header, []byte, error) {
	first, rest, _ := bytes.Cut(text, []byte("\n"))
	var h Header
	if err := json.Unmarshal(first, &h, json.RejectUnknownMembers(true)); err != nil {
		return h, nil, fmt.Errorf("line 1 has to say what this file is: %w", err)
	}
	if h.Language != language {
		return h, nil, fmt.Errorf("line 1 needs \"kdh\":%d, the version of this language", language)
	}
	return h, rest, nil
}

// Test plays a test file, and says how many things it checked. It has to name
// everything that it relies on, and it only uses the test content.
func Test(files fs.FS, name string, text []byte) (int, error) {
	h, rest, err := header(text)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	t, err := h.start(files)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	// Keep the first line's place, so that mistakes name the right line.
	err = Lines(name, append([]byte("\n"), rest...), func(l []byte) error { _, err := t.Do(l, nil); return err })
	if err == nil && t.checks == 0 {
		err = fmt.Errorf("%s: this test checks nothing", name)
	}
	return t.checks, err
}

func (h *Header) scene(files fs.FS) error {
	if h.LuaFile == "" {
		return nil
	}
	if h.Lua != "" {
		return errors.New("use lua or luafile, not both")
	}
	text, err := fs.ReadFile(files, h.LuaFile)
	h.Lua = string(text)
	return err
}

func (h Header) start(files fs.FS) (*Table, error) {
	if h.Kind != "test" {
		return nil, fmt.Errorf("this is a %q, not a \"test\". To see a log again, use -replay", h.Kind)
	}
	if h.Rules != 0 || h.Content+h.Start != "" {
		return nil, errors.New("only a log has rules, content and start")
	}
	if h.Pack != "test" || h.Class == "" || h.Chapter == "" {
		return nil, errors.New(`a test needs "pack":"test", a class and a chapter, because the game’s own content changes`)
	}
	if err := h.scene(files); err != nil {
		return nil, err
	}
	t, err := h.Open(files)
	if t != nil {
		t.test = true
	}
	return t, err
}
