package main

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"strings"

	"knifedrop/engine"
	"knifedrop/internal/luafile"
	"knifedrop/internal/picture"
)

const looksFile = "badges.lua"

// A badge is how a mark or an enchant looks. Its colour is one of the accents.
type badge struct{ Picture, Colour string }

// Badges are by their keys in the rules.
type badges map[string]badge

type looks struct{ Marks, Enchants badges }

func loadLooks(files fs.FS) (looks, error) {
	data, err := fs.ReadFile(files, looksFile)
	if err != nil {
		return looks{}, err
	}
	var all looks
	if err := luafile.Decode(looksFile, data, &all); err != nil {
		return looks{}, err
	}
	return all, errors.Join(all.Marks.check(files), all.Enchants.check(files))
}

func (all badges) check(files fs.FS) error {
	for name, b := range all {
		if err := b.check(files); err != nil {
			return fmt.Errorf("%s: %s %w", looksFile, name, err)
		}
	}
	return nil
}

func (b badge) check(files fs.FS) error {
	if _, ok := accents[b.Colour]; !ok {
		return fmt.Errorf("has an unknown colour %q", b.Colour)
	}
	if err := picture.Find(files, "coins/"+b.Picture); err != nil {
		return fmt.Errorf("has no picture: %w", err)
	}
	return nil
}

// The current mark already accounts for the die, its upturned face and
// a card that covers it. Use its stable key even when the name changes.
func (l looks) mark(key string) (string, color.RGBA)    { return l.Marks.find(key, pale) }
func (l looks) enchant(key string) (string, color.RGBA) { return l.Enchants.find(key, aqua) }

func (all badges) find(key string, usual color.RGBA) (string, color.RGBA) {
	if b, ok := all[key]; ok {
		return "coins/" + b.Picture, accents[b.Colour]
	}
	// A key can name a coin in the gallery, never a path.
	if key == "" || strings.ContainsAny(key, "/\\") {
		return "", usual
	}
	return "coins/" + key, usual
}

// Paint the badges on top of the rim in all tray and drag poses.
func (p pen) roll(x, y, size float64, d engine.Roll, rot attitude, edge color.RGBA) {
	p.die(x, y, size, p.kit.material(d), rot, edge)
	p.markBadge(d, x, y+.515*size, .47*size)
	p.enchantBadge(d, x+.5*size, y-.5*size, .4*size)
}

// Anchor the mark below the pips. The same sign follows this exact roll
// through selection, dragging and the smaller payment socket.
func (p pen) markBadge(d engine.Roll, x, y, size float64) {
	if d.MarkID == "" {
		return
	}
	art, tone := p.kit.looks.mark(d.MarkID)
	q := p.to(x, y).sized(size / 32)
	q.notched(-18, -18, 36, 36, 9, ink)
	q.notched(-16, -16, 32, 32, 7, tone)
	q.notched(-14, -14, 28, 28, 6, trayFloor)
	q.engraved(art, d.Mark, 26, tone)
}

// An enchant sits at the corner, and its shape differs too, so nobody needs the
// colour to tell it from a mark.
func (p pen) enchantBadge(d engine.Roll, x, y, size float64) {
	if d.EnchantID == "" {
		return
	}
	art, tone := p.kit.looks.enchant(d.EnchantID)
	q := p.to(x, y).sized(size / 32)
	q.diamond(0, 0, 23, ink)
	q.diamond(0, 0, 20.5, tone)
	q.diamond(0, 0, 17.5, trayFloor)
	q.engraved(art, d.Enchant, 20, tone)
}

// Packs without matching artwork still have a visible sign.
func (p pen) engraved(art, name string, size float64, tone color.RGBA) {
	if art != "" {
		if img := p.kit.picture(art); img != nil {
			p.tinted(img, -size/2, -size/2, size, size, tone)
			return
		}
	}
	p.write(bold, .85*size, 0, 0, tone, middle, string([]rune(name + "?")[0]))
}
