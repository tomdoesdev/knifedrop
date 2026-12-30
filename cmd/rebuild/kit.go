package main

import (
	"bytes"
	"io/fs"
	"log"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"knifedrop/engine"
	"knifedrop/look"
)

// kit is everything there is to draw with.
type kit struct {
	look          *look.Look
	illustrations map[[2]string]*ebiten.Image
	burn          *ebiten.Shader
	halo          *ebiten.Image
	dot           *ebiten.Image

	gallery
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
	paper, err := fs.ReadFile(files, "shaders/burn_card.kage")
	if err != nil {
		return nil, err
	}
	burn, err := ebiten.NewShader(paper)
	if err != nil {
		return nil, err
	}
	k := &kit{
		burn:          burn,
		illustrations: make(map[[2]string]*ebiten.Image),
		look:          l, halo: newHalo(), dot: newDot(), gallery: newGallery(files),
		puppets: map[string]*look.Puppet{}, images: map[*look.Puppet][]string{}, bones: map[string]look.Place{},
	}
	for name, into := range map[string]**text.GoTextFaceSource{"title": &k.title, "small": &k.small, "words": &k.words} {
		if *into, err = readFont(files, "fonts/"+name+".ttf"); err != nil {
			return nil, err
		}
	}
	return k, nil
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
	for _, card := range v.Deck {
		style := pick(card.Damage > 0, "attack", "defend")
		k.prepare("cards/"+card.Art, "frames/"+style, "frames/"+style+"-window", "frames/"+style+"-shadow")
	}
}

// Card masks have their own GPU images outside the source texture cache.
// Release them at the end of a run so new classes do not accumulate atlases.
func (k *kit) finishRun() {
	clear(k.wanted)
	for _, img := range k.illustrations {
		img.Deallocate()
	}
	clear(k.illustrations)
}

// Cut each illustration to the actual window in its frame once. The card
// face and the large inspection view then use the same clean corners.
func (k *kit) art(style, name string) *ebiten.Image {
	key := [2]string{style, name}
	if img := k.illustrations[key]; img != nil {
		return img
	}
	img := ebiten.NewImage(440, 624)
	p := pen{on: img, kit: k, alpha: 1}.sized(2)
	p.picture(k.picture("cards/"+name), 7, 7, 206, 142)
	p.pasted(k.picture("frames/"+style+"-window"), 0, 0, 220, 312, white, ebiten.BlendDestinationIn)
	k.illustrations[key] = img
	return img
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
