package main

import (
	"fmt"
	"image/color"
	"io/fs"
	"strings"

	"knifedrop/engine"
	"knifedrop/internal/luafile"
	"knifedrop/internal/picture"
)

const marksFile = "marks.lua"

// A badge is how a mark looks. Its colour is one of the accents.
type badge struct{ Picture, Colour string }

func loadBadges(files fs.FS) (map[string]badge, error) {
	data, err := fs.ReadFile(files, marksFile)
	if err != nil {
		return nil, err
	}
	var all map[string]badge
	if err := luafile.Decode(marksFile, data, &all); err != nil {
		return nil, err
	}
	for name, b := range all {
		if _, ok := accents[b.Colour]; !ok {
			return nil, fmt.Errorf("%s: %s has an unknown colour %q", marksFile, name, b.Colour)
		}
		if err := picture.Find(files, "coins/"+b.Picture); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", marksFile, name, err)
		}
	}
	return all, nil
}

// The current mark already accounts for the die, its upturned face and
// any temporary enchantment. Use its stable key even when the name changes.
func (k *kit) badge(key string) (string, color.RGBA) {
	if b, ok := k.badges[key]; ok {
		return "coins/" + b.Picture, accents[b.Colour]
	}
	// A mark key can name a coin in the gallery, never a path.
	if key == "" || strings.ContainsAny(key, "/\\") {
		return "", pale
	}
	return "coins/" + key, pale
}

// Paint the badge on top of the rim in all tray and drag poses.
func (p pen) roll(x, y, size float64, d engine.Roll, rot attitude, edge color.RGBA) {
	p.die(x, y, size, p.kit.material(d), rot, edge)
	p.dieBadge(d, x, y+.515*size, .47*size)
}

// Anchor the badge below the pips. The same sign follows this exact roll
// through selection, dragging and the smaller payment socket.
func (p pen) dieBadge(d engine.Roll, x, y, size float64) {
	if d.MarkID == "" {
		return
	}
	art, tone := p.kit.badge(d.MarkID)
	q := p.to(x, y).sized(size / 32)
	q.notched(-18, -18, 36, 36, 9, ink)
	q.notched(-16, -16, 32, 32, 7, tone)
	q.notched(-14, -14, 28, 28, 6, trayFloor)
	if art != "" {
		if img := p.kit.picture(art); img != nil {
			q.tinted(img, -13, -13, 26, 26, tone)
			return
		}
	}
	// Packs without matching artwork still have a visible, named mark.
	q.write(bold, 22, 0, 0, tone, middle, string([]rune(d.Mark + "?")[0]))
}
