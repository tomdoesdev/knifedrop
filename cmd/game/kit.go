package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/png" // what the pictures are
	"io/fs"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"knifedrop/look"
)

// kit is everything there is to draw with.
type kit struct {
	look *look.Look
	halo *ebiten.Image

	pictures map[string]*ebiten.Image // by file, or nothing if there isn't one
	puppets  map[string]*look.Puppet
	cards    map[string]*ebiten.Image // whole cards, by what's on them
	bench    *ebiten.Image            // where cards are put together

	title, small, words *text.GoTextFaceSource
}

func newKit(files fs.FS) (*kit, error) {
	l, err := look.Load(files)
	if err != nil {
		return nil, err
	}
	k := &kit{look: l, halo: newHalo(), pictures: map[string]*ebiten.Image{}, puppets: map[string]*look.Puppet{}, cards: map[string]*ebiten.Image{}}
	for name, into := range map[string]**text.GoTextFaceSource{"title": &k.title, "small": &k.small, "words": &k.words} {
		if *into, err = readFont(files, "fonts/"+name+".ttf"); err != nil {
			return nil, err
		}
	}
	return k, nil
}

func readFont(files fs.FS, name string) (*text.GoTextFaceSource, error) {
	b, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	return text.NewGoTextFaceSource(bytes.NewReader(b))
}

// picture is one from assets/look, or nothing if nobody's drawn it. The game works either way.
func (k *kit) picture(name string) *ebiten.Image {
	if img, ok := k.pictures[name]; ok {
		return img
	}
	img, err := readPicture(k.look.Files, name+".png")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Print(err)
	}
	k.pictures[name] = img
	return img
}

func readPicture(files fs.FS, name string) (*ebiten.Image, error) {
	b, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return ebiten.NewImageFromImage(img), nil
}

// puppet is someone, or a skeleton if nobody's drawn them.
func (k *kit) puppet(id string) *look.Puppet {
	if p, ok := k.puppets[id]; ok {
		return p
	}
	p, err := k.look.Puppet(id)
	if err != nil {
		log.Print(err)
		p = &look.Puppet{ID: id, Moves: k.look.Foe, Bones: map[string]look.Bone{}}
		if id != "skeleton" {
			p = k.puppet("skeleton")
		}
	}
	k.puppets[id] = p
	return p
}
