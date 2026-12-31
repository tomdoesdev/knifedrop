package run

import (
	"strings"
	"testing"
)

// This extra class and three-phase chapter exist only in the Lua source
// passed to the ordinary loader. A small deck removes balance from the test.
// No custom Go factory or alternate rules are available to the new content.
func TestLuaExtension(t *testing.T) {
	p := edited(t, func(s string) string {
		return strings.Replace(s, "return pack", `
 pack.abilities.example={name="Mirror",class="example",action="flip",cost="any",charges=1,refresh="turn",text="Turn over"}
 pack.cards.example={name="Test hit",class="example",art="jab",cost="any",damage=65}
 pack.classes.example={name="Example",title="Example",health=50,art="pip",
    deck={"example","example"}, dice={"bone","bone","bone","spirit"},ability="example"}
 pack.chapters.vault.next="example"
 pack.chapters.example={name="Example",hall="crown",phases={
   {cards={"sentries","spark","hoard","gate"},opening={"fight","event","chest"}},
   {cards={"hoard","sentries","sentries","gate"},opening={"fight","chest","fight"}},
   {cards={"fire","hoard","spark","throne"},opening={"chest","camp","event"}}
 }}
 return pack`, 1)
	})
	for seed := range 8 {
		start := Start{Chapter: "example", Class: "example", Seed: uint64(seed)}
		r, err := p.New(start)
		if err != nil {
			t.Fatal(err)
		}
		complete(t, r)
		r = restore(t, r)
		if r.View().Phase != 3 || r.View().Decision != Victory {
			t.Fatal("incomplete chapter")
		}
	}
}
