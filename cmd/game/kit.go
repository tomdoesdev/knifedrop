package main

import (
	"bytes"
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
	dot  *ebiten.Image

	gallery
	puppets map[string]*look.Puppet
	images  map[*look.Puppet][]string
	bones   map[string]look.Place
	cards   album[string] // whole cards
	dice    bool          // you roll dice, so that's what every card costs
	key     []byte        // for looking one up, to use again
	bench   *ebiten.Image // where illustrations are masked
	sheet   *ebiten.Image // shared source for reduced card faces
	mirror  *ebiten.Image // where someone's drawn, for an effect that's on their own picture
	edged   album[engraving]
	plates  album[splitPlate]         // both halves of a broken picture, shared across actors
	spare   mesh                      // for whichever shape's being drawn
	outline outline                   // reused until the next shape
	guides  guides                    // the dotted lines behind enemy plans
	shaders map[string]*ebiten.Shader // for the effects in assets/look/moves

	title, small, words *text.GoTextFaceSource
	prints              recent[lettering, *printing]
	paragraphs          recent[paragraphKey, []string]
}

func newKit(files fs.FS) (*kit, error) {
	l, err := look.Load(files)
	if err != nil {
		return nil, err
	}
	k := &kit{
		look: l, halo: newHalo(), dot: newDot(), gallery: newGallery(files),
		puppets: map[string]*look.Puppet{}, images: map[*look.Puppet][]string{}, bones: map[string]look.Place{},
		cards: newAlbum[string](mostCards), edged: newAlbum[engraving](mostCarved),
		plates: newAlbum[splitPlate](4),
	}
	if k.shaders, err = readShaders(files, l.Shaders()); err != nil {
		return nil, err
	}
	for name, into := range map[string]**text.GoTextFaceSource{"title": &k.title, "small": &k.small, "words": &k.words} {
		if *into, err = readFont(files, "fonts/"+name+".ttf"); err != nil {
			return nil, err
		}
	}
	k.warmCards()
	return k, nil
}

func readFont(files fs.FS, name string) (*text.GoTextFaceSource, error) {
	b, err := fs.ReadFile(files, name)
	if err != nil {
		return nil, err
	}
	return text.NewGoTextFaceSource(bytes.NewReader(b))
}

// picture is one from assets/look, or nothing if nobody's drawn it.
func (k *kit) picture(name string) *ebiten.Image { return k.find(name) }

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
