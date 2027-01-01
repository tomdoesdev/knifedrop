package main

import (
	"bytes"
	"io/fs"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"knifedrop/cmd/game/internal/dialog"
	"knifedrop/engine"
	"knifedrop/look"
)

// kit is everything there is to draw with.
type kit struct {
	dialogues     map[string]dialog.Sheet
	look          *look.Look
	burn, fireRim *ebiten.Shader
	halo          *ebiten.Image
	dot           *ebiten.Image

	gallery
	badges  map[string]badge // by mark
	puppets map[string]*look.Puppet
	bones   map[string]look.Place
	images  map[*look.Puppet][]string
	spare   mesh    // for whichever shape's being drawn
	outline outline // reused until the next shape
	guides  guides  // the dotted lines behind enemy plans

	title, small, words *text.GoTextFaceSource
	prints              recent[lettering, *printing]
	paragraphs          recent[paragraphKey, []string]
}

func newKit(files fs.FS) (*kit, error) {
	l, err := look.Load(files)
	if err != nil {
		return nil, err
	}
	burn, err := readShader(files, "burn_card")
	if err != nil {
		return nil, err
	}
	fireRim, err := readShader(files, "room_fire")
	if err != nil {
		return nil, err
	}
	k := &kit{burn: burn, fireRim: fireRim,
		look: l, halo: newHalo(), dot: newDot(), gallery: newGallery(files),
		puppets: map[string]*look.Puppet{}, images: map[*look.Puppet][]string{}, bones: map[string]look.Place{},
	}
	if err := k.readLua(files); err != nil {
		return nil, err
	}
	return k, k.readFonts(files)
}

func (k *kit) readLua(files fs.FS) (err error) {
	if k.dialogues, err = dialog.Load(files); err != nil {
		return err
	}
	k.badges, err = loadBadges(files)
	return err
}

func (k *kit) readFonts(files fs.FS) (err error) {
	for name, into := range map[string]**text.GoTextFaceSource{"title": &k.title, "small": &k.small, "words": &k.words} {
		if *into, err = readFont(files, "fonts/"+name+".ttf"); err != nil {
			return err
		}
	}
	return nil
}

// Read combat art in the background while the player is choosing a pile.
func (k *kit) prepareTable(v engine.View) {
	// Forget earlier prefetch requests. Visible art remains protected by
	// its last-used frame and the gallery can evict older scenes as needed.
	clear(k.wanted)
	k.prepare("halls/"+v.Hall, "doors/"+v.Hall, "symbols/death")
	k.prepare(k.partNames(k.puppet(v.Art))...)
	if v.Combat != nil {
		for _, e := range v.Combat.Foes {
			k.prepare(k.partNames(k.puppet(e.Art))...)
		}
	}
	for _, r := range v.Stacks {
		for _, id := range r.Team {
			k.prepare(k.partNames(k.puppet(id))...)
		}
	}
	k.prepareItems(v.Belt, v.Gear)
	for _, card := range v.Deck {
		k.prepare("cards/" + card.Art)
	}
}

// Load authored item icons with the table. Repeated copies share an image.
func (k *kit) prepareItems(items []engine.Tool, gear []engine.Item) {
	for _, item := range gear {
		k.prepare("items/" + item.Art)
	}
	for _, item := range items {
		if item.ID != 0 {
			k.prepare("stacks/gear/" + item.Art)
		}
	}
}

// Release prefetch requests on leaving a run. The gallery owns the
// source textures, including art shared by hand and deck views.
func (k *kit) finishRun() {
	clear(k.wanted)
}

// Compile the card effects once with the other shared graphics resources.
func readShader(files fs.FS, name string) (*ebiten.Shader, error) {
	source, err := fs.ReadFile(files, "shaders/"+name+".kage")
	if err != nil {
		return nil, err
	}
	return ebiten.NewShader(source)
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

func (k *kit) partNames(who *look.Puppet) []string {
	if names, ok := k.images[who]; ok {
		return names
	}
	names := make([]string, len(who.Parts))
	for i, part := range who.Parts {
		names[i] = partOf(who, part)
	}
	k.images[who] = names
	return names
}

func partOf(who *look.Puppet, part look.Part) string {
	return "people/" + who.ID + "/" + strings.TrimSuffix(part.File, ".png")
}
