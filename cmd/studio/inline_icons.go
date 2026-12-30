package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"image/png"
	"io/fs"
	"os"
)

const maxIconSize = 512 * 1024

// Inspect dimensions before allocating pixels, then re-encode the image.
// Imported files carry no original filename, trailing bytes or metadata.
func (w *wordChange) prepareImage() error {
	if len(w.PNG) == 0 {
		return nil
	}
	if w.Remove || w.Draft.Value != "" || len(w.PNG) > maxIconSize {
		return errors.New("import one PNG of at most 512 KB for an icon")
	}
	info, err := png.DecodeConfig(bytes.NewReader(w.PNG))
	if err != nil || info.Width > 512 || info.Height > 512 {
		return errors.New("choose a PNG up to 512 × 512 pixels")
	}
	img, err := png.Decode(bytes.NewReader(w.PNG))
	if err != nil {
		return err
	}
	var data bytes.Buffer
	if err = png.Encode(&data, img); err != nil {
		return err
	}
	w.PNG = data.Bytes()
	w.Draft.Image = fmt.Sprintf("inline/%x", sha256.Sum256(w.PNG))
	return nil
}

// Content-addressed art is written before its Lua declaration. A retry
// after a conflicting save can safely reuse the exact same bytes.
func (b *builder) putIcon(id string, data []byte) (err error) {
	root, err := os.OpenRoot(b.home)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	for _, dir := range []string{"assets", pictures, pictures + "/inline"} {
		if err := ensureIconFolder(root, dir); err != nil {
			return err
		}
	}
	return storeIcon(root, pictures+"/"+id+".png", data)
}

func storeIcon(root *os.Root, file string, data []byte) error {
	if info, err := root.Lstat(file); err == nil {
		if !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
			return errMoved
		}
		existing, err := root.ReadFile(file)
		if err != nil || !bytes.Equal(existing, data) {
			return errMoved
		}
		return nil
	}
	return createLua(root, rewritten{File: file, Lua: string(data)})
}

func ensureIconFolder(root *os.Root, dir string) error {
	info, err := root.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) && dir == pictures+"/inline" {
		return root.Mkdir(dir, 0o755)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("expected a project folder at %s", dir)
	}
	return nil
}
