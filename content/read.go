// Package content compiles the required Core pack. Only the engine sees definitions
// and hook bytecode. A client receives presentation data for the current decision.
package content

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"

	"knifedrop/internal/luafile"
)

// The file that every pack has. Its files field lists any others.
const index = "core.lua"

// ErrSplit means that there's more to a pack than the text that was read.
var ErrSplit = errors.New("this pack is in several files, and only core.lua was read")

// Load validates before publishing the pack. Its fingerprint prevents silently
// changing the meaning of a saved command when a designer edits the source.
func Load(files fs.FS) (*Pack, error) {
	all, err := gather(files)
	if err != nil {
		return nil, fmt.Errorf("load Core: %w", err)
	}
	return join(all)
}

// Decode checks in-memory drafts with exactly the same restrictions as disk.
// A draft is a whole pack in one file.
func Decode(data []byte) (*Pack, error) {
	p, err := join([]luafile.File{{Name: index, Data: data}})
	if p != nil && len(p.Files) > 0 {
		return nil, ErrSplit
	}
	return p, err
}

// Gather reads the index and then each file that it lists.
func gather(files fs.FS) ([]luafile.File, error) {
	data, err := fs.ReadFile(files, index)
	if err != nil {
		return nil, err
	}
	all, seen := []luafile.File{{Name: index, Data: data}}, map[string]bool{index: true}
	var p Pack
	if _, err := luafile.Join(all, &p); err != nil {
		return nil, err
	}
	var wrong []error
	for _, name := range p.Files {
		data, err := fs.ReadFile(files, name)
		if seen[name] {
			err = fmt.Errorf("%s is in the list twice", name)
		}
		if err != nil {
			wrong = append(wrong, fmt.Errorf("%s: files: %w", index, err))
		}
		seen[name] = true
		all = append(all, luafile.File{Name: name, Data: data})
	}
	return all, errors.Join(wrong...)
}

func join(files []luafile.File) (*Pack, error) {
	p := Pack{Rules: usual}
	var err error
	if p.from, err = luafile.Join(files, &p); err != nil {
		return nil, err
	}
	sum := sha256.New()
	for _, f := range files {
		fmt.Fprintf(sum, "%s %d\n%s", f.Name, len(f.Data), f.Data)
	}
	p.revision = fmt.Sprintf("%x", sum.Sum(nil))
	return &p, p.validate()
}

// Call evaluates a named, capture-free function with one value and what it
// can see. It may propose an operation. Go still chooses the receiver and
// validates the result.
func (p *Pack) Call(name string, amount int, see Sight) (Request, error) {
	script, ok := p.Scripts[name]
	if !ok {
		return Request{}, fmt.Errorf("unknown hook %s", name)
	}
	var req Request
	if err := script.Call(&req, amount, see.lua(p)); err != nil {
		return Request{}, err
	}
	if req == (Request{}) {
		return req, nil // an empty table does nothing
	}
	if err := p.checkRequest(req); err != nil {
		return Request{}, fmt.Errorf("%s: %w", name, err)
	}
	return req, nil
}
