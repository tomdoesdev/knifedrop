// Command prepare builds the presentation directory in a fresh staging
// area. The editor and development client continue to use source artwork.
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"knifedrop/internal/picture"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: prepare <new look directory>")
	}
	if err := prepare(os.DirFS("assets/look"), os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

// Hash the actual staged files in sorted order, including animation Lua
// and shaders. The revision helps compare captures across art builds.
func prepare(src fs.FS, dst string) error {
	h := sha256.New()
	err := fs.WalkDir(src, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		file := filepath.Join(dst, filepath.FromSlash(name))
		if entry.IsDir() || strings.HasPrefix(path.Base(name), ".") {
			return folder(entry, file)
		}
		fmt.Fprintf(h, "%q\n", name)
		return write(src, name, file, h)
	})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dst, "revision.txt"), fmt.Appendf(nil, "%x", h.Sum(nil)[:6]), 0o644)
}

// Skip hidden project files and their subtrees in the release build.
func folder(entry fs.DirEntry, file string) error {
	if !entry.IsDir() {
		return nil
	}
	if entry.Name() != "." && strings.HasPrefix(entry.Name(), ".") {
		return fs.SkipDir
	}
	return os.Mkdir(file, 0o755)
}

func write(src fs.FS, name, dst string, h io.Writer) error {
	png := path.Ext(name) == ".png"
	if png {
		dst = strings.TrimSuffix(dst, ".png") + ".rgba"
	}
	file, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	out := io.MultiWriter(file, h)
	if png {
		err = picture.Pack(out, src, name)
	} else {
		var b []byte
		b, err = fs.ReadFile(src, name)
		if err == nil {
			_, err = out.Write(b)
		}
	}
	return errors.Join(err, file.Close())
}
