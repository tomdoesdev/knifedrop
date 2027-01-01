package fight

import (
	"reflect"
	"slices"
	"testing"

	core "knifedrop/content"
	"knifedrop/engine/internal/fight/state"
	"knifedrop/engine/internal/model"
	"knifedrop/internal/check"
)

// A script must never learn what you'll draw. Whatever order the draw pile is
// in, and whatever is in it, a script sees the same.
func TestScriptNeverSeesTheDrawPile(t *testing.T) {
	p := &core.Pack{Cards: map[string]core.Card{"a": {Name: "A"}, "b": {Name: "B"}}, Classes: map[string]core.Class{"one": {}}}
	look := func(draw ...string) core.Sight {
		b := &state.Battle{Turn: 1, Hand: []copyID{{ID: 1, Key: "a"}}}
		for i, key := range draw {
			b.Draw = append(b.Draw, copyID{ID: ID(i + 2), Key: key})
		}
		r := Resolver{Field: &state.Field{Combat: b, Hero: model.Hero{HP: 9, MaxHP: 9, Deck: []copyID{{ID: 1, Key: "a"}, {ID: 2, Key: "b"}}}}, Pack: p, Class: "one"}
		see := r.sight(trigger{}, listener{})
		check.ErrorIf(t, see.Draw != len(draw) || !slices.Equal(see.Hand, []string{"a"}), "%+v", see)
		see.Peek = nil // two functions are never equal
		return see
	}
	want := look("a", "b", "a")
	for _, pile := range [][]string{{"b", "a", "a"}, {"a", "a", "b"}, {"b", "b", "b"}} {
		check.ErrorIf(t, !reflect.DeepEqual(look(pile...), want), "%v gives itself away", pile)
	}
}
