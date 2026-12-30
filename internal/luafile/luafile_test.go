package luafile

import (
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/internal/check"
)

// A list with a name in it would lose one or the other, so whoever wrote it should hear about it.
func TestListsCannotHaveNames(t *testing.T) {
	for text, want := range map[string]string{
		`fight { { id = "rat" }, { id = "bat" } }`:                `[{"id":"rat"},{"id":"bat"}]`,
		`fight { foe = { id = "rat" } }`:                          `{"foe":{"id":"rat"}}`,
		`fight {}`:                                                `null`,
		`fight { { id = "rat" }, second = { id = "bat" } }`:       `such as "second"`,
		`fight { foes = { { id = "rat" }, second = "whatever" }}`: `such as "second"`,
	} {
		got := ""
		err := Run(fstest.MapFS{"x.lua": {Data: []byte(text)}}, "x.lua", Words{"fight": func(b []byte) error {
			got = string(b)
			return nil
		}})
		if err != nil {
			got = err.Error()
		}
		check.ErrorIf(t, !strings.Contains(got, want), "%s: got %s, want %s", text, got, want)
	}
}
