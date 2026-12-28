package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
	"knifedrop/internal/picture"
)

// A package has to work with the source tree absent. The revision must
// include animation edits, even when the pixels stay exactly the same.
func TestPrepare(t *testing.T) {
	var buf bytes.Buffer
	check.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 16, 16))))
	src := fstest.MapFS{
		"rig/arm.png":    {Data: buf.Bytes()},
		"rig/play.lua":   {Data: []byte("return 1")},
		".draft/bad.png": {},
	}
	stage := func() string {
		t.Helper()
		dst := filepath.Join(t.TempDir(), "look")
		check.NoError(t, prepare(src, dst))
		files := os.DirFS(dst)
		pic, err := picture.Read(files, "rig/arm")
		check.NoError(t, err)
		check.FatalIf(t, len(pic.Sizes) != 2, "got %d sizes", len(pic.Sizes))
		_, err = fs.Stat(files, "rig/arm.png")
		check.FatalIf(t, !errors.Is(err, fs.ErrNotExist), "source PNG shipped")
		code, err := fs.ReadFile(files, "rig/play.lua")
		check.NoError(t, err)
		check.FatalIf(t, !bytes.Equal(code, src["rig/play.lua"].Data), "animation changed")
		hash, err := fs.ReadFile(files, "revision.txt")
		check.NoError(t, err)
		check.FatalIf(t, !errors.Is(prepare(src, dst), fs.ErrExist), "overwrote an existing build")
		return string(hash)
	}
	first := stage()
	check.FatalIf(t, first == "" || stage() != first, "inconsistent revision")
	src["rig/play.lua"].Data = []byte("return 2")
	check.FatalIf(t, stage() == first, "revision missed an animation change")
}
