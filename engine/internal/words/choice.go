// Package words labels decisions from public values alone.
package words

import (
	"fmt"
	"strings"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

// Keep a copy number even for two otherwise identical options.
type Names map[model.ID]string

func Index(v player.View) Names {
	n := Names{}
	for i, r := range v.Stacks {
		n[r.ID] = fmt.Sprintf("stack %d %s", i+1, r.Name)
	}
	for _, g := range v.Gear {
		n[g.ID] = g.Name
	}
	n.cards(v.Deck)
	n.cards(v.Offers)
	if v.Combat != nil {
		n.combat(v.Combat)
	}
	return n
}
func (n Names) combat(b *player.Combat) {
	for _, d := range b.Owned {
		n[d.ID] = d.Name + " " + d.Text
	}
	n.cards(b.Hand)
	for i, d := range b.Rolls {
		n[d.ID] = fmt.Sprintf("die %d (%s%d)", i+1, d.Mark, d.Value)
	}
	for i, e := range b.Foes {
		n[e.ID] = fmt.Sprintf("rank %d %s", i+1, e.Name)
	}
}

// Name the physical die even when its roll has already been spent. Show
// all six possible faces, never the hidden result of the next roll.
func Dice(pool []model.Copy, p *core.Pack) []player.Item {
	var list []player.Item
	for i, d := range pool {
		def := p.Dice[d.Key]
		var faces []string
		for j, value := range def.Faces {
			mark := def.Mark
			if len(def.Carvings) > j && def.Carvings[j] != "" {
				mark = def.Carvings[j]
			}
			faces = append(faces, strings.TrimSpace(fmt.Sprintf("%s %d", p.Marks[mark].Name, value)))
		}
		list = append(list, player.Item{ID: d.ID, Name: fmt.Sprintf("Die %d", i+1), Text: strings.Join(faces, " · ")})
	}
	return list
}
func (n Names) cards(cards []player.Card) {
	for _, c := range cards {
		n[c.ID] = c.Name
	}
}

func (n Names) label(id model.ID) string {
	return fmt.Sprintf("%s#%d", strings.TrimSpace(n[id]), id)
}

// Describe follows one legal command. IDs are never inferred from a name.
func (n Names) Describe(c model.Command) string {
	parts := []string{c.Action}
	ids := []model.ID{c.Source, c.Roll, c.Extra[0], c.Extra[1]}
	for _, id := range append(ids, c.Redraw[:]...) {
		if id != 0 {
			parts = append(parts, n.label(id))
		}
	}
	if c.Modify != 0 {
		parts = append(parts, "enchant", n.label(c.Modify))
	}
	if c.Target != 0 {
		parts = append(parts, "→", n.label(c.Target))
	}
	if c.Branch != 0 {
		parts = append(parts, fmt.Sprintf("branch %d", c.Branch))
	}
	return strings.Join(parts, " ")
}
