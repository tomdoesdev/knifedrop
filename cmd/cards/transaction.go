package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// luaEdit snapshots a single workspace. Files are replaced, never modified
// in place, so the original bytes remain available for rollback.
type luaEdit struct {
	dir, scope, revision string
	before, files        fstest.MapFS
}

// beginLua reads just the relevant subtree, keeping paths relative to dir
// so the game and the builder can read drafts through their usual loaders.
func beginLua(dir, scope string) (e luaEdit, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return e, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	e.dir, e.scope = dir, scope
	e.before, e.revision, err = snapshotLua(root, scope)
	e.files = maps.Clone(e.before)
	return e, err
}

// Snapshot every Lua file so validation, the diff and the write all refer to
// the same bytes. An in-memory file system also supports brand new files.
func snapshotLua(root *os.Root, scope string) (fstest.MapFS, string, error) {
	files := fstest.MapFS{}
	hash := sha256.New()
	err := fs.WalkDir(root.FS(), scope, func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || path.Ext(name) != ".lua" {
			return err
		}
		if e.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("cannot edit through the link %s", name)
		}
		b, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		files[name] = &fstest.MapFile{Data: b}
		fmt.Fprintf(hash, "%s %d\n", name, len(b))
		hash.Write(b)
		return nil
	})
	return files, fmt.Sprintf("%x", hash.Sum(nil)), err
}

// Open serves the staged subtree, while allowing look.Load to read the
// accompanying puppet and palette JSON from their usual locations.
func (e luaEdit) Open(name string) (fs.File, error) {
	if e.scope == "." || name == e.scope || strings.HasPrefix(name, e.scope+"/") {
		return e.files.Open(name)
	}
	return os.DirFS(e.dir).Open(name)
}

// set replaces a whole file. Block-level changes shown to the designer
// are independent of the whole-file diff used to save and recover.
func (e luaEdit) set(name, text string) {
	e.files[name] = &fstest.MapFile{Data: []byte(text)}
}

func (e luaEdit) diff() []rewritten {
	var changes []rewritten
	for _, name := range slices.Sorted(maps.Keys(e.files)) {
		if e.files[name] == e.before[name] {
			continue
		}
		var before string
		if e.before[name] != nil {
			before = string(e.before[name].Data)
		}
		if after := string(e.files[name].Data); after != before {
			changes = append(changes, rewritten{name, before, after})
		}
	}
	return changes
}

// commit rechecks the entire workspace after validation. The server holds
// its project lock until all writes or any necessary rollback have finished.
func (b *builder) commit(e luaEdit) (err error) {
	root, err := os.OpenRoot(e.dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	_, now, err := snapshotLua(root, e.scope)
	if err != nil {
		return err
	}
	if now != e.revision {
		return errMoved
	}
	changes := e.diff()
	for i, c := range changes {
		if err := writeLua(root, c.File, c.Lua); err != nil {
			return errors.Join(err, e.rollback(root, changes[:i]))
		}
	}
	b.played.Clear()
	return nil
}

// Unwind successful renames in reverse order, including newly created files.
func (e luaEdit) rollback(root *os.Root, changes []rewritten) error {
	var err error
	for _, c := range slices.Backward(changes) {
		if e.before[c.File] == nil {
			err = errors.Join(err, root.Remove(c.File))
		} else {
			err = errors.Join(err, writeLua(root, c.File, c.Was))
		}
	}
	return err
}

// Reserve the temporary file exclusively so a concurrent editor's work survives.
func writeLua(root *os.Root, name, text string) error {
	tmp := name + ".new"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errors.Join(err, root.Remove(tmp))
	}
	return nil
}
