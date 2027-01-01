package main

import (
	"bytes"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// Swap the slot's hook for the one in the grid, take one out, then carry on.
func TestTerminalInventory(t *testing.T) {
	src, err := fs.ReadFile(os.DirFS("../../testdata/core"), "core.lua")
	check.NoError(t, err)
	s := strings.Replace(string(src), `ability="turn"}`, `ability="turn",gear={"hook","hook","bead"},containers={"hand","sack"},inventory="bag"}`, 1)
	s = strings.Replace(s, "gear = {", `containers={hand={name="Hand",slot=true,accepts={"hook"}},sack={name="Sack",rows={"##","##","#."}}},
		gear = {hook={name="Long hook",kind="hook",shape={"#","#","#"},effects={{when="turn",op="block",amount=1}}},bead={name="Bead",kind="charm",effects={{when="turn",op="block",amount=1}}},`, 1)
	pack, err := engine.Load(fstest.MapFS{"core.lua": {Data: []byte(s)}})
	check.NoError(t, err)
	start := pack.First(7)
	start.Class = "pugilist"
	r, err := pack.New(start)
	check.NoError(t, err)
	var out bytes.Buffer
	check.NoError(t, play(r, strings.NewReader("i\n2\n1\n3\nb\nb\nq\n"), &out))
	text := out.String()
	for _, want := range []string{"i. Inventory", "  A Long hook\n", "  B C\n  B .\n  B  \n", "1. Hand, in place of Long hook\n", "  B Long hook\n", "  A C\n", "Sack, column 2, row 2\n"} {
		check.ErrorIf(t, !strings.Contains(text, want), "missing %q in %s", want, text)
	}
	check.ErrorIf(t, len(r.Recording().Commands) != 1, "expected one move")
}
