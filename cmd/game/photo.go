package main

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// KeepPicture never replaces an older one. A second after-hit becomes
// after-hit-2.
func keepPicture(folder, name string, screen *ebiten.Image) (string, error) {
	img := image.NewRGBA(image.Rectangle{Max: screen.Bounds().Size()})
	screen.ReadPixels(img.Pix)
	return keepImage(folder, name, img)
}

func keepImage(folder, name string, img image.Image) (string, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", err
	}
	tmp, err := encoded(folder, img)
	if err != nil {
		return "", err
	}
	path, err := publish(tmp, filepath.Join(folder, name))
	return path, errors.Join(err, os.Remove(tmp))
}

// Encoded is the whole picture, under a name that nobody looks for.
func encoded(folder string, img image.Image) (string, error) {
	f, err := os.CreateTemp(folder, ".picture-*")
	if err != nil {
		return "", err
	}
	if err := errors.Join(png.Encode(f, img), f.Close()); err != nil {
		return "", errors.Join(err, os.Remove(f.Name()))
	}
	return f.Name(), nil
}

// Publish gives the file its name all at once. Linking fails if the name is
// taken, even if that happened a moment ago.
func publish(tmp, path string) (string, error) {
	name := path + ".png"
	err := os.Link(tmp, name)
	for n := 2; errors.Is(err, fs.ErrExist); n++ {
		name = fmt.Sprintf("%s-%d.png", path, n)
		err = os.Link(tmp, name)
	}
	return name, err
}
