package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"knifedrop/internal/check"
)

// A second picture with the same name leaves the first alone, and nothing else
// stays in the folder.
func TestPicturesAreNeverReplaced(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "try")
	for i, want := range []string{"hit.png", "hit-2.png", "hit-3.png"} {
		path, err := keepImage(dir, "hit", image.NewRGBA(image.Rect(0, 0, i+1, 1)))
		check.ErrorIf(t, err != nil || path != filepath.Join(dir, want), "%s, %v", path, err)
		f, err := os.Open(path)
		check.NoError(t, err)
		c, _, err := image.DecodeConfig(f)
		check.ErrorIf(t, err != nil || c.Width != i+1, "%s is %d wide, %v", want, c.Width, err)
		check.NoError(t, f.Close())
	}
	all, err := os.ReadDir(dir)
	check.ErrorIf(t, err != nil || len(all) != 3, "%v, %v", all, err)
}
