// Package design opens isolated engine scenes for KDH and graphical tests.
package design

import (
	"errors"
	"io/fs"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine"
	"knifedrop/engine/internal/run"
	"knifedrop/internal/luafile"
)

// Open starts a run, or a scene if there's any Lua. The Lua is a table, with
// or without the word return. A start without a class or chapter gets the first.
// It also gives the steps of a fight that the scene begins with.
func Open(files fs.FS, start engine.Start, lua string) (*engine.Run, []engine.Step, error) {
	p, err := core.Load(files)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(lua) == "" {
		r, err := run.Fresh(p, start)
		return r, nil, err
	}
	var s run.Scene
	if err := luafile.Decode("scene", []byte(returning(lua)), &s); err != nil {
		return nil, nil, err
	}
	r, steps, err := run.Stage(p, start, s)
	if fault, ok := errors.AsType[*run.Fault](err); ok {
		err = fault.Unwrap() // whoever wrote the scene has to see this
	}
	return r, steps, err
}

// Returning adds the word return to a bare table, after any comments. It stays
// on the same line, so a mistake still has the right line number.
func returning(lua string) string {
	lines := strings.Split(lua, "\n")
	for i, l := range lines {
		text := strings.TrimSpace(l)
		if strings.HasPrefix(text, "{") {
			lines[i] = "return " + text
		}
		if text != "" && (!strings.HasPrefix(text, "--") || strings.HasPrefix(text, "--[")) {
			break
		}
	}
	return strings.Join(lines, "\n")
}
