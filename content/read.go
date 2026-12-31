// Package content compiles the required Core pack. Only the engine sees definitions
// and hook bytecode. A client receives presentation data for the current decision.
package content

import (
	"crypto/sha256"
	"fmt"
	"io/fs"

	"knifedrop/internal/luafile"
)

// Load validates before publishing the pack. Its fingerprint prevents silently
// changing the meaning of a saved command when a designer edits the source.
func Load(files fs.FS) (*Pack, error) {
	data, err := fs.ReadFile(files, "core.lua")
	if err != nil {
		return nil, fmt.Errorf("load Core: %w", err)
	}
	return Decode(data)
}

// Decode checks in-memory drafts with exactly the same restrictions as disk.
func Decode(data []byte) (*Pack, error) {
	var p Pack
	if err := luafile.Decode("core.lua", data, &p); err != nil {
		return nil, err
	}
	p.revision = fmt.Sprintf("%x", sha256.Sum256(data))
	return &p, p.validate()
}

// Call evaluates a named, capture-free function with one value. It may
// propose an operation. Go still chooses the receiver and validates the result.
func (p *Pack) Call(name string, amount int) (Request, error) {
	script, ok := p.Scripts[name]
	if !ok {
		return Request{}, fmt.Errorf("unknown hook %s", name)
	}
	var req Request
	if err := script.Call(amount, &req); err != nil {
		return Request{}, err
	}
	if err := p.checkRequest(req); err != nil {
		return Request{}, fmt.Errorf("invalid operation from %s: %v", name, req)
	}
	return req, nil
}
