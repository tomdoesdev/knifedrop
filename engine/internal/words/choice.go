// Package words writes what players read. The lines about effects come from the
// pack, and the labels for a choice come from public values alone.
package words

import (
	"fmt"
	"strings"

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
	for _, tool := range v.Belt {
		if tool.ID != 0 {
			n[tool.ID] = tool.Name
		}
	}
	n.cards(v.Deck)
	n.cards(v.Offers)
	if v.Combat != nil {
		n.combat(v.Combat)
	}
	return n
}
func (n Names) combat(b *player.Combat) {
	for i, d := range b.Owned {
		n[d.ID] = dieLabel(i, d)
	}
	n.cards(b.Hand)
	for i, d := range b.Rolls {
		n[d.ID] = fmt.Sprintf("die %d (%s%d)", i+1, d.Mark, d.Value)
	}
	for i, e := range b.Foes {
		n[e.ID] = fmt.Sprintf("rank %d %s", i+1, e.Name)
	}
}

// Use the same inherent face descriptions as the graphical chooser.
func dieLabel(i int, d player.Die) string {
	var faces []string
	for _, side := range d.Faces {
		faces = append(faces, strings.TrimSpace(fmt.Sprintf("%s %d", side.Mark, side.Value)))
	}
	return fmt.Sprintf("Die %d %s %s", i+1, d.Name, strings.Join(faces, " · "))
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
		parts = append(parts, n.option(c))
	}
	return strings.Join(parts, " ")
}

func (n Names) option(c model.Command) string {
	if c.Action == "claim" {
		return "and take " + n[model.ID(-c.Branch)]
	}
	return fmt.Sprintf("branch %d", c.Branch)
}
