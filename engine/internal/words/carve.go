package words

import (
	"cmp"
	"fmt"
	"slices"

	core "knifedrop/content"
	"knifedrop/engine/internal/model"
	"knifedrop/engine/player"
)

// Carves says what a reward has for a die, if it has anything. It's one more
// part of the reward, as coins are.
func Carves(c player.Carving) string {
	if c.Binding != "" {
		return "+" + c.Binding + " to bind to a die"
	}
	if name := cmp.Or(c.Mark, c.Enchant); name != "" {
		return "+" + name + " to carve into a face"
	}
	return ""
}

// Carve says what one choice changes, before and after.
func Carve(v player.View, c model.Command) string {
	what := v.Active.Carving
	d := v.Dice[slices.IndexFunc(v.Dice, func(d player.Die) bool { return d.ID == c.Source })]
	if c.Action == "bind" {
		return what.Binding + pick(d.Binding == "", "", " instead of "+d.Binding)
	}
	was := d.Faces[c.Branch-1]
	return fmt.Sprintf("face %d, from %s to %s", c.Branch, Face(was), Face(what.Put(d, c.Branch).Faces[c.Branch-1]))
}

// ExplainCarving says what it would do on any die.
func ExplainCarving(p *core.Pack, c core.Carving) string {
	if c.Mark != "" {
		return p.Marks[c.Mark].Name + " does nothing by itself, but cards can ask for it."
	}
	return prose(ExplainDie(p, model.Die{}.With(c, 1)))
}
