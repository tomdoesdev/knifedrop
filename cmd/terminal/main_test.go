package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"knifedrop/engine"
	"knifedrop/internal/check"
)

// The preview and invalid selection must not spend the requested command.
func TestTerminal(t *testing.T) {
	pack, err := engine.Load(os.DirFS("../../testdata/core"))
	check.NoError(t, err)
	r, err := pack.New(pack.First(7))
	check.NoError(t, err)
	var out bytes.Buffer
	check.NoError(t, play(r, strings.NewReader("5\n?1\n0\n1\nq\n"), &out))
	check.ErrorIf(t, r.View().Combat.Turn != 2 || len(r.Recording().Commands) != 2, "unexpected turn or history")
	check.ErrorIf(t, !strings.Contains(out.String(), "Incoming 14"), "missing preview")
}
