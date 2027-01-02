package content

import (
	"os"
	"reflect"
	"testing"

	"knifedrop/internal/check"
)

// A scene gets its own copy of every table, because the first pack can be in
// use by another run at the same time.
func TestPlusCopiesEveryTable(t *testing.T) {
	p, err := Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	more, err := p.Plus(Pack{}, nil)
	check.NoError(t, err)
	before, after := reflect.ValueOf(*p), reflect.ValueOf(*more)
	for field, v := range before.Fields() {
		if v.Kind() == reflect.Map {
			check.ErrorIf(t, after.FieldByIndex(field.Index).Pointer() == v.Pointer(), "%s is shared", field.Name)
		}
	}
	check.ErrorIf(t, more.Revision() == p.Revision(), "the copy looks like the pack itself")
}

// The pack's rewards can't know about a class that only a scene has.
func TestPlusAddsAClass(t *testing.T) {
	p, err := Load(os.DirFS("../testdata/core"))
	check.NoError(t, err)
	p.Rewards["spark"] = Reward{Name: "A spark", Cards: map[string][]string{"pugilist": {"jab"}, "shaman": {"wolf"}}}
	check.NoError(t, p.validate())
	mine := p.Classes["pugilist"]
	mine.Deck, mine.Ability = []string{"guard"}, "mirror"
	mirror := p.Abilities["turn"]
	mirror.Class = "mage"
	_, err = p.Plus(Pack{Classes: map[string]Class{"mage": mine}, Abilities: map[string]Ability{"mirror": mirror}}, nil)
	check.NoError(t, err)
	p.Classes["mage"], p.Abilities["mirror"] = mine, mirror
	check.ErrorIf(t, p.validate() == nil, "the pack itself needs a card for every class")
}
